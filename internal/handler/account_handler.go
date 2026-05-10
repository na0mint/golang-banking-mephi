package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/middleware"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/repository"
	"golang-banking-mephi/internal/service"
)

type AccountHandler struct {
	accountSvc   *service.AccountService
	analyticsSvc *service.AnalyticsService
	log          *logrus.Logger
}

func NewAccountHandler(accountSvc *service.AccountService, analyticsSvc *service.AnalyticsService, log *logrus.Logger) *AccountHandler {
	return &AccountHandler{accountSvc: accountSvc, analyticsSvc: analyticsSvc, log: log}
}

// POST /accounts
func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	var req models.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Currency = "RUB"
	}

	account, err := h.accountSvc.Create(userID, &req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeCreated(w, account)
}

// GET /accounts
func (h *AccountHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accounts, err := h.accountSvc.GetUserAccounts(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка получения счётов")
		return
	}
	writeSuccess(w, accounts)
}

// GET /accounts/{accountId}
func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accountID := mux.Vars(r)["accountId"]
	account, err := h.accountSvc.GetByID(accountID, userID)
	if err != nil {
		if err.Error() == "доступ запрещён" {
			writeError(w, http.StatusForbidden, "Доступ запрещён")
			return
		}
		writeError(w, http.StatusNotFound, "Счёт не найден")
		return
	}
	writeSuccess(w, account)
}

// POST /accounts/{accountId}/deposit
func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accountID := mux.Vars(r)["accountId"]
	var req models.DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	account, err := h.accountSvc.Deposit(accountID, userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "access denied" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, account)
}

// POST /accounts/{accountId}/withdraw
func (h *AccountHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accountID := mux.Vars(r)["accountId"]
	var req models.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	account, err := h.accountSvc.Withdraw(accountID, userID, &req)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			writeError(w, http.StatusUnprocessableEntity, "Недостаточно средств")
			return
		}
		status := http.StatusBadRequest
		if err.Error() == "access denied" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, account)
}

// POST /transfer
func (h *AccountHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	if err := h.accountSvc.Transfer(userID, &req); err != nil {
		if errors.Is(err, repository.ErrInsufficientFunds) {
			writeError(w, http.StatusUnprocessableEntity, "Недостаточно средств")
			return
		}
		status := http.StatusBadRequest
		if err.Error() == "доступ к счёту отправителя запрещён" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Перевод выполнен"})
}

// GET /accounts/{accountId}/transactions
func (h *AccountHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accountID := mux.Vars(r)["accountId"]
	txs, err := h.accountSvc.GetTransactions(accountID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "access denied" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, txs)
}

// GET /accounts/{accountId}/predict?days=N
func (h *AccountHandler) PredictBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	accountID := mux.Vars(r)["accountId"]
	days := 30
	if d := r.URL.Query().Get("days"); d != "" {
		if n, err := strconv.Atoi(d); err == nil && n > 0 {
			days = n
		}
	}

	forecast, err := h.analyticsSvc.PredictBalance(accountID, userID, days)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "access denied" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, forecast)
}

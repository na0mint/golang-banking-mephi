package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/middleware"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/service"
)

type CreditHandler struct {
	creditSvc *service.CreditService
	log       *logrus.Logger
}

func NewCreditHandler(creditSvc *service.CreditService, log *logrus.Logger) *CreditHandler {
	return &CreditHandler{creditSvc: creditSvc, log: log}
}

// POST /credits
func (h *CreditHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	var req models.CreateCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	credit, err := h.creditSvc.CreateCredit(userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "доступ запрещён" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeCreated(w, credit)
}

// GET /credits
func (h *CreditHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	credits, err := h.creditSvc.GetCreditsByUserID(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка получения кредитов")
		return
	}
	writeSuccess(w, credits)
}

// GET /credits/{creditId}/schedule
func (h *CreditHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	creditID := mux.Vars(r)["creditId"]
	schedule, err := h.creditSvc.GetSchedule(creditID, userID)
	if err != nil {
		status := http.StatusNotFound
		if err.Error() == "доступ запрещён" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, schedule)
}

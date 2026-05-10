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

type CardHandler struct {
	cardSvc *service.CardService
	log     *logrus.Logger
}

func NewCardHandler(cardSvc *service.CardService, log *logrus.Logger) *CardHandler {
	return &CardHandler{cardSvc: cardSvc, log: log}
}

// POST /cards
func (h *CardHandler) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	var req models.IssueCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	card, err := h.cardSvc.IssueCard(userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "доступ запрещён" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeCreated(w, card)
}

// GET /cards
func (h *CardHandler) GetUserCards(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	cards, err := h.cardSvc.GetUserCards(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка получения карт")
		return
	}
	writeSuccess(w, cards)
}

// GET /cards/{cardId}
func (h *CardHandler) GetCardByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	cardID := mux.Vars(r)["cardId"]
	card, err := h.cardSvc.GetCardByID(cardID, userID)
	if err != nil {
		status := http.StatusNotFound
		if err.Error() == "доступ запрещён" {
			status = http.StatusForbidden
		}
		writeError(w, status, err.Error())
		return
	}
	writeSuccess(w, card)
}

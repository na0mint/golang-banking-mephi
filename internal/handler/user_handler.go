package handler

import (
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/models"
	"golang-banking-mephi/internal/service"
)

type UserHandler struct {
	userSvc *service.UserService
	log     *logrus.Logger
}

func NewUserHandler(userSvc *service.UserService, log *logrus.Logger) *UserHandler {
	return &UserHandler{userSvc: userSvc, log: log}
}

// POST /register
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	resp, err := h.userSvc.Register(&req)
	if err != nil {
		h.log.WithError(err).Warn("Ошибка регистрации")
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeCreated(w, resp)
}

// POST /login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректное тело запроса")
		return
	}

	resp, err := h.userSvc.Login(&req)
	if err != nil {
		h.log.WithError(err).Warn("Ошибка входа")
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	writeSuccess(w, resp)
}

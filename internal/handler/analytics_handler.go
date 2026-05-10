package handler

import (
	"net/http"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/middleware"
	"golang-banking-mephi/internal/service"
)

type AnalyticsHandler struct {
	analyticsSvc *service.AnalyticsService
	log          *logrus.Logger
}

func NewAnalyticsHandler(analyticsSvc *service.AnalyticsService, log *logrus.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsSvc: analyticsSvc, log: log}
}

// GET /analytics
func (h *AnalyticsHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Не авторизован")
		return
	}

	stats, err := h.analyticsSvc.GetMonthlyStats(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка получения статистики")
		return
	}

	creditLoad, err := h.analyticsSvc.GetCreditLoad(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Ошибка получения кредитной нагрузки")
		return
	}

	writeSuccess(w, map[string]interface{}{
		"monthly_stats": stats,
		"credit_load":   creditLoad,
	})
}

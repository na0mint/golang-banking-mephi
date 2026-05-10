package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"golang-banking-mephi/internal/handler"
	"golang-banking-mephi/internal/middleware"
	"github.com/sirupsen/logrus"
)

func New(
	userH      *handler.UserHandler,
	accountH   *handler.AccountHandler,
	cardH      *handler.CardHandler,
	creditH    *handler.CreditHandler,
	analyticsH *handler.AnalyticsHandler,
	jwtSecret  string,
	log        *logrus.Logger,
) http.Handler {
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/register", userH.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", userH.Login).Methods(http.MethodPost)

	// Protected routes
	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.AuthMiddleware(jwtSecret, log))

	// Accounts
	auth.HandleFunc("/accounts", accountH.Create).Methods(http.MethodPost)
	auth.HandleFunc("/accounts", accountH.List).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}", accountH.GetByID).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}/deposit", accountH.Deposit).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/withdraw", accountH.Withdraw).Methods(http.MethodPost)
	auth.HandleFunc("/accounts/{accountId}/transactions", accountH.GetTransactions).Methods(http.MethodGet)
	auth.HandleFunc("/accounts/{accountId}/predict", accountH.PredictBalance).Methods(http.MethodGet)

	// Transfers
	auth.HandleFunc("/transfer", accountH.Transfer).Methods(http.MethodPost)

	// Cards
	auth.HandleFunc("/cards", cardH.IssueCard).Methods(http.MethodPost)
	auth.HandleFunc("/cards", cardH.GetUserCards).Methods(http.MethodGet)
	auth.HandleFunc("/cards/{cardId}", cardH.GetCardByID).Methods(http.MethodGet)

	// Credits
	auth.HandleFunc("/credits", creditH.Create).Methods(http.MethodPost)
	auth.HandleFunc("/credits", creditH.List).Methods(http.MethodGet)
	auth.HandleFunc("/credits/{creditId}/schedule", creditH.GetSchedule).Methods(http.MethodGet)

	// Analytics
	auth.HandleFunc("/analytics", analyticsH.GetAnalytics).Methods(http.MethodGet)

	return r
}

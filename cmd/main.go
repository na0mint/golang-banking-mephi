package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/sirupsen/logrus"
	"golang-banking-mephi/internal/config"
	"golang-banking-mephi/internal/db"
	"golang-banking-mephi/internal/handler"
	"golang-banking-mephi/internal/repository"
	"golang-banking-mephi/internal/router"
	"golang-banking-mephi/internal/service"
)

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetOutput(os.Stdout)

	cfg, err := config.Load()
	if err != nil {
		log.WithError(err).Fatal("Ошибка загрузки конфигурации")
	}

	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	database, err := db.Connect(cfg.DSN())
	if err != nil {
		log.WithError(err).Fatal("Ошибка подключения к базе данных")
	}
	defer database.Close()

	if err := db.RunMigrations(database); err != nil {
		log.WithError(err).Fatal("Ошибка выполнения миграций")
	}
	log.Info("Миграции базы данных применены")

	// Repositories
	userRepo := repository.NewUserRepository(database)
	accountRepo := repository.NewAccountRepository(database)
	cardRepo := repository.NewCardRepository(database)
	txRepo := repository.NewTransactionRepository(database)
	creditRepo := repository.NewCreditRepository(database)
	schedRepo := repository.NewPaymentScheduleRepository(database)

	// External services
	cbrSvc := service.NewCBRService(log)
	emailSvc := service.NewEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, log)

	// Application services
	userSvc := service.NewUserService(userRepo, cfg.JWTSecret, log)
	accountSvc := service.NewAccountService(accountRepo, txRepo, log)
	cardSvc := service.NewCardService(cardRepo, accountRepo, cfg.PGPPassphrase, cfg.HMACSecret, log)
	creditSvc := service.NewCreditService(
		creditRepo, schedRepo, accountRepo, txRepo, userRepo,
		cbrSvc, emailSvc, log,
	)
	analyticsSvc := service.NewAnalyticsService(accountRepo, txRepo, creditRepo, schedRepo, log)

	// Scheduler
	scheduler := service.NewScheduler(
		creditRepo, schedRepo, accountRepo, txRepo, userRepo,
		emailSvc, cfg.SchedulerIntervalHours, log,
	)
	scheduler.Start()

	// Handlers
	userH := handler.NewUserHandler(userSvc, log)
	accountH := handler.NewAccountHandler(accountSvc, analyticsSvc, log)
	cardH := handler.NewCardHandler(cardSvc, log)
	creditH := handler.NewCreditHandler(creditSvc, log)
	analyticsH := handler.NewAnalyticsHandler(analyticsSvc, log)

	// Router
	r := router.New(userH, accountH, cardH, creditH, analyticsH, cfg.JWTSecret, log)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.WithField("addr", addr).Info("Запуск сервера")
	if err := http.ListenAndServe(addr, r); err != nil {
		log.WithError(err).Fatal("Ошибка сервера")
	}
}

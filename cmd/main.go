package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bank-api/internal/config"
	"bank-api/internal/handlers"
	"bank-api/internal/middleware"
	"bank-api/internal/repository"
	"bank-api/internal/services"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

func main() {
	cfg := config.Load()

	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.WithError(err).Fatal("failed to open database")
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.WithError(err).Fatal("failed to connect to database")
	}
	log.Info("connected to database")

	// Repositories
	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	cardRepo := repository.NewCardRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	schedRepo := repository.NewPaymentScheduleRepository(db)

	// Services
	emailSvc := services.NewEmailService(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, log)
	authSvc := services.NewAuthService(userRepo, cfg.JWTSecret, log)
	accountSvc := services.NewAccountService(accountRepo, txRepo, log)
	cardSvc := services.NewCardService(cardRepo, accountRepo, txRepo, cfg.PGPPublicKey, []byte(cfg.HMACSecret), log)
	creditSvc := services.NewCreditService(creditRepo, schedRepo, accountRepo, txRepo, userRepo, emailSvc, log)
	analyticsSvc := services.NewAnalyticsService(accountRepo, txRepo, creditRepo, log)

	// Scheduler with graceful stop
	scheduler := services.NewScheduler(schedRepo, accountRepo, creditRepo, txRepo, userRepo, emailSvc, log)
	scheduler.Start()
	defer scheduler.Stop()

	// Handlers
	authH := handlers.NewAuthHandler(authSvc, log)
	accountH := handlers.NewAccountHandler(accountSvc, log)
	cardH := handlers.NewCardHandler(cardSvc, log)
	creditH := handlers.NewCreditHandler(creditSvc, log)
	analyticsH := handlers.NewAnalyticsHandler(analyticsSvc, log)

	r := mux.NewRouter()
	r.Use(middleware.LoggingMiddleware(log))

	// Public routes
	r.HandleFunc("/register", authH.Register).Methods("POST")
	r.HandleFunc("/login", authH.Login).Methods("POST")

	// Protected routes
	auth := r.PathPrefix("/").Subrouter()
	auth.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	// Accounts
	auth.HandleFunc("/accounts", accountH.CreateAccount).Methods("POST")
	auth.HandleFunc("/accounts", accountH.GetUserAccounts).Methods("GET")
	auth.HandleFunc("/accounts/{accountId}", accountH.GetAccount).Methods("GET")
	auth.HandleFunc("/accounts/{accountId}/deposit", accountH.Deposit).Methods("POST")
	auth.HandleFunc("/accounts/{accountId}/withdraw", accountH.Withdraw).Methods("POST")
	auth.HandleFunc("/accounts/{accountId}/transactions", accountH.GetTransactions).Methods("GET")

	// Transfer
	auth.HandleFunc("/transfer", accountH.Transfer).Methods("POST")

	// Cards
	auth.HandleFunc("/cards", cardH.IssueCard).Methods("POST")
	auth.HandleFunc("/accounts/{accountId}/cards", cardH.GetCards).Methods("GET")
	auth.HandleFunc("/cards/{cardId}/pay", cardH.PayWithCard).Methods("POST")

	// Credits
	auth.HandleFunc("/credits", creditH.CreateCredit).Methods("POST")
	auth.HandleFunc("/credits", creditH.GetUserCredits).Methods("GET")
	auth.HandleFunc("/credits/{creditId}/schedule", creditH.GetSchedule).Methods("GET")

	// Analytics
	auth.HandleFunc("/accounts/{accountId}/analytics", analyticsH.GetMonthlyAnalytics).Methods("GET")
	auth.HandleFunc("/analytics/credits", analyticsH.GetCreditAnalytics).Methods("GET")
	auth.HandleFunc("/accounts/{accountId}/predict", analyticsH.GetBalanceForecast).Methods("GET")

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.WithField("port", cfg.ServerPort).Info("server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("server error")
		}
	}()

	<-quit
	log.Info("shutting down server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.WithError(err).Error("shutdown error")
	}
}

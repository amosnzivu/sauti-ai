package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andela/sauti-ai/internal/ai"
	"github.com/andela/sauti-ai/internal/audit"
	"github.com/andela/sauti-ai/internal/broadcast"
	"github.com/andela/sauti-ai/internal/config"
	"github.com/andela/sauti-ai/internal/conversations"
	appdb "github.com/andela/sauti-ai/internal/db"
	httpapi "github.com/andela/sauti-ai/internal/http"
	"github.com/andela/sauti-ai/internal/reports"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		log.Printf("api stopped: %v", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	var sqlDB *sql.DB
	if cfg.DatabaseURL != "" {
		db, err := appdb.Open(cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer db.Close()
		sqlDB = db

		if err := appdb.ApplyMigrations(context.Background(), sqlDB); err != nil {
			return err
		}
	}

	var conversationRepo conversations.Repository
	var reportRepo reports.Repository
	var riskRepo reports.RiskAssessmentRepository
	var responseRepo reports.ResponseMessageRepository
	var broadcastRepo broadcast.Repository
	var auditRepo audit.Repository
	if sqlDB != nil {
		conversationRepo = conversations.NewPostgresRepository(sqlDB)
		reportRepo = reports.NewPostgresRepository(sqlDB)
		riskRepo = reports.NewPostgresRiskAssessmentRepository(sqlDB)
		responseRepo = reports.NewPostgresResponseMessageRepository(sqlDB)
		broadcastRepo = broadcast.NewPostgresRepository(sqlDB)
		auditRepo = audit.NewPostgresRepository(sqlDB)
	} else {
		conversationRepo = conversations.NewMemoryRepository()
		reportRepo = reports.NewMemoryRepository()
		riskRepo = reports.NewMemoryRiskAssessmentRepository()
		responseRepo = reports.NewMemoryResponseMessageRepository()
		broadcastRepo = broadcast.NewMemoryRepository()
		auditRepo = audit.NewMemoryRepository()
	}

	classifier := ai.Classifier(ai.MockClassifier{})
	if cfg.OpenAIAPIKey != "" {
		classifier = ai.FallbackClassifier{
			Primary: ai.OpenAIClient{
				APIKey:  cfg.OpenAIAPIKey,
				Model:   cfg.OpenAIModel,
				BaseURL: cfg.OpenAIBaseURL,
			},
			Fallback: ai.MockClassifier{},
		}
	}

	reportService := reports.NewService(conversationRepo, reportRepo, riskRepo, responseRepo, classifier)
	broadcastService := broadcast.NewService(broadcastRepo, auditRepo, broadcast.NewMockSenderRegistry())
	router := httpapi.NewRouter(reportService, broadcastService, cfg)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("sauti AI API listening on %s", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	}
}

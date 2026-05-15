package httpapi

import (
	"net/http"

	"github.com/andela/sauti-ai/internal/broadcast"
	"github.com/andela/sauti-ai/internal/config"
	"github.com/andela/sauti-ai/internal/reports"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(reportService *reports.Service, broadcastService *broadcast.Service, cfg config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(devCORS)

	r.Get("/health", healthHandler)

	reportHandler := NewReportHandler(reportService)
	broadcastHandler := NewBroadcastHandler(broadcastService)
	webhookHandler := NewWebhookHandler(reportService, cfg)

	r.Route("/webhooks", func(r chi.Router) {
		r.Post("/twilio/sms", webhookHandler.TwilioSMS)
		r.Post("/twilio/voice", webhookHandler.TwilioVoice)
		r.Get("/whatsapp", webhookHandler.VerifyWhatsApp)
		r.Post("/whatsapp", webhookHandler.WhatsApp)
		r.Post("/telegram", webhookHandler.Telegram)
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/reports", reportHandler.Create)
		r.Get("/reports", reportHandler.List)
		r.Get("/conversations/{id}/messages", reportHandler.ListResponses)
		r.Post("/conversations/{id}/messages", reportHandler.SendResponse)
		r.Post("/conversations/{id}/workflow", reportHandler.UpdateCaseWorkflow)
		r.Post("/broadcasts", broadcastHandler.Create)
		r.Post("/broadcasts/{id}/approve", broadcastHandler.Approve)
		r.Post("/broadcasts/{id}/send", broadcastHandler.Send)
		r.Get("/broadcasts/{id}/deliveries", broadcastHandler.Deliveries)
		r.Get("/members", broadcastHandler.Members)
		r.Post("/members", broadcastHandler.RegisterMember)
	})

	return r
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func devCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

package httpapi

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/andela/sauti-ai/internal/channels"
	"github.com/andela/sauti-ai/internal/config"
	"github.com/andela/sauti-ai/internal/reports"
)

const maxWebhookBodyBytes = 1 << 20

type WebhookHandler struct {
	reports             *reports.Service
	whatsAppVerifyToken string
	whatsAppAppSecret   string
	twilioAuthToken     string
	publicBaseURL       string
}

func NewWebhookHandler(reportService *reports.Service, cfg config.Config) *WebhookHandler {
	return &WebhookHandler{
		reports:             reportService,
		whatsAppVerifyToken: cfg.WhatsAppVerifyToken,
		whatsAppAppSecret:   cfg.WhatsAppAppSecret,
		twilioAuthToken:     cfg.TwilioWebhookAuthToken,
		publicBaseURL:       strings.TrimRight(cfg.PublicBaseURL, "/"),
	}
}

func (h *WebhookHandler) TwilioSMS(w http.ResponseWriter, r *http.Request) {
	raw, err := readForm(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid form body")
		return
	}
	if !h.validTwilioRequest(r) {
		writeError(w, http.StatusForbidden, "invalid Twilio signature")
		return
	}
	incoming, err := channels.NormalizeTwilioSMS(r.PostForm, raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid SMS payload")
		return
	}
	if _, err := h.createIncoming(r, incoming); err != nil {
		h.writeCreateError(w, err)
		return
	}
	writeTwilioXML(w, `<Response><Message>Thank you. Your report was received anonymously and will be reviewed by trusted peace actors.</Message></Response>`)
}

func (h *WebhookHandler) TwilioVoice(w http.ResponseWriter, r *http.Request) {
	raw, err := readForm(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid form body")
		return
	}
	if !h.validTwilioRequest(r) {
		writeError(w, http.StatusForbidden, "invalid Twilio signature")
		return
	}
	incoming, err := channels.NormalizeTwilioVoice(r.PostForm, raw)
	if err != nil {
		writeVoiceGather(w)
		return
	}
	if _, err := h.createIncoming(r, incoming); err != nil {
		h.writeCreateError(w, err)
		return
	}
	writeTwilioXML(w, `<Response><Say voice="alice">Thank you. Your voice report was received anonymously and will be reviewed by trusted peace actors.</Say></Response>`)
}

func (h *WebhookHandler) VerifyWhatsApp(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	if query.Get("hub.mode") != "subscribe" || query.Get("hub.verify_token") == "" {
		writeError(w, http.StatusBadRequest, "invalid verification request")
		return
	}
	if h.whatsAppVerifyToken == "" || query.Get("hub.verify_token") != h.whatsAppVerifyToken {
		writeError(w, http.StatusForbidden, "verification failed")
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(query.Get("hub.challenge")))
}

func (h *WebhookHandler) WhatsApp(w http.ResponseWriter, r *http.Request) {
	raw, err := readJSONBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if !h.validWhatsAppRequest(r, raw) {
		writeError(w, http.StatusForbidden, "invalid WhatsApp signature")
		return
	}
	incoming, err := channels.NormalizeWhatsAppPayload(raw)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ignored"})
		return
	}
	h.createFromIncoming(w, r, incoming)
}

func (h *WebhookHandler) Telegram(w http.ResponseWriter, r *http.Request) {
	raw, err := readJSONBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	incoming, err := channels.NormalizeTelegramPayload(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid Telegram payload")
		return
	}
	h.createFromIncoming(w, r, incoming)
}

func (h *WebhookHandler) createIncoming(r *http.Request, incoming channels.IncomingMessage) (reports.CreateReportResult, error) {
	return h.reports.CreateFromIncoming(r.Context(), incoming)
}

func (h *WebhookHandler) createFromIncoming(w http.ResponseWriter, r *http.Request, incoming channels.IncomingMessage) {
	result, err := h.createIncoming(r, incoming)
	if err != nil {
		h.writeCreateError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *WebhookHandler) writeCreateError(w http.ResponseWriter, err error) {
	switch err.Error() {
	case "text is required", "unsupported channel":
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "could not create report")
	}
}

func (h *WebhookHandler) validTwilioRequest(r *http.Request) bool {
	if h.twilioAuthToken == "" {
		return true
	}
	signature := r.Header.Get("X-Twilio-Signature")
	if signature == "" {
		return false
	}
	baseURL := h.publicBaseURL
	if baseURL == "" {
		baseURL = requestBaseURL(r)
	}
	webhookURL := baseURL + r.URL.RequestURI()
	expected := twilioSignature(webhookURL, r.PostForm, h.twilioAuthToken)
	return hmac.Equal([]byte(signature), []byte(expected))
}

func (h *WebhookHandler) validWhatsAppRequest(r *http.Request, raw []byte) bool {
	if h.whatsAppAppSecret == "" {
		return true
	}
	signature := r.Header.Get("X-Hub-Signature-256")
	if !strings.HasPrefix(signature, "sha256=") {
		return false
	}
	mac := hmac.New(sha256.New, []byte(h.whatsAppAppSecret))
	_, _ = mac.Write(raw)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

func twilioSignature(webhookURL string, values url.Values, token string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	base := webhookURL
	for _, key := range keys {
		for _, value := range values[key] {
			base += key + value
		}
	}
	mac := hmac.New(sha1.New, []byte(token))
	_, _ = mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func requestBaseURL(r *http.Request) string {
	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		proto = "https"
		if r.TLS == nil {
			proto = "http"
		}
	}
	host := r.Host
	return proto + "://" + host
}

func writeVoiceGather(w http.ResponseWriter) {
	writeTwilioXML(w, `<Response><Gather input="speech" action="/webhooks/twilio/voice" method="POST" speechTimeout="auto" timeout="5"><Say voice="alice">You have reached sauti AI. Please describe the safety concern after the tone. Do not share names or private identity details unless you consent.</Say></Gather><Say voice="alice">We did not receive a message. Please call again when you are ready.</Say></Response>`)
}

func writeTwilioXML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

func readForm(r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	return raw, nil
}

func readJSONBody(r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, errors.New("empty body")
	}
	return raw, nil
}

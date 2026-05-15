package httpapi

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/andela/sauti-ai/internal/ai"
	"github.com/andela/sauti-ai/internal/audit"
	"github.com/andela/sauti-ai/internal/broadcast"
	"github.com/andela/sauti-ai/internal/config"
	"github.com/andela/sauti-ai/internal/conversations"
	"github.com/andela/sauti-ai/internal/reports"
)

func TestWhatsAppVerification(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{WhatsAppVerifyToken: "verify-me"})

	req := httptest.NewRequest(http.MethodGet, "/webhooks/whatsapp?hub.mode=subscribe&hub.verify_token=verify-me&hub.challenge=abc123", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if strings.TrimSpace(rr.Body.String()) != "abc123" {
		t.Fatalf("unexpected challenge response: %q", rr.Body.String())
	}
}

func TestTwilioSMSWebhookCreatesReport(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{})
	body := "From=%2B15551234567&Body=There+is+tension+near+the+water+point&MessageSid=SM123"

	req := httptest.NewRequest(http.MethodPost, "/webhooks/twilio/sms", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "<Response>") {
		t.Fatalf("expected TwiML response, got %s", rr.Body.String())
	}
}

func TestTwilioVoiceInitialCallReturnsGather(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{})
	body := "From=%2B15551234567&CallSid=CA123"

	req := httptest.NewRequest(http.MethodPost, "/webhooks/twilio/voice", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "<Gather") {
		t.Fatalf("expected Gather TwiML response, got %s", rr.Body.String())
	}
}

func TestTwilioVoiceSpeechCreatesReport(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{})
	body := "From=%2B15551234567&CallSid=CA123&SpeechResult=There+is+tension+near+the+market"

	req := httptest.NewRequest(http.MethodPost, "/webhooks/twilio/voice", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "voice report was received") {
		t.Fatalf("expected voice receipt TwiML, got %s", rr.Body.String())
	}
}

func TestTwilioSignatureValidation(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{
		TwilioWebhookAuthToken: "secret",
		PublicBaseURL:          "https://example.ngrok-free.app",
	})
	bodyValues := url.Values{
		"From":       {"+15551234567"},
		"Body":       {"There is tension near the water point"},
		"MessageSid": {"SM123"},
	}
	body := bodyValues.Encode()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/twilio/sms", strings.NewReader(body))
	req.Host = "example.ngrok-free.app"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Twilio-Signature", twilioSignature("https://example.ngrok-free.app/webhooks/twilio/sms", bodyValues, "secret"))
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d with body %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

func testBroadcastService() *broadcast.Service {
	return broadcast.NewService(
		broadcast.NewMemoryRepository(),
		audit.NewMemoryRepository(),
		broadcast.NewMockSenderRegistry(),
	)
}

func testReportService() *reports.Service {
	return reports.NewService(
		conversations.NewMemoryRepository(),
		reports.NewMemoryRepository(),
		reports.NewMemoryRiskAssessmentRepository(),
		reports.NewMemoryResponseMessageRepository(),
		ai.MockClassifier{},
	)
}

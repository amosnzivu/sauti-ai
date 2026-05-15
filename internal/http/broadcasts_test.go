package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andela/sauti-ai/internal/config"
)

func TestBroadcastCreateApproveSendRoutes(t *testing.T) {
	router := NewRouter(testReportService(), testBroadcastService(), config.Config{})
	createBody := `{
		"title": "Water point rumor correction",
		"purpose": "Prevent retaliation caused by an unverified rumor",
		"target_region": "Demo Region",
		"target_channels": ["sms", "whatsapp", "telegram", "voice"],
		"body": "Verified local mediators are checking the water point report. Please avoid sharing unverified claims.",
		"voice_script": "This is a peace update. Mediators are checking the water point report.",
		"language": "en",
		"priority": "high",
		"created_by": "res_123",
		"recipients": [
			{"channel": "sms", "address": "+15550000001", "language": "en", "region": "Demo Region", "consent": true}
		]
	}`

	createReq := httptest.NewRequest(http.MethodPost, "/api/broadcasts", strings.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRR := httptest.NewRecorder()
	router.ServeHTTP(createRR, createReq)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("create status %d body %s", createRR.Code, createRR.Body.String())
	}
	body := createRR.Body.String()
	start := strings.Index(body, `"broadcast_id":"`)
	if start == -1 {
		t.Fatalf("missing broadcast id in %s", body)
	}
	start += len(`"broadcast_id":"`)
	end := strings.Index(body[start:], `"`)
	broadcastID := body[start : start+end]

	sendBeforeApprove := httptest.NewRequest(http.MethodPost, "/api/broadcasts/"+broadcastID+"/send", nil)
	sendBeforeRR := httptest.NewRecorder()
	router.ServeHTTP(sendBeforeRR, sendBeforeApprove)
	if sendBeforeRR.Code != http.StatusConflict {
		t.Fatalf("expected conflict before approval, got %d", sendBeforeRR.Code)
	}

	approveReq := httptest.NewRequest(http.MethodPost, "/api/broadcasts/"+broadcastID+"/approve", strings.NewReader(`{"approver_id":"res_123"}`))
	approveReq.Header.Set("Content-Type", "application/json")
	approveRR := httptest.NewRecorder()
	router.ServeHTTP(approveRR, approveReq)
	if approveRR.Code != http.StatusOK {
		t.Fatalf("approve status %d body %s", approveRR.Code, approveRR.Body.String())
	}

	sendReq := httptest.NewRequest(http.MethodPost, "/api/broadcasts/"+broadcastID+"/send", nil)
	sendRR := httptest.NewRecorder()
	router.ServeHTTP(sendRR, sendReq)
	if sendRR.Code != http.StatusAccepted {
		t.Fatalf("send status %d body %s", sendRR.Code, sendRR.Body.String())
	}
	if !strings.Contains(sendRR.Body.String(), `"queued_recipients":1`) {
		t.Fatalf("unexpected send body %s", sendRR.Body.String())
	}

	deliveriesReq := httptest.NewRequest(http.MethodGet, "/api/broadcasts/"+broadcastID+"/deliveries", nil)
	deliveriesRR := httptest.NewRecorder()
	router.ServeHTTP(deliveriesRR, deliveriesReq)
	if deliveriesRR.Code != http.StatusOK {
		t.Fatalf("deliveries status %d body %s", deliveriesRR.Code, deliveriesRR.Body.String())
	}
	if !strings.Contains(deliveriesRR.Body.String(), `"status":"queued"`) {
		t.Fatalf("expected queued delivery, got %s", deliveriesRR.Body.String())
	}
}

package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andela/sauti-ai/internal/ai"
	"github.com/andela/sauti-ai/internal/config"
	"github.com/andela/sauti-ai/internal/conversations"
	"github.com/andela/sauti-ai/internal/reports"
)

func TestHealth(t *testing.T) {
	service := reports.NewService(
		conversations.NewMemoryRepository(),
		reports.NewMemoryRepository(),
		reports.NewMemoryRiskAssessmentRepository(),
		reports.NewMemoryResponseMessageRepository(),
		ai.MockClassifier{},
	)
	router := NewRouter(service, testBroadcastService(), config.Config{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if rr.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected body: %s", rr.Body.String())
	}
}

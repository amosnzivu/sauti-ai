package reports

import (
	"context"
	"testing"

	"github.com/andela/sauti-ai/internal/ai"
	"github.com/andela/sauti-ai/internal/conversations"
)

func TestServiceCreateReport(t *testing.T) {
	service := NewService(
		conversations.NewMemoryRepository(),
		NewMemoryRepository(),
		NewMemoryRiskAssessmentRepository(),
		NewMemoryResponseMessageRepository(),
		ai.MockClassifier{},
	)

	result, err := service.Create(context.Background(), CreateReportInput{
		Text:         "There is a rumor of retaliation near the water point",
		Channel:      "web",
		LocationHint: "water point",
		LanguageHint: "en",
	})
	if err != nil {
		t.Fatalf("create report: %v", err)
	}

	if result.ReportID == "" {
		t.Fatal("expected report id")
	}
	if result.ConversationID == "" {
		t.Fatal("expected conversation id")
	}
	if result.PublicCaseID == "" {
		t.Fatal("expected public case id")
	}
	if result.RiskScore != 76 {
		t.Fatalf("expected high mock risk score, got %d", result.RiskScore)
	}
	if result.RiskLevel != "high" {
		t.Fatalf("expected risk level high, got %q", result.RiskLevel)
	}
}

func TestServiceRejectsUnsupportedChannel(t *testing.T) {
	service := NewService(
		conversations.NewMemoryRepository(),
		NewMemoryRepository(),
		NewMemoryRiskAssessmentRepository(),
		NewMemoryResponseMessageRepository(),
		ai.MockClassifier{},
	)

	_, err := service.Create(context.Background(), CreateReportInput{
		Text:    "Need help",
		Channel: "email",
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

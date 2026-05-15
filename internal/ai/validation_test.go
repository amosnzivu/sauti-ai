package ai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseClassificationJSON(t *testing.T) {
	raw := []byte(`{
		"language": "en",
		"translated_text": "There is tension near the water point",
		"summary": "Tension near the water point",
		"categories": ["resource_dispute", "rising_tension"],
		"risk_score": 76,
		"urgency": "high",
		"location_mentions": ["water point"],
		"actors_mentioned": [],
		"recommended_action": "Ask trusted mediators to verify and share calm safety guidance.",
		"safe_follow_up_question": "Can you share the nearest landmark and whether anyone is in immediate danger?",
		"explanation": "The report describes a possible resource dispute and rising tension."
	}`)

	classification, err := ParseClassificationJSON(raw)
	if err != nil {
		t.Fatalf("parse classification: %v", err)
	}
	if classification.RiskScore != 76 {
		t.Fatalf("expected risk score 76, got %d", classification.RiskScore)
	}
	if classification.Categories[0] != "resource_dispute" {
		t.Fatalf("unexpected category: %q", classification.Categories[0])
	}
}

func TestParseClassificationJSONRejectsInvalidScore(t *testing.T) {
	raw := []byte(`{
		"language": "en",
		"translated_text": "x",
		"summary": "x",
		"categories": ["rumor"],
		"risk_score": 101,
		"urgency": "high",
		"location_mentions": [],
		"actors_mentioned": [],
		"recommended_action": "Verify calmly.",
		"safe_follow_up_question": "Can you share the nearest landmark?",
		"explanation": "Invalid score."
	}`)

	_, err := ParseClassificationJSON(raw)
	if !errors.Is(err, ErrInvalidClassification) {
		t.Fatalf("expected invalid classification error, got %v", err)
	}
}

func TestMockClassifierReturnsSafeFollowUp(t *testing.T) {
	classification, err := MockClassifier{}.Classify(context.Background(), "There may be a fight near the market", "en", "market")
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if classification.RiskScore != 76 {
		t.Fatalf("expected high risk score, got %d", classification.RiskScore)
	}
	if strings.Contains(strings.ToLower(classification.SafeFollowUpQuestion), "confront") {
		t.Fatalf("unsafe follow-up question: %q", classification.SafeFollowUpQuestion)
	}
}

func TestFallbackClassifierUsesMockWhenPrimaryFails(t *testing.T) {
	classifier := FallbackClassifier{Primary: failingClassifier{}, Fallback: MockClassifier{}}

	classification, err := classifier.Classify(context.Background(), "Rumor near the market", "en", "market")
	if err != nil {
		t.Fatalf("fallback classify: %v", err)
	}
	if classification.Language != "en" {
		t.Fatalf("expected fallback classification, got %#v", classification)
	}
}

func TestOpenAIClientParsesResponsesOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("missing authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"output": [{
				"content": [{
					"type": "output_text",
					"text": "{\"language\":\"en\",\"translated_text\":\"Rumor near the market\",\"summary\":\"Rumor near market\",\"categories\":[\"rumor\"],\"risk_score\":55,\"urgency\":\"medium\",\"location_mentions\":[\"market\"],\"actors_mentioned\":[],\"recommended_action\":\"Verify through trusted local contacts and share calm guidance.\",\"safe_follow_up_question\":\"Can you share the nearest landmark and whether anyone is in immediate danger?\",\"explanation\":\"The report contains an unverified rumor that could spread.\"}"
				}]
			}]
		}`))
	}))
	defer server.Close()

	client := OpenAIClient{
		APIKey:  "test-key",
		Model:   "test-model",
		BaseURL: server.URL,
	}

	classification, err := client.Classify(context.Background(), "Rumor near the market", "en", "market")
	if err != nil {
		t.Fatalf("openai classify: %v", err)
	}
	if classification.RiskScore != 55 {
		t.Fatalf("expected risk score 55, got %d", classification.RiskScore)
	}
}

type failingClassifier struct{}

func (failingClassifier) Classify(context.Context, string, string, string) (Classification, error) {
	return Classification{}, errors.New("primary failed")
}

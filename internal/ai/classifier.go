package ai

import (
	"context"
	"errors"
	"strings"
)

type Classification struct {
	Language             string   `json:"language"`
	TranslatedText       string   `json:"translated_text"`
	Summary              string   `json:"summary"`
	Categories           []string `json:"categories"`
	RiskScore            int      `json:"risk_score"`
	Urgency              string   `json:"urgency"`
	LocationMentions     []string `json:"location_mentions"`
	ActorsMentioned      []string `json:"actors_mentioned"`
	RecommendedAction    string   `json:"recommended_action"`
	SafeFollowUpQuestion string   `json:"safe_follow_up_question"`
	Explanation          string   `json:"explanation"`
}

type Classifier interface {
	Classify(ctx context.Context, text, languageHint, locationHint string) (Classification, error)
}

var ErrInvalidClassification = errors.New("invalid AI classification")

type MockClassifier struct{}

func (MockClassifier) Classify(_ context.Context, text, languageHint, locationHint string) (Classification, error) {
	lower := strings.ToLower(text)
	score := 35
	urgency := "medium"
	categories := []string{"community_signal"}
	explanation := "The report describes a community concern that should be reviewed by trusted peace actors."

	if containsAny(lower, "violence", "attack", "weapon", "retaliation", "fight", "burn") {
		score = 76
		urgency = "high"
		categories = []string{"violence_risk", "early_warning"}
		explanation = "The report includes terms associated with possible escalation or harm."
	}
	if containsAny(lower, "rumor", "claim", "heard") {
		categories = append(categories, "rumor")
	}
	if containsAny(lower, "water", "land", "market", "border") {
		categories = append(categories, "resource_dispute")
	}

	locationMentions := []string{}
	if locationHint != "" {
		locationMentions = append(locationMentions, locationHint)
	}

	language := languageHint
	if language == "" {
		language = "en"
	}

	return Classification{
		Language:             language,
		TranslatedText:       text,
		Summary:              summarize(text),
		Categories:           categories,
		RiskScore:            score,
		Urgency:              urgency,
		LocationMentions:     locationMentions,
		ActorsMentioned:      []string{},
		RecommendedAction:    "Review the report, verify details through trusted local contacts, and respond with calm safety guidance.",
		SafeFollowUpQuestion: SafeFollowUpQuestion(),
		Explanation:          explanation,
	}, nil
}

type FallbackClassifier struct {
	Primary  Classifier
	Fallback Classifier
}

func (c FallbackClassifier) Classify(ctx context.Context, text, languageHint, locationHint string) (Classification, error) {
	if c.Primary == nil {
		return c.fallback().Classify(ctx, text, languageHint, locationHint)
	}

	classification, err := c.Primary.Classify(ctx, text, languageHint, locationHint)
	if err == nil {
		return classification, nil
	}
	return c.fallback().Classify(ctx, text, languageHint, locationHint)
}

func (c FallbackClassifier) fallback() Classifier {
	if c.Fallback != nil {
		return c.Fallback
	}
	return MockClassifier{}
}

func SafeFollowUpQuestion() string {
	return "Can you share the nearest landmark and whether anyone is in immediate danger?"
}

func containsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}

func summarize(text string) string {
	text = strings.TrimSpace(text)
	if len(text) <= 140 {
		return text
	}
	return strings.TrimSpace(text[:137]) + "..."
}

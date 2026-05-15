package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

var allowedUrgencies = map[string]bool{
	"low":      true,
	"medium":   true,
	"high":     true,
	"critical": true,
}

var allowedCategories = map[string]bool{
	"rumor":                 true,
	"hate_speech":           true,
	"resource_dispute":      true,
	"rising_tension":        true,
	"displacement_risk":     true,
	"security_incident":     true,
	"gender_based_violence": true,
	"mediation_request":     true,
	"humanitarian_need":     true,
	"misinformation":        true,
	"community_signal":      true,
	"violence_risk":         true,
	"early_warning":         true,
}

func ParseClassificationJSON(data []byte) (Classification, error) {
	var classification Classification
	if err := json.Unmarshal(data, &classification); err != nil {
		return Classification{}, fmt.Errorf("%w: malformed JSON", ErrInvalidClassification)
	}
	if err := ValidateClassification(classification); err != nil {
		return Classification{}, err
	}
	return classification, nil
}

func ValidateClassification(c Classification) error {
	if strings.TrimSpace(c.Language) == "" {
		return fmt.Errorf("%w: language is required", ErrInvalidClassification)
	}
	if strings.TrimSpace(c.TranslatedText) == "" {
		return fmt.Errorf("%w: translated_text is required", ErrInvalidClassification)
	}
	if strings.TrimSpace(c.Summary) == "" {
		return fmt.Errorf("%w: summary is required", ErrInvalidClassification)
	}
	if c.RiskScore < 0 || c.RiskScore > 100 {
		return fmt.Errorf("%w: risk_score must be between 0 and 100", ErrInvalidClassification)
	}
	if !allowedUrgencies[c.Urgency] {
		return fmt.Errorf("%w: urgency is invalid", ErrInvalidClassification)
	}
	if len(c.Categories) == 0 {
		return fmt.Errorf("%w: at least one category is required", ErrInvalidClassification)
	}
	for _, category := range c.Categories {
		if !allowedCategories[category] {
			return fmt.Errorf("%w: category %q is invalid", ErrInvalidClassification, category)
		}
	}
	if strings.TrimSpace(c.RecommendedAction) == "" {
		return fmt.Errorf("%w: recommended_action is required", ErrInvalidClassification)
	}
	if strings.TrimSpace(c.SafeFollowUpQuestion) == "" {
		return fmt.Errorf("%w: safe_follow_up_question is required", ErrInvalidClassification)
	}
	if strings.TrimSpace(c.Explanation) == "" {
		return fmt.Errorf("%w: explanation is required", ErrInvalidClassification)
	}
	return nil
}

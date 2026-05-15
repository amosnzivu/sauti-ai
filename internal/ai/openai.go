package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultOpenAIBaseURL = "https://api.openai.com/v1"

type OpenAIClient struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

func (c OpenAIClient) Classify(ctx context.Context, text, languageHint, locationHint string) (Classification, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return Classification{}, errors.New("openai api key is required")
	}
	model := c.Model
	if model == "" {
		model = "gpt-4o-mini"
	}
	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultOpenAIBaseURL
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}

	body, err := json.Marshal(responsesRequest{
		Model:        model,
		Instructions: "You analyze community peace reports for trusted mediators. Return JSON only. Be neutral, de-escalatory, non-partisan, and safety-first. Never encourage confrontation, retaliation, tactical violence, or blame.",
		Input: []responsesInput{{
			Role:    "user",
			Content: fmt.Sprintf("Classify this report.\nLanguage hint: %s\nLocation hint: %s\nReport: %s", languageHint, locationHint, text),
		}},
		Text: responsesText{
			Format: classificationSchema(),
		},
		MaxOutputTokens: 900,
	})
	if err != nil {
		return Classification{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return Classification{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return Classification{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Classification{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Classification{}, fmt.Errorf("openai responses API returned status %d", resp.StatusCode)
	}

	outputText, err := extractResponsesOutputText(respBody)
	if err != nil {
		return Classification{}, err
	}
	return ParseClassificationJSON([]byte(outputText))
}

func extractResponsesOutputText(data []byte) (string, error) {
	var response struct {
		OutputText string `json:"output_text"`
		Output     []struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return "", err
	}
	if strings.TrimSpace(response.OutputText) != "" {
		return response.OutputText, nil
	}
	for _, item := range response.Output {
		for _, content := range item.Content {
			if strings.TrimSpace(content.Text) != "" {
				return content.Text, nil
			}
		}
	}
	return "", errors.New("openai response did not include output text")
}

type responsesRequest struct {
	Model           string           `json:"model"`
	Instructions    string           `json:"instructions"`
	Input           []responsesInput `json:"input"`
	Text            responsesText    `json:"text"`
	MaxOutputTokens int              `json:"max_output_tokens"`
}

type responsesInput struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responsesText struct {
	Format map[string]any `json:"format"`
}

func classificationSchema() map[string]any {
	stringArray := map[string]any{
		"type":  "array",
		"items": map[string]any{"type": "string"},
	}
	return map[string]any{
		"type":        "json_schema",
		"name":        "peace_report_classification",
		"description": "Structured classification for a community peace report.",
		"strict":      true,
		"schema": map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required": []string{
				"language",
				"translated_text",
				"summary",
				"categories",
				"risk_score",
				"urgency",
				"location_mentions",
				"actors_mentioned",
				"recommended_action",
				"safe_follow_up_question",
				"explanation",
			},
			"properties": map[string]any{
				"language":                map[string]any{"type": "string"},
				"translated_text":         map[string]any{"type": "string"},
				"summary":                 map[string]any{"type": "string"},
				"categories":              stringArray,
				"risk_score":              map[string]any{"type": "integer"},
				"urgency":                 map[string]any{"type": "string", "enum": []string{"low", "medium", "high", "critical"}},
				"location_mentions":       stringArray,
				"actors_mentioned":        stringArray,
				"recommended_action":      map[string]any{"type": "string"},
				"safe_follow_up_question": map[string]any{"type": "string"},
				"explanation":             map[string]any{"type": "string"},
			},
		},
	}
}

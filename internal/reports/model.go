package reports

import "time"

type Report struct {
	ID                string    `json:"id"`
	ConversationID    string    `json:"conversation_id"`
	Channel           string    `json:"channel"`
	ExternalMessageID string    `json:"external_message_id"`
	OriginalText      string    `json:"original_text"`
	TranslatedText    string    `json:"translated_text"`
	Summary           string    `json:"summary"`
	Language          string    `json:"language"`
	Category          string    `json:"category"`
	Urgency           string    `json:"urgency"`
	CreatedAt         time.Time `json:"created_at"`
}

type RiskAssessment struct {
	ID                   string    `json:"id"`
	ReportID             string    `json:"report_id"`
	ConversationID       string    `json:"conversation_id"`
	RiskScore            int       `json:"risk_score"`
	RiskLevel            string    `json:"risk_level"`
	Categories           []string  `json:"categories"`
	LocationMentions     []string  `json:"location_mentions"`
	ActorsMentioned      []string  `json:"actors_mentioned"`
	RecommendedAction    string    `json:"recommended_action"`
	SafeFollowUpQuestion string    `json:"safe_follow_up_question"`
	Explanation          string    `json:"explanation"`
	CreatedAt            time.Time `json:"created_at"`
}

type CreateReportInput struct {
	Text         string `json:"text"`
	Channel      string `json:"channel"`
	LocationHint string `json:"location_hint"`
	LanguageHint string `json:"language_hint"`
}

type CreateReportResult struct {
	ReportID       string `json:"report_id"`
	ConversationID string `json:"conversation_id"`
	PublicCaseID   string `json:"public_case_id"`
	RiskScore      int    `json:"risk_score"`
	RiskLevel      string `json:"risk_level"`
}

type ReportSummary struct {
	Report
	PublicCaseID       string         `json:"public_case_id"`
	ConversationStatus string         `json:"conversation_status"`
	AssignedTeam       string         `json:"assigned_team"`
	Progress           int            `json:"progress"`
	ResolutionNote     string         `json:"resolution_note"`
	RiskAssessment     RiskAssessment `json:"risk_assessment"`
}

type ResponseMessage struct {
	ID                string    `json:"id"`
	ConversationID    string    `json:"conversation_id"`
	ResponderID       string    `json:"responder_id"`
	Channel           string    `json:"channel"`
	Message           string    `json:"message"`
	DeliveryStatus    string    `json:"delivery_status"`
	ProviderMessageID string    `json:"provider_message_id"`
	CreatedAt         time.Time `json:"created_at"`
}

type SendResponseInput struct {
	ResponderID string `json:"responder_id"`
	Channel     string `json:"channel"`
	Message     string `json:"message"`
}

type UpdateCaseWorkflowInput struct {
	Status         string `json:"status"`
	AssignedTeam   string `json:"assigned_team"`
	Progress       int    `json:"progress"`
	ResolutionNote string `json:"resolution_note"`
}

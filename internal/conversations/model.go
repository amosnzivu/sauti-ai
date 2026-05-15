package conversations

import "time"

type Conversation struct {
	ID             string    `json:"id"`
	PublicCaseID   string    `json:"public_case_id"`
	Status         string    `json:"status"`
	RiskLevel      string    `json:"risk_level"`
	AssignedTeam   string    `json:"assigned_team"`
	Progress       int       `json:"progress"`
	ResolutionNote string    `json:"resolution_note"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ChannelIdentity struct {
	ID                    string    `json:"id"`
	ConversationID        string    `json:"conversation_id"`
	Channel               string    `json:"channel"`
	ExternalUserHash      string    `json:"external_user_hash"`
	ReplyAddressEncrypted string    `json:"reply_address_encrypted"`
	ConsentToContact      bool      `json:"consent_to_contact"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

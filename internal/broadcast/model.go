package broadcast

import "time"

const (
	StatusDraft           = "draft"
	StatusPendingApproval = "pending_approval"
	StatusApproved        = "approved"
	StatusSending         = "sending"
	StatusSent            = "sent"
	StatusCancelled       = "cancelled"
	StatusFailed          = "failed"

	DeliveryQueued         = "queued"
	DeliverySent           = "sent"
	DeliveryDelivered      = "delivered"
	DeliveryFailed         = "failed"
	DeliverySkippedConsent = "skipped_no_consent"
	DeliverySkippedAddress = "skipped_missing_address"
)

type Campaign struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Purpose        string     `json:"purpose"`
	TargetRegion   string     `json:"target_region"`
	TargetChannels []string   `json:"target_channels"`
	Body           string     `json:"body"`
	VoiceScript    string     `json:"voice_script"`
	Language       string     `json:"language"`
	Priority       string     `json:"priority"`
	Status         string     `json:"status"`
	CreatedBy      string     `json:"created_by"`
	ApprovedBy     string     `json:"approved_by"`
	ApprovedAt     *time.Time `json:"approved_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Recipient struct {
	ID                    string    `json:"id"`
	BroadcastCampaignID   string    `json:"broadcast_campaign_id"`
	Channel               string    `json:"channel"`
	RecipientHash         string    `json:"recipient_hash"`
	ReplyAddressEncrypted string    `json:"reply_address_encrypted"`
	Consent               bool      `json:"consent"`
	Language              string    `json:"language"`
	Region                string    `json:"region"`
	CreatedAt             time.Time `json:"created_at"`
}

type Delivery struct {
	ID                   string     `json:"id"`
	BroadcastCampaignID  string     `json:"broadcast_campaign_id"`
	BroadcastRecipientID string     `json:"broadcast_recipient_id"`
	Channel              string     `json:"channel"`
	Status               string     `json:"status"`
	ProviderMessageID    string     `json:"provider_message_id"`
	ErrorMessage         string     `json:"error_message"`
	SentAt               *time.Time `json:"sent_at"`
	DeliveredAt          *time.Time `json:"delivered_at"`
	CreatedAt            time.Time  `json:"created_at"`
}

type Member struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Role          string    `json:"role"`
	Channel       string    `json:"channel"`
	RecipientHash string    `json:"recipient_hash"`
	Region        string    `json:"region"`
	Language      string    `json:"language"`
	Consent       bool      `json:"consent"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateCampaignInput struct {
	Title          string                   `json:"title"`
	Purpose        string                   `json:"purpose"`
	TargetRegion   string                   `json:"target_region"`
	TargetChannels []string                 `json:"target_channels"`
	Body           string                   `json:"body"`
	VoiceScript    string                   `json:"voice_script"`
	Language       string                   `json:"language"`
	Priority       string                   `json:"priority"`
	CreatedBy      string                   `json:"created_by"`
	Recipients     []CreateRecipientRequest `json:"recipients"`
}

type CreateRecipientRequest struct {
	Channel  string `json:"channel"`
	Address  string `json:"address"`
	Language string `json:"language"`
	Region   string `json:"region"`
	Consent  bool   `json:"consent"`
}

type CreateMemberInput struct {
	Name     string `json:"name"`
	Role     string `json:"role"`
	Channel  string `json:"channel"`
	Address  string `json:"address"`
	Language string `json:"language"`
	Region   string `json:"region"`
	Consent  bool   `json:"consent"`
}

type CreateCampaignResult struct {
	BroadcastID string `json:"broadcast_id"`
	Status      string `json:"status"`
}

type ApproveInput struct {
	ApproverID string `json:"approver_id"`
}

type SendResult struct {
	BroadcastID      string `json:"broadcast_id"`
	Status           string `json:"status"`
	QueuedRecipients int    `json:"queued_recipients"`
}

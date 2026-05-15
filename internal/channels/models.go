package channels

import (
	"context"
	"time"
)

const (
	ChannelSMS      = "sms"
	ChannelVoice    = "voice"
	ChannelWhatsApp = "whatsapp"
	ChannelTelegram = "telegram"
	ChannelWeb      = "web"
)

type IncomingMessage struct {
	Channel           string
	ExternalUserID    string
	ExternalMessageID string
	Text              string
	MediaURL          string
	LanguageHint      string
	LocationHint      string
	Timestamp         time.Time
	RawPayload        []byte
}

type ChannelSender interface {
	SendMessage(ctx context.Context, recipient string, message string) error
}

type BroadcastSender interface {
	SendBroadcast(ctx context.Context, recipients []Recipient, message BroadcastMessage) (*BroadcastResult, error)
}

type Recipient struct {
	Channel  string
	Address  string
	Language string
	Consent  bool
}

type BroadcastMessage struct {
	Title       string
	Body        string
	VoiceScript string
	Language    string
	Priority    string
	ApprovedBy  string
}

type BroadcastResult struct {
	Sent               int
	Failed             int
	ProviderMessageIDs []string
}

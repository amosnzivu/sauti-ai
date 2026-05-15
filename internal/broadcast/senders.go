package broadcast

import (
	"context"
	"fmt"

	"github.com/andela/sauti-ai/internal/channels"
	"github.com/andela/sauti-ai/internal/domain"
)

type SenderRegistry map[string]channels.BroadcastSender

func NewMockSenderRegistry() SenderRegistry {
	sender := MockSender{}
	return SenderRegistry{
		channels.ChannelSMS:      sender,
		channels.ChannelWhatsApp: sender,
		channels.ChannelTelegram: sender,
		channels.ChannelVoice:    TwilioVoiceSender{CallbackBaseURL: ""},
	}
}

type MockSender struct{}

func (MockSender) SendBroadcast(_ context.Context, recipients []channels.Recipient, _ channels.BroadcastMessage) (*channels.BroadcastResult, error) {
	ids := make([]string, 0, len(recipients))
	for range recipients {
		ids = append(ids, domain.NewID("provider"))
	}
	return &channels.BroadcastResult{Sent: len(recipients), Failed: 0, ProviderMessageIDs: ids}, nil
}

type TwilioVoiceSender struct {
	CallbackBaseURL string
}

func (s TwilioVoiceSender) SendBroadcast(_ context.Context, recipients []channels.Recipient, _ channels.BroadcastMessage) (*channels.BroadcastResult, error) {
	ids := make([]string, 0, len(recipients))
	for i := range recipients {
		if s.CallbackBaseURL != "" {
			ids = append(ids, fmt.Sprintf("%s/twiml/%d", s.CallbackBaseURL, i+1))
			continue
		}
		ids = append(ids, domain.NewID("voice"))
	}
	return &channels.BroadcastResult{Sent: len(recipients), ProviderMessageIDs: ids}, nil
}

package broadcast

import (
	"context"
	"errors"
	"testing"

	"github.com/andela/sauti-ai/internal/audit"
	"github.com/andela/sauti-ai/internal/channels"
)

func TestSendRequiresApproval(t *testing.T) {
	service := newTestService()
	result, err := service.Create(context.Background(), validCreateInput())
	if err != nil {
		t.Fatalf("create broadcast: %v", err)
	}

	_, err = service.Send(context.Background(), result.BroadcastID)
	if !errors.Is(err, ErrUnapprovedBroadcast) {
		t.Fatalf("expected unapproved broadcast error, got %v", err)
	}
}

func TestSendFiltersRecipientsByConsent(t *testing.T) {
	service := newTestService()
	input := validCreateInput()
	input.Recipients = []CreateRecipientRequest{
		{Channel: channels.ChannelSMS, Address: "+15550000001", Language: "en", Region: "Demo Region", Consent: true},
		{Channel: channels.ChannelWhatsApp, Address: "254700000001", Language: "en", Region: "Demo Region", Consent: false},
		{Channel: channels.ChannelTelegram, Address: "", Language: "en", Region: "Demo Region", Consent: true},
	}
	result, err := service.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("create broadcast: %v", err)
	}
	if _, err := service.Approve(context.Background(), result.BroadcastID, ApproveInput{ApproverID: "res_123"}); err != nil {
		t.Fatalf("approve broadcast: %v", err)
	}

	sendResult, err := service.Send(context.Background(), result.BroadcastID)
	if err != nil {
		t.Fatalf("send broadcast: %v", err)
	}
	if sendResult.QueuedRecipients != 1 {
		t.Fatalf("expected 1 queued recipient, got %d", sendResult.QueuedRecipients)
	}

	deliveries, err := service.ListDeliveries(context.Background(), result.BroadcastID)
	if err != nil {
		t.Fatalf("list deliveries: %v", err)
	}
	statuses := map[string]bool{}
	for _, delivery := range deliveries {
		statuses[delivery.Status] = true
	}
	if !statuses[DeliveryQueued] {
		t.Fatalf("expected queued delivery, got %#v", deliveries)
	}
	if !statuses[DeliverySkippedConsent] {
		t.Fatalf("expected skipped no consent delivery, got %#v", deliveries)
	}
	if !statuses[DeliverySkippedAddress] {
		t.Fatalf("expected skipped missing address delivery, got %#v", deliveries)
	}
}

func TestCreateRejectsInflammatoryBroadcast(t *testing.T) {
	service := newTestService()
	input := validCreateInput()
	input.Body = "Everyone should fight back now."

	_, err := service.Create(context.Background(), input)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func newTestService() *Service {
	return NewService(NewMemoryRepository(), audit.NewMemoryRepository(), NewMockSenderRegistry())
}

func validCreateInput() CreateCampaignInput {
	return CreateCampaignInput{
		Title:          "Water point rumor correction",
		Purpose:        "Prevent retaliation caused by an unverified rumor",
		TargetRegion:   "Demo Region",
		TargetChannels: []string{channels.ChannelSMS, channels.ChannelWhatsApp, channels.ChannelTelegram, channels.ChannelVoice},
		Body:           "Verified local mediators are checking the water point report. Please avoid sharing unverified claims.",
		VoiceScript:    "This is a peace update. Mediators are checking the water point report. Please avoid spreading unverified claims.",
		Language:       "en",
		Priority:       "high",
		CreatedBy:      "res_123",
	}
}

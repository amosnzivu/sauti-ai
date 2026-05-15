package broadcast

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/andela/sauti-ai/internal/audit"
	"github.com/andela/sauti-ai/internal/channels"
	"github.com/andela/sauti-ai/internal/domain"
)

var (
	ErrValidation          = errors.New("invalid broadcast")
	ErrUnapprovedBroadcast = errors.New("broadcast must be approved before sending")
)

type Service struct {
	repo    Repository
	audits  audit.Repository
	senders SenderRegistry
	now     func() time.Time
}

func NewService(repo Repository, auditRepo audit.Repository, senders SenderRegistry) *Service {
	return &Service{
		repo:    repo,
		audits:  auditRepo,
		senders: senders,
		now:     time.Now,
	}
}

func (s *Service) Create(ctx context.Context, input CreateCampaignInput) (CreateCampaignResult, error) {
	now := s.now()
	if err := validateCreateInput(input); err != nil {
		return CreateCampaignResult{}, err
	}

	campaign := Campaign{
		ID:             domain.NewID("bc"),
		Title:          strings.TrimSpace(input.Title),
		Purpose:        strings.TrimSpace(input.Purpose),
		TargetRegion:   strings.TrimSpace(input.TargetRegion),
		TargetChannels: cleanChannels(input.TargetChannels),
		Body:           strings.TrimSpace(input.Body),
		VoiceScript:    strings.TrimSpace(input.VoiceScript),
		Language:       defaultString(strings.TrimSpace(input.Language), "en"),
		Priority:       defaultString(strings.TrimSpace(input.Priority), "medium"),
		Status:         StatusDraft,
		CreatedBy:      strings.TrimSpace(input.CreatedBy),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	campaign, err := s.repo.CreateCampaign(ctx, campaign)
	if err != nil {
		return CreateCampaignResult{}, err
	}

	for _, request := range input.Recipients {
		if _, err := s.addRecipient(ctx, campaign.ID, request, now); err != nil {
			return CreateCampaignResult{}, err
		}
	}

	if err := s.audit(ctx, "responder", campaign.CreatedBy, "broadcast.create", campaign.ID, map[string]any{"status": campaign.Status}); err != nil {
		return CreateCampaignResult{}, err
	}

	return CreateCampaignResult{BroadcastID: campaign.ID, Status: campaign.Status}, nil
}

func (s *Service) Approve(ctx context.Context, id string, input ApproveInput) (CreateCampaignResult, error) {
	approverID := strings.TrimSpace(input.ApproverID)
	if approverID == "" {
		return CreateCampaignResult{}, fmt.Errorf("%w: approver_id is required", ErrValidation)
	}

	campaign, err := s.repo.GetCampaign(ctx, id)
	if err != nil {
		return CreateCampaignResult{}, err
	}
	now := s.now()
	campaign.Status = StatusApproved
	campaign.ApprovedBy = approverID
	campaign.ApprovedAt = &now
	campaign.UpdatedAt = now
	if err := s.repo.UpdateCampaign(ctx, campaign); err != nil {
		return CreateCampaignResult{}, err
	}
	if err := s.audit(ctx, "responder", approverID, "broadcast.approve", campaign.ID, map[string]any{"status": campaign.Status}); err != nil {
		return CreateCampaignResult{}, err
	}
	return CreateCampaignResult{BroadcastID: campaign.ID, Status: campaign.Status}, nil
}

func (s *Service) Send(ctx context.Context, id string) (SendResult, error) {
	campaign, err := s.repo.GetCampaign(ctx, id)
	if err != nil {
		return SendResult{}, err
	}
	if campaign.Status != StatusApproved {
		return SendResult{}, ErrUnapprovedBroadcast
	}

	recipients, err := s.repo.ListRecipients(ctx, campaign.ID)
	if err != nil {
		return SendResult{}, err
	}

	now := s.now()
	queued := 0
	byChannel := map[string][]Recipient{}
	for _, recipient := range recipients {
		if !recipient.Consent {
			if _, err := s.createDelivery(ctx, campaign.ID, recipient.ID, recipient.Channel, DeliverySkippedConsent, "", "recipient has not consented", now); err != nil {
				return SendResult{}, err
			}
			continue
		}
		if recipient.RecipientHash == "" {
			if _, err := s.createDelivery(ctx, campaign.ID, recipient.ID, recipient.Channel, DeliverySkippedAddress, "", "recipient address is unavailable", now); err != nil {
				return SendResult{}, err
			}
			continue
		}
		if !channelAllowed(campaign.TargetChannels, recipient.Channel) {
			continue
		}
		byChannel[recipient.Channel] = append(byChannel[recipient.Channel], recipient)
	}

	for channel, recipients := range byChannel {
		sender, ok := s.senders[channel]
		if !ok {
			for _, recipient := range recipients {
				if _, err := s.createDelivery(ctx, campaign.ID, recipient.ID, channel, DeliveryFailed, "", "sender is not configured", now); err != nil {
					return SendResult{}, err
				}
			}
			continue
		}

		channelRecipients := make([]channels.Recipient, 0, len(recipients))
		for _, recipient := range recipients {
			channelRecipients = append(channelRecipients, channels.Recipient{
				Channel:  recipient.Channel,
				Address:  recipient.RecipientHash,
				Language: recipient.Language,
				Consent:  recipient.Consent,
			})
		}
		result, err := sender.SendBroadcast(ctx, channelRecipients, channels.BroadcastMessage{
			Title:       campaign.Title,
			Body:        campaign.Body,
			VoiceScript: campaign.VoiceScript,
			Language:    campaign.Language,
			Priority:    campaign.Priority,
			ApprovedBy:  campaign.ApprovedBy,
		})
		if err != nil {
			for _, recipient := range recipients {
				if _, err := s.createDelivery(ctx, campaign.ID, recipient.ID, channel, DeliveryFailed, "", "provider send failed", now); err != nil {
					return SendResult{}, err
				}
			}
			continue
		}
		for i, recipient := range recipients {
			providerID := ""
			if result != nil && i < len(result.ProviderMessageIDs) {
				providerID = result.ProviderMessageIDs[i]
			}
			if _, err := s.createDelivery(ctx, campaign.ID, recipient.ID, channel, DeliveryQueued, providerID, "", now); err != nil {
				return SendResult{}, err
			}
			queued++
		}
	}

	campaign.Status = StatusSending
	campaign.UpdatedAt = now
	if err := s.repo.UpdateCampaign(ctx, campaign); err != nil {
		return SendResult{}, err
	}
	if err := s.audit(ctx, "responder", campaign.ApprovedBy, "broadcast.send", campaign.ID, map[string]any{"queued_recipients": queued}); err != nil {
		return SendResult{}, err
	}

	return SendResult{BroadcastID: campaign.ID, Status: campaign.Status, QueuedRecipients: queued}, nil
}

func (s *Service) ListDeliveries(ctx context.Context, campaignID string) ([]Delivery, error) {
	return s.repo.ListDeliveries(ctx, campaignID)
}

func (s *Service) RegisterMember(ctx context.Context, input CreateMemberInput) (Member, error) {
	channel := strings.TrimSpace(input.Channel)
	if !validChannel(channel) {
		return Member{}, fmt.Errorf("%w: member channel is unsupported", ErrValidation)
	}
	address := strings.TrimSpace(input.Address)
	if address == "" {
		return Member{}, fmt.Errorf("%w: address is required", ErrValidation)
	}
	if strings.TrimSpace(input.Region) == "" {
		return Member{}, fmt.Errorf("%w: region is required", ErrValidation)
	}
	member := Member{
		ID:            domain.NewID("mem"),
		Name:          defaultString(strings.TrimSpace(input.Name), "Community member"),
		Role:          defaultString(strings.TrimSpace(input.Role), "community_member"),
		Channel:       channel,
		RecipientHash: HashRecipient(channel, address),
		Region:        strings.TrimSpace(input.Region),
		Language:      defaultString(strings.TrimSpace(input.Language), "en"),
		Consent:       input.Consent,
		CreatedAt:     s.now(),
	}
	return s.repo.CreateMember(ctx, member)
}

func (s *Service) ListMembers(ctx context.Context) ([]Member, error) {
	return s.repo.ListMembers(ctx)
}

func (s *Service) addRecipient(ctx context.Context, campaignID string, request CreateRecipientRequest, now time.Time) (Recipient, error) {
	channel := strings.TrimSpace(request.Channel)
	if !validChannel(channel) {
		return Recipient{}, fmt.Errorf("%w: recipient channel is unsupported", ErrValidation)
	}
	address := strings.TrimSpace(request.Address)
	recipient := Recipient{
		ID:                  domain.NewID("bcr"),
		BroadcastCampaignID: campaignID,
		Channel:             channel,
		RecipientHash:       HashRecipient(channel, address),
		Consent:             request.Consent,
		Language:            defaultString(strings.TrimSpace(request.Language), "en"),
		Region:              strings.TrimSpace(request.Region),
		CreatedAt:           now,
	}
	return s.repo.CreateRecipient(ctx, recipient)
}

func (s *Service) createDelivery(ctx context.Context, campaignID, recipientID, channel, status, providerID, errMessage string, now time.Time) (Delivery, error) {
	var sentAt *time.Time
	if status == DeliveryQueued || status == DeliverySent {
		sentAt = &now
	}
	delivery := Delivery{
		ID:                   domain.NewID("bcd"),
		BroadcastCampaignID:  campaignID,
		BroadcastRecipientID: recipientID,
		Channel:              channel,
		Status:               status,
		ProviderMessageID:    providerID,
		ErrorMessage:         errMessage,
		SentAt:               sentAt,
		CreatedAt:            now,
	}
	return s.repo.CreateDelivery(ctx, delivery)
}

func (s *Service) audit(ctx context.Context, actorType, actorID, action, resourceID string, metadata map[string]any) error {
	return s.audits.Create(ctx, audit.Log{
		ID:           domain.NewID("audit"),
		ActorType:    defaultString(actorType, "system"),
		ActorID:      actorID,
		Action:       action,
		ResourceType: "broadcast_campaign",
		ResourceID:   resourceID,
		Metadata:     metadata,
		CreatedAt:    s.now(),
	})
}

func validateCreateInput(input CreateCampaignInput) error {
	if strings.TrimSpace(input.Title) == "" {
		return fmt.Errorf("%w: title is required", ErrValidation)
	}
	if strings.TrimSpace(input.Purpose) == "" {
		return fmt.Errorf("%w: purpose is required", ErrValidation)
	}
	if strings.TrimSpace(input.TargetRegion) == "" {
		return fmt.Errorf("%w: target_region is required", ErrValidation)
	}
	if len(cleanChannels(input.TargetChannels)) == 0 {
		return fmt.Errorf("%w: target_channels is required", ErrValidation)
	}
	if strings.TrimSpace(input.Body) == "" {
		return fmt.Errorf("%w: body is required", ErrValidation)
	}
	if inflammatory(input.Body) || inflammatory(input.VoiceScript) {
		return fmt.Errorf("%w: broadcast language is not de-escalatory", ErrValidation)
	}
	return nil
}

func inflammatory(message string) bool {
	lower := strings.ToLower(message)
	blocked := []string{"retaliate", "revenge", "attack them", "fight back", "take up arms"}
	for _, phrase := range blocked {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func cleanChannels(input []string) []string {
	seen := map[string]bool{}
	var channels []string
	for _, channel := range input {
		channel = strings.TrimSpace(channel)
		if !validChannel(channel) || seen[channel] {
			continue
		}
		seen[channel] = true
		channels = append(channels, channel)
	}
	return channels
}

func validChannel(channel string) bool {
	switch channel {
	case channels.ChannelSMS, channels.ChannelVoice, channels.ChannelWhatsApp, channels.ChannelTelegram:
		return true
	default:
		return false
	}
}

func channelAllowed(allowed []string, channel string) bool {
	for _, item := range allowed {
		if item == channel {
			return true
		}
	}
	return false
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

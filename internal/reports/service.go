package reports

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/andela/sauti-ai/internal/ai"
	"github.com/andela/sauti-ai/internal/channels"
	"github.com/andela/sauti-ai/internal/conversations"
	"github.com/andela/sauti-ai/internal/domain"
)

type Service struct {
	conversations conversations.Repository
	reports       Repository
	risks         RiskAssessmentRepository
	responses     ResponseMessageRepository
	classifier    ai.Classifier
	now           func() time.Time
}

var ErrConversationNotFound = errors.New("conversation not found")

func NewService(conversationRepo conversations.Repository, reportRepo Repository, riskRepo RiskAssessmentRepository, responseRepo ResponseMessageRepository, classifier ai.Classifier) *Service {
	return &Service{
		conversations: conversationRepo,
		reports:       reportRepo,
		risks:         riskRepo,
		responses:     responseRepo,
		classifier:    classifier,
		now:           time.Now,
	}
}

func (s *Service) Create(ctx context.Context, input CreateReportInput) (CreateReportResult, error) {
	input.Text = strings.TrimSpace(input.Text)
	input.Channel = strings.TrimSpace(input.Channel)
	if input.Text == "" {
		return CreateReportResult{}, errors.New("text is required")
	}
	if input.Channel == "" {
		input.Channel = channels.ChannelWeb
	}
	if !validChannel(input.Channel) {
		return CreateReportResult{}, errors.New("unsupported channel")
	}

	incoming := channels.IncomingMessage{
		Channel:      input.Channel,
		Text:         input.Text,
		LanguageHint: input.LanguageHint,
		LocationHint: input.LocationHint,
		Timestamp:    s.now(),
	}
	return s.CreateFromIncoming(ctx, incoming)
}

func (s *Service) List(ctx context.Context) ([]ReportSummary, error) {
	summaries, err := s.reports.ListSummaries(ctx)
	if err != nil {
		return nil, err
	}
	for i := range summaries {
		if summaries[i].PublicCaseID == "" {
			conversation, err := s.conversations.FindByID(ctx, summaries[i].ConversationID)
			if err == nil {
				summaries[i].PublicCaseID = conversation.PublicCaseID
				summaries[i].ConversationStatus = conversation.Status
				summaries[i].AssignedTeam = conversation.AssignedTeam
				summaries[i].Progress = conversation.Progress
				summaries[i].ResolutionNote = conversation.ResolutionNote
			}
		}
		if summaries[i].RiskAssessment.ID == "" {
			assessment, err := s.risks.FindLatestByConversationID(ctx, summaries[i].ConversationID)
			if err == nil {
				summaries[i].RiskAssessment = assessment
			}
		}
	}
	return summaries, nil
}

func (s *Service) UpdateCaseWorkflow(ctx context.Context, conversationID string, input UpdateCaseWorkflowInput) (conversations.Conversation, error) {
	conversation, err := s.conversations.FindByID(ctx, conversationID)
	if err != nil {
		if errors.Is(err, conversations.ErrNotFound) {
			return conversations.Conversation{}, ErrConversationNotFound
		}
		return conversations.Conversation{}, err
	}
	status := strings.TrimSpace(input.Status)
	if status != "" {
		if !validCaseStatus(status) {
			return conversations.Conversation{}, fmt.Errorf("unsupported case status")
		}
		conversation.Status = status
	}
	if input.Progress < 0 || input.Progress > 100 {
		return conversations.Conversation{}, fmt.Errorf("progress must be between 0 and 100")
	}
	conversation.Progress = input.Progress
	conversation.AssignedTeam = strings.TrimSpace(input.AssignedTeam)
	conversation.ResolutionNote = strings.TrimSpace(input.ResolutionNote)
	if conversation.Status == "resolved" && conversation.Progress < 100 {
		conversation.Progress = 100
	}
	if conversation.Progress == 100 && conversation.Status != "resolved" {
		conversation.Status = "resolved"
	}
	conversation.UpdatedAt = s.now()
	return s.conversations.UpdateWorkflow(ctx, conversation)
}

func (s *Service) SendResponse(ctx context.Context, conversationID string, input SendResponseInput) (ResponseMessage, error) {
	input.Message = strings.TrimSpace(input.Message)
	input.Channel = strings.TrimSpace(input.Channel)
	if conversationID == "" {
		return ResponseMessage{}, errors.New("conversation is required")
	}
	if input.Message == "" {
		return ResponseMessage{}, errors.New("message is required")
	}
	if input.Channel == "" {
		input.Channel = channels.ChannelSMS
	}
	if !validChannel(input.Channel) {
		return ResponseMessage{}, errors.New("unsupported channel")
	}
	if _, err := s.conversations.FindByID(ctx, conversationID); err != nil {
		if errors.Is(err, conversations.ErrNotFound) {
			return ResponseMessage{}, ErrConversationNotFound
		}
		return ResponseMessage{}, err
	}
	message := ResponseMessage{
		ID:                domain.NewID("resp"),
		ConversationID:    conversationID,
		ResponderID:       strings.TrimSpace(input.ResponderID),
		Channel:           input.Channel,
		Message:           input.Message,
		DeliveryStatus:    "queued",
		ProviderMessageID: "",
		CreatedAt:         s.now(),
	}
	return s.responses.Create(ctx, message)
}

func (s *Service) ListResponses(ctx context.Context, conversationID string) ([]ResponseMessage, error) {
	if conversationID == "" {
		return nil, errors.New("conversation is required")
	}
	return s.responses.ListByConversationID(ctx, conversationID)
}

func (s *Service) CreateFromIncoming(ctx context.Context, incoming channels.IncomingMessage) (CreateReportResult, error) {
	now := incoming.Timestamp
	if now.IsZero() {
		now = s.now()
	}

	conversation, err := s.resolveConversation(ctx, incoming, now)
	if err != nil {
		return CreateReportResult{}, err
	}

	classification, err := s.classifier.Classify(ctx, incoming.Text, incoming.LanguageHint, incoming.LocationHint)
	if err != nil {
		return CreateReportResult{}, err
	}

	riskLevel := domain.RiskLevel(classification.RiskScore)
	category := "community_signal"
	if len(classification.Categories) > 0 {
		category = classification.Categories[0]
	}

	report := Report{
		ID:                domain.NewID("rep"),
		ConversationID:    conversation.ID,
		Channel:           incoming.Channel,
		ExternalMessageID: incoming.ExternalMessageID,
		OriginalText:      incoming.Text,
		TranslatedText:    classification.TranslatedText,
		Summary:           classification.Summary,
		Language:          classification.Language,
		Category:          category,
		Urgency:           classification.Urgency,
		CreatedAt:         now,
	}
	if _, err := s.reports.Create(ctx, report); err != nil {
		return CreateReportResult{}, err
	}

	assessment := RiskAssessment{
		ID:                   domain.NewID("risk"),
		ReportID:             report.ID,
		ConversationID:       conversation.ID,
		RiskScore:            classification.RiskScore,
		RiskLevel:            riskLevel,
		Categories:           classification.Categories,
		LocationMentions:     classification.LocationMentions,
		ActorsMentioned:      classification.ActorsMentioned,
		RecommendedAction:    classification.RecommendedAction,
		SafeFollowUpQuestion: classification.SafeFollowUpQuestion,
		Explanation:          classification.Explanation,
		CreatedAt:            now,
	}
	if _, err := s.risks.Create(ctx, assessment); err != nil {
		return CreateReportResult{}, err
	}

	return CreateReportResult{
		ReportID:       report.ID,
		ConversationID: conversation.ID,
		PublicCaseID:   conversation.PublicCaseID,
		RiskScore:      classification.RiskScore,
		RiskLevel:      riskLevel,
	}, nil
}

func (s *Service) resolveConversation(ctx context.Context, incoming channels.IncomingMessage, now time.Time) (conversations.Conversation, error) {
	if incoming.ExternalUserID != "" {
		conversation, err := s.conversations.FindByChannelIdentity(ctx, incoming.Channel, incoming.ExternalUserID)
		if err == nil {
			return conversation, nil
		}
		if !errors.Is(err, conversations.ErrNotFound) {
			return conversations.Conversation{}, err
		}
	}

	conversation := conversations.NewConversation(now)
	conversation, err := s.conversations.Create(ctx, conversation)
	if err != nil {
		return conversations.Conversation{}, err
	}
	if incoming.ExternalUserID != "" {
		identity := conversations.ChannelIdentity{
			ID:                    domain.NewID("chid"),
			ConversationID:        conversation.ID,
			Channel:               incoming.Channel,
			ExternalUserHash:      conversations.HashExternalUserID(incoming.Channel, incoming.ExternalUserID),
			ReplyAddressEncrypted: "",
			ConsentToContact:      true,
			CreatedAt:             now,
			UpdatedAt:             now,
		}
		if err := s.conversations.LinkChannelIdentity(ctx, identity); err != nil {
			return conversations.Conversation{}, err
		}
	}
	return conversation, nil
}

func validChannel(channel string) bool {
	switch channel {
	case channels.ChannelSMS, channels.ChannelVoice, channels.ChannelWhatsApp, channels.ChannelTelegram, channels.ChannelWeb:
		return true
	default:
		return false
	}
}

func validCaseStatus(status string) bool {
	switch status {
	case "confirmed", "in_progress", "blocked", "monitoring", "resolved":
		return true
	default:
		return false
	}
}

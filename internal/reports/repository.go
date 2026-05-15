package reports

import (
	"context"
	"database/sql"
	"encoding/json"
)

type Repository interface {
	Create(ctx context.Context, report Report) (Report, error)
	FindByID(ctx context.Context, id string) (Report, error)
	ListSummaries(ctx context.Context) ([]ReportSummary, error)
}

type RiskAssessmentRepository interface {
	Create(ctx context.Context, assessment RiskAssessment) (RiskAssessment, error)
	FindLatestByConversationID(ctx context.Context, conversationID string) (RiskAssessment, error)
}

type ResponseMessageRepository interface {
	Create(ctx context.Context, message ResponseMessage) (ResponseMessage, error)
	ListByConversationID(ctx context.Context, conversationID string) ([]ResponseMessage, error)
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, report Report) (Report, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO reports (
			id, conversation_id, channel, external_message_id, original_text,
			translated_text, summary, language, category, urgency, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`, report.ID, report.ConversationID, report.Channel, report.ExternalMessageID, report.OriginalText,
		report.TranslatedText, report.Summary, report.Language, report.Category, report.Urgency, report.CreatedAt)
	return report, err
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Report, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, conversation_id, channel, external_message_id, original_text,
			translated_text, summary, language, category, urgency, created_at
		FROM reports
		WHERE id = $1
	`, id)

	var report Report
	err := row.Scan(&report.ID, &report.ConversationID, &report.Channel, &report.ExternalMessageID,
		&report.OriginalText, &report.TranslatedText, &report.Summary, &report.Language,
		&report.Category, &report.Urgency, &report.CreatedAt)
	return report, err
}

func (r *PostgresRepository) ListSummaries(ctx context.Context) ([]ReportSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT r.id, r.conversation_id, r.channel, r.external_message_id, r.original_text,
			r.translated_text, r.summary, r.language, r.category, r.urgency, r.created_at,
			c.public_case_id, c.status, c.assigned_team, c.progress, c.resolution_note,
			ra.id, ra.report_id, ra.conversation_id, ra.risk_score, ra.risk_level, ra.categories,
			ra.location_mentions, ra.actors_mentioned, ra.recommended_action,
			ra.safe_follow_up_question, ra.explanation, ra.created_at
		FROM reports r
		JOIN conversations c ON c.id = r.conversation_id
		LEFT JOIN LATERAL (
			SELECT *
			FROM risk_assessments
			WHERE report_id = r.id
			ORDER BY created_at DESC
			LIMIT 1
		) ra ON true
		ORDER BY r.created_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []ReportSummary
	for rows.Next() {
		var summary ReportSummary
		var categories, locations, actors []byte
		if err := rows.Scan(&summary.ID, &summary.ConversationID, &summary.Channel, &summary.ExternalMessageID,
			&summary.OriginalText, &summary.TranslatedText, &summary.Summary, &summary.Language,
			&summary.Category, &summary.Urgency, &summary.CreatedAt, &summary.PublicCaseID,
			&summary.ConversationStatus, &summary.AssignedTeam, &summary.Progress,
			&summary.ResolutionNote, &summary.RiskAssessment.ID, &summary.RiskAssessment.ReportID,
			&summary.RiskAssessment.ConversationID, &summary.RiskAssessment.RiskScore,
			&summary.RiskAssessment.RiskLevel, &categories, &locations, &actors,
			&summary.RiskAssessment.RecommendedAction, &summary.RiskAssessment.SafeFollowUpQuestion,
			&summary.RiskAssessment.Explanation, &summary.RiskAssessment.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(categories, &summary.RiskAssessment.Categories)
		_ = json.Unmarshal(locations, &summary.RiskAssessment.LocationMentions)
		_ = json.Unmarshal(actors, &summary.RiskAssessment.ActorsMentioned)
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

type PostgresRiskAssessmentRepository struct {
	db *sql.DB
}

func NewPostgresRiskAssessmentRepository(db *sql.DB) *PostgresRiskAssessmentRepository {
	return &PostgresRiskAssessmentRepository{db: db}
}

func (r *PostgresRiskAssessmentRepository) Create(ctx context.Context, assessment RiskAssessment) (RiskAssessment, error) {
	categories, err := json.Marshal(assessment.Categories)
	if err != nil {
		return RiskAssessment{}, err
	}
	locations, err := json.Marshal(assessment.LocationMentions)
	if err != nil {
		return RiskAssessment{}, err
	}
	actors, err := json.Marshal(assessment.ActorsMentioned)
	if err != nil {
		return RiskAssessment{}, err
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO risk_assessments (
			id, report_id, conversation_id, risk_score, risk_level, categories,
			location_mentions, actors_mentioned, recommended_action,
			safe_follow_up_question, explanation, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`, assessment.ID, assessment.ReportID, assessment.ConversationID, assessment.RiskScore, assessment.RiskLevel,
		categories, locations, actors, assessment.RecommendedAction, assessment.SafeFollowUpQuestion,
		assessment.Explanation, assessment.CreatedAt)
	return assessment, err
}

func (r *PostgresRiskAssessmentRepository) FindLatestByConversationID(ctx context.Context, conversationID string) (RiskAssessment, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, report_id, conversation_id, risk_score, risk_level, categories,
			location_mentions, actors_mentioned, recommended_action,
			safe_follow_up_question, explanation, created_at
		FROM risk_assessments
		WHERE conversation_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`, conversationID)

	var assessment RiskAssessment
	var categories, locations, actors []byte
	if err := row.Scan(&assessment.ID, &assessment.ReportID, &assessment.ConversationID,
		&assessment.RiskScore, &assessment.RiskLevel, &categories, &locations, &actors,
		&assessment.RecommendedAction, &assessment.SafeFollowUpQuestion, &assessment.Explanation,
		&assessment.CreatedAt); err != nil {
		return RiskAssessment{}, err
	}
	_ = json.Unmarshal(categories, &assessment.Categories)
	_ = json.Unmarshal(locations, &assessment.LocationMentions)
	_ = json.Unmarshal(actors, &assessment.ActorsMentioned)
	return assessment, nil
}

type PostgresResponseMessageRepository struct {
	db *sql.DB
}

func NewPostgresResponseMessageRepository(db *sql.DB) *PostgresResponseMessageRepository {
	return &PostgresResponseMessageRepository{db: db}
}

func (r *PostgresResponseMessageRepository) Create(ctx context.Context, message ResponseMessage) (ResponseMessage, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO response_messages (
			id, conversation_id, responder_id, channel, message,
			delivery_status, provider_message_id, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, message.ID, message.ConversationID, message.ResponderID, message.Channel, message.Message,
		message.DeliveryStatus, message.ProviderMessageID, message.CreatedAt)
	return message, err
}

func (r *PostgresResponseMessageRepository) ListByConversationID(ctx context.Context, conversationID string) ([]ResponseMessage, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, conversation_id, responder_id, channel, message,
			delivery_status, provider_message_id, created_at
		FROM response_messages
		WHERE conversation_id = $1
		ORDER BY created_at ASC
	`, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []ResponseMessage
	for rows.Next() {
		var message ResponseMessage
		if err := rows.Scan(&message.ID, &message.ConversationID, &message.ResponderID,
			&message.Channel, &message.Message, &message.DeliveryStatus,
			&message.ProviderMessageID, &message.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

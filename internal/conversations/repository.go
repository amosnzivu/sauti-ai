package conversations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/andela/sauti-ai/internal/domain"
)

type Repository interface {
	Create(ctx context.Context, conversation Conversation) (Conversation, error)
	FindByID(ctx context.Context, id string) (Conversation, error)
	UpdateWorkflow(ctx context.Context, conversation Conversation) (Conversation, error)
	FindByChannelIdentity(ctx context.Context, channel, externalUserID string) (Conversation, error)
	LinkChannelIdentity(ctx context.Context, identity ChannelIdentity) error
}

var ErrNotFound = errors.New("conversation not found")

func NewConversation(now time.Time) Conversation {
	return Conversation{
		ID:           domain.NewID("conv"),
		PublicCaseID: domain.NewPublicCaseID(now),
		Status:       "open",
		RiskLevel:    "low",
		AssignedTeam: "",
		Progress:     0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func HashExternalUserID(channel, externalUserID string) string {
	sum := sha256.Sum256([]byte(channel + ":" + externalUserID))
	return hex.EncodeToString(sum[:])
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, c Conversation) (Conversation, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO conversations (
			id, public_case_id, status, risk_level, assigned_team,
			progress, resolution_note, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, c.ID, c.PublicCaseID, c.Status, c.RiskLevel, c.AssignedTeam, c.Progress, c.ResolutionNote, c.CreatedAt, c.UpdatedAt)
	return c, err
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (Conversation, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, public_case_id, status, risk_level, assigned_team,
			progress, resolution_note, created_at, updated_at
		FROM conversations
		WHERE id = $1
	`, id)

	var c Conversation
	if err := row.Scan(&c.ID, &c.PublicCaseID, &c.Status, &c.RiskLevel, &c.AssignedTeam,
		&c.Progress, &c.ResolutionNote, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Conversation{}, ErrNotFound
		}
		return Conversation{}, err
	}
	return c, nil
}

func (r *PostgresRepository) UpdateWorkflow(ctx context.Context, c Conversation) (Conversation, error) {
	result, err := r.db.ExecContext(ctx, `
		UPDATE conversations
		SET status = $2, assigned_team = $3, progress = $4, resolution_note = $5, updated_at = $6
		WHERE id = $1
	`, c.ID, c.Status, c.AssignedTeam, c.Progress, c.ResolutionNote, c.UpdatedAt)
	if err != nil {
		return Conversation{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Conversation{}, err
	}
	if affected == 0 {
		return Conversation{}, ErrNotFound
	}
	return c, nil
}

func (r *PostgresRepository) FindByChannelIdentity(ctx context.Context, channel, externalUserID string) (Conversation, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT c.id, c.public_case_id, c.status, c.risk_level, c.assigned_team,
			c.progress, c.resolution_note, c.created_at, c.updated_at
		FROM conversations c
		JOIN channel_identities ci ON ci.conversation_id = c.id
		WHERE ci.channel = $1 AND ci.external_user_hash = $2
	`, channel, HashExternalUserID(channel, externalUserID))

	var c Conversation
	if err := row.Scan(&c.ID, &c.PublicCaseID, &c.Status, &c.RiskLevel, &c.AssignedTeam,
		&c.Progress, &c.ResolutionNote, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Conversation{}, ErrNotFound
		}
		return Conversation{}, err
	}
	return c, nil
}

func (r *PostgresRepository) LinkChannelIdentity(ctx context.Context, identity ChannelIdentity) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO channel_identities (
			id, conversation_id, channel, external_user_hash, reply_address_encrypted,
			consent_to_contact, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (channel, external_user_hash) DO NOTHING
	`, identity.ID, identity.ConversationID, identity.Channel, identity.ExternalUserHash, identity.ReplyAddressEncrypted,
		identity.ConsentToContact, identity.CreatedAt, identity.UpdatedAt)
	return err
}

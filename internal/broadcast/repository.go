package broadcast

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sync"
)

var ErrNotFound = errors.New("broadcast not found")

type Repository interface {
	CreateCampaign(ctx context.Context, campaign Campaign) (Campaign, error)
	GetCampaign(ctx context.Context, id string) (Campaign, error)
	UpdateCampaign(ctx context.Context, campaign Campaign) error
	CreateRecipient(ctx context.Context, recipient Recipient) (Recipient, error)
	ListRecipients(ctx context.Context, campaignID string) ([]Recipient, error)
	CreateMember(ctx context.Context, member Member) (Member, error)
	ListMembers(ctx context.Context) ([]Member, error)
	CreateDelivery(ctx context.Context, delivery Delivery) (Delivery, error)
	ListDeliveries(ctx context.Context, campaignID string) ([]Delivery, error)
}

func HashRecipient(channel, address string) string {
	if address == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(channel + ":" + address))
	return hex.EncodeToString(sum[:])
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateCampaign(ctx context.Context, campaign Campaign) (Campaign, error) {
	channels, err := json.Marshal(campaign.TargetChannels)
	if err != nil {
		return Campaign{}, err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO broadcast_campaigns (
			id, title, purpose, target_region, target_channels, body, voice_script,
			language, priority, status, created_by, approved_by, approved_at,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
	`, campaign.ID, campaign.Title, campaign.Purpose, campaign.TargetRegion, channels, campaign.Body,
		campaign.VoiceScript, campaign.Language, campaign.Priority, campaign.Status, campaign.CreatedBy,
		campaign.ApprovedBy, campaign.ApprovedAt, campaign.CreatedAt, campaign.UpdatedAt)
	return campaign, err
}

func (r *PostgresRepository) GetCampaign(ctx context.Context, id string) (Campaign, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, title, purpose, target_region, target_channels, body, voice_script,
			language, priority, status, created_by, approved_by, approved_at,
			created_at, updated_at
		FROM broadcast_campaigns
		WHERE id = $1
	`, id)

	var campaign Campaign
	var targetChannels []byte
	if err := row.Scan(&campaign.ID, &campaign.Title, &campaign.Purpose, &campaign.TargetRegion,
		&targetChannels, &campaign.Body, &campaign.VoiceScript, &campaign.Language, &campaign.Priority,
		&campaign.Status, &campaign.CreatedBy, &campaign.ApprovedBy, &campaign.ApprovedAt,
		&campaign.CreatedAt, &campaign.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Campaign{}, ErrNotFound
		}
		return Campaign{}, err
	}
	if err := json.Unmarshal(targetChannels, &campaign.TargetChannels); err != nil {
		return Campaign{}, err
	}
	return campaign, nil
}

func (r *PostgresRepository) UpdateCampaign(ctx context.Context, campaign Campaign) error {
	channels, err := json.Marshal(campaign.TargetChannels)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		UPDATE broadcast_campaigns
		SET title = $2, purpose = $3, target_region = $4, target_channels = $5,
			body = $6, voice_script = $7, language = $8, priority = $9,
			status = $10, created_by = $11, approved_by = $12, approved_at = $13,
			updated_at = $14
		WHERE id = $1
	`, campaign.ID, campaign.Title, campaign.Purpose, campaign.TargetRegion, channels,
		campaign.Body, campaign.VoiceScript, campaign.Language, campaign.Priority,
		campaign.Status, campaign.CreatedBy, campaign.ApprovedBy, campaign.ApprovedAt,
		campaign.UpdatedAt)
	return err
}

func (r *PostgresRepository) CreateRecipient(ctx context.Context, recipient Recipient) (Recipient, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO broadcast_recipients (
			id, broadcast_campaign_id, channel, recipient_hash, reply_address_encrypted,
			consent, language, region, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, recipient.ID, recipient.BroadcastCampaignID, recipient.Channel, recipient.RecipientHash,
		recipient.ReplyAddressEncrypted, recipient.Consent, recipient.Language, recipient.Region,
		recipient.CreatedAt)
	return recipient, err
}

func (r *PostgresRepository) ListRecipients(ctx context.Context, campaignID string) ([]Recipient, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, broadcast_campaign_id, channel, recipient_hash, reply_address_encrypted,
			consent, language, region, created_at
		FROM broadcast_recipients
		WHERE broadcast_campaign_id = $1
		ORDER BY created_at ASC
	`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipients []Recipient
	for rows.Next() {
		var recipient Recipient
		if err := rows.Scan(&recipient.ID, &recipient.BroadcastCampaignID, &recipient.Channel,
			&recipient.RecipientHash, &recipient.ReplyAddressEncrypted, &recipient.Consent,
			&recipient.Language, &recipient.Region, &recipient.CreatedAt); err != nil {
			return nil, err
		}
		recipients = append(recipients, recipient)
	}
	return recipients, rows.Err()
}

func (r *PostgresRepository) CreateMember(ctx context.Context, member Member) (Member, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO platform_members (
			id, name, role, channel, recipient_hash, consent, language, region, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, member.ID, member.Name, member.Role, member.Channel, member.RecipientHash,
		member.Consent, member.Language, member.Region, member.CreatedAt)
	return member, err
}

func (r *PostgresRepository) ListMembers(ctx context.Context) ([]Member, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, role, channel, recipient_hash, consent, language, region, created_at
		FROM platform_members
		ORDER BY created_at DESC
		LIMIT 200
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []Member
	for rows.Next() {
		var member Member
		if err := rows.Scan(&member.ID, &member.Name, &member.Role, &member.Channel,
			&member.RecipientHash, &member.Consent, &member.Language, &member.Region,
			&member.CreatedAt); err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, rows.Err()
}

func (r *PostgresRepository) CreateDelivery(ctx context.Context, delivery Delivery) (Delivery, error) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO broadcast_deliveries (
			id, broadcast_campaign_id, broadcast_recipient_id, channel, status,
			provider_message_id, error_message, sent_at, delivered_at, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, delivery.ID, delivery.BroadcastCampaignID, nullableString(delivery.BroadcastRecipientID),
		delivery.Channel, delivery.Status, delivery.ProviderMessageID, delivery.ErrorMessage,
		delivery.SentAt, delivery.DeliveredAt, delivery.CreatedAt)
	return delivery, err
}

func (r *PostgresRepository) ListDeliveries(ctx context.Context, campaignID string) ([]Delivery, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, broadcast_campaign_id, COALESCE(broadcast_recipient_id, ''), channel, status,
			provider_message_id, error_message, sent_at, delivered_at, created_at
		FROM broadcast_deliveries
		WHERE broadcast_campaign_id = $1
		ORDER BY created_at ASC
	`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []Delivery
	for rows.Next() {
		var delivery Delivery
		if err := rows.Scan(&delivery.ID, &delivery.BroadcastCampaignID, &delivery.BroadcastRecipientID,
			&delivery.Channel, &delivery.Status, &delivery.ProviderMessageID, &delivery.ErrorMessage,
			&delivery.SentAt, &delivery.DeliveredAt, &delivery.CreatedAt); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, delivery)
	}
	return deliveries, rows.Err()
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

type MemoryRepository struct {
	mu         sync.Mutex
	campaigns  map[string]Campaign
	recipients map[string][]Recipient
	members    []Member
	deliveries map[string][]Delivery
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		campaigns:  map[string]Campaign{},
		recipients: map[string][]Recipient{},
		members:    []Member{},
		deliveries: map[string][]Delivery{},
	}
}

func (r *MemoryRepository) CreateCampaign(_ context.Context, campaign Campaign) (Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.campaigns[campaign.ID] = campaign
	return campaign, nil
}

func (r *MemoryRepository) GetCampaign(_ context.Context, id string) (Campaign, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	campaign, ok := r.campaigns[id]
	if !ok {
		return Campaign{}, ErrNotFound
	}
	return campaign, nil
}

func (r *MemoryRepository) UpdateCampaign(_ context.Context, campaign Campaign) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.campaigns[campaign.ID]; !ok {
		return ErrNotFound
	}
	r.campaigns[campaign.ID] = campaign
	return nil
}

func (r *MemoryRepository) CreateRecipient(_ context.Context, recipient Recipient) (Recipient, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recipients[recipient.BroadcastCampaignID] = append(r.recipients[recipient.BroadcastCampaignID], recipient)
	return recipient, nil
}

func (r *MemoryRepository) ListRecipients(_ context.Context, campaignID string) ([]Recipient, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	recipients := append([]Recipient(nil), r.recipients[campaignID]...)
	return recipients, nil
}

func (r *MemoryRepository) CreateMember(_ context.Context, member Member) (Member, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.members = append([]Member{member}, r.members...)
	return member, nil
}

func (r *MemoryRepository) ListMembers(_ context.Context) ([]Member, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Member(nil), r.members...), nil
}

func (r *MemoryRepository) CreateDelivery(_ context.Context, delivery Delivery) (Delivery, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deliveries[delivery.BroadcastCampaignID] = append(r.deliveries[delivery.BroadcastCampaignID], delivery)
	return delivery, nil
}

func (r *MemoryRepository) ListDeliveries(_ context.Context, campaignID string) ([]Delivery, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	deliveries := append([]Delivery(nil), r.deliveries[campaignID]...)
	return deliveries, nil
}

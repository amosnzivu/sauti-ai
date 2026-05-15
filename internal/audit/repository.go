package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
)

type Repository interface {
	Create(ctx context.Context, log Log) error
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, log Log) error {
	metadata, err := json.Marshal(log.Metadata)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO audit_logs (
			id, actor_type, actor_id, action, resource_type, resource_id, metadata, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, log.ID, log.ActorType, log.ActorID, log.Action, log.ResourceType, log.ResourceID, metadata, log.CreatedAt)
	return err
}

type MemoryRepository struct {
	mu   sync.Mutex
	logs []Log
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{}
}

func (r *MemoryRepository) Create(_ context.Context, log Log) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, log)
	return nil
}

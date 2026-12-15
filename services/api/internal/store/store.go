package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("not found")
	ErrNoDraft  = errors.New("no draft survey")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func mapNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	return err
}

type Audit struct {
	OrganizationID *string
	UserID         *string
	EventType      string
	Metadata       map[string]any
}

func (s *Store) RecordAudit(ctx context.Context, event Audit) {
	metadata := event.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}

	payload, err := json.Marshal(metadata)
	if err != nil {
		payload = []byte("{}")
	}
	_, _ = s.pool.Exec(ctx,
		`INSERT INTO audit_events (organization_id, user_id, event_type, metadata)
		 VALUES ($1, $2, $3, $4)`,
		event.OrganizationID, event.UserID, event.EventType, payload,
	)
}

func FormatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339)
}

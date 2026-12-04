// Package store keeps the user events in Postgres.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the database/sql driver "pgx" for the migrations

	"ciba-event-service/internal/events"
)

const pingTimeout = 2 * time.Second

//go:embed migrations/*.sql
var migrations embed.FS

const insertUserEvent = `
INSERT INTO user_event (id, time, type, realm_id, realm_name, client_id, user_id, session_id, ip_address, error, details)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (id) DO NOTHING`

type Store struct {
	pool *pgxpool.Pool
}

// Open migrates the database to the latest schema and connects the pool.
func Open(ctx context.Context, url string) (*Store, error) {
	if err := migrateUp(url); err != nil {
		return nil, err
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

// IsHealthy reports whether the database answers.
func (s *Store) IsHealthy() bool {
	ctx, cancel := context.WithTimeout(context.Background(), pingTimeout)
	defer cancel()
	return s.pool.Ping(ctx) == nil
}

// Save stores a user event. An event that is already stored is left unchanged, so a redelivered
// event is not stored twice.
func (s *Store) Save(ctx context.Context, event events.UserEvent) error {
	var eventTime *time.Time
	if event.Time != 0 {
		t := time.UnixMilli(event.Time).UTC()
		eventTime = &t
	}
	var details map[string]string
	if len(event.Details) > 0 {
		details = event.Details
	}

	_, err := s.pool.Exec(ctx, insertUserEvent,
		event.ID, eventTime, event.Type,
		nullIfEmpty(event.RealmID), nullIfEmpty(event.RealmName), nullIfEmpty(event.ClientID),
		nullIfEmpty(event.UserID), nullIfEmpty(event.SessionID), nullIfEmpty(event.IPAddress),
		nullIfEmpty(event.Error), details,
	)
	if err != nil {
		return fmt.Errorf("insert user event %s: %w", event.ID, err)
	}
	return nil
}

func migrateUp(url string) error {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return fmt.Errorf("open database for migrations: %w", err)
	}
	defer db.Close()

	driver, err := pgx.WithInstance(db, &pgx.Config{})
	if err != nil {
		return fmt.Errorf("create migration driver: %w", err)
	}
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func nullIfEmpty(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

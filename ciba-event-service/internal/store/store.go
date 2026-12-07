// Package store is the Postgres database of the service: connection pool, migrations and health.
// The repositories that read and write the tables live in the business packages.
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
)

const pingTimeout = 2 * time.Second

//go:embed migrations/*.sql
var migrations embed.FS

// Store is the connection pool to the database of the service.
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

// Close closes all connections of the pool.
func (s *Store) Close() {
	s.pool.Close()
}

// IsHealthy reports whether the database answers.
func (s *Store) IsHealthy(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	return s.pool.Ping(ctx) == nil
}

// Pool is the connection pool for the repositories.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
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

package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// These configure the pool. They do not open all connections immediately.
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(5)
	db.SetConnMaxIdleTime(10 * time.Minute)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Touch(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO user_presence (user_id, last_seen)
		VALUES ($1, NOW())
		ON CONFLICT (user_id)
		DO UPDATE SET last_seen = EXCLUDED.last_seen
	`, userID)
	return err
}

func (s *Store) IsOnline(ctx context.Context, userID string, timeout time.Duration) (bool, error) {
	var online bool
	err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM user_presence
			WHERE user_id = $1
			  AND last_seen >= NOW() - ($2 * INTERVAL '1 second')
		)
	`, userID, timeout.Seconds()).Scan(&online)
	return online, err
}

func (s *Store) Close() error {
	return s.db.Close()
}

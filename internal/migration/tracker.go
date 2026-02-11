package migration

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// MigrationRecord represents a row in the _ysa_migrations table
type MigrationRecord struct {
	ID        int
	Module    string
	Version   string
	Batch     int
	AppliedAt time.Time
}

// Tracker manages the _ysa_migrations table
type Tracker struct {
	pool *pgxpool.Pool
}

// NewTracker creates a new migration tracker
func NewTracker(pool *pgxpool.Pool) *Tracker {
	return &Tracker{pool: pool}
}

// EnsureTable creates the _ysa_migrations table if it doesn't exist
func (t *Tracker) EnsureTable(ctx context.Context) error {
	_, err := t.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS _ysa_migrations (
			id         SERIAL PRIMARY KEY,
			module     VARCHAR(255) NOT NULL,
			version    VARCHAR(255) NOT NULL,
			batch      INTEGER NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE(module, version)
		)
	`)
	return err
}

// GetApplied returns a map of already applied migrations
func (t *Tracker) GetApplied(ctx context.Context) (map[string]bool, error) {
	applied := make(map[string]bool)

	rows, err := t.pool.Query(ctx, `SELECT module, version FROM _ysa_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var module, version string
		if err := rows.Scan(&module, &version); err != nil {
			return nil, err
		}
		applied[module+":"+version] = true
	}

	return applied, rows.Err()
}

// GetNextBatch returns the next batch number
func (t *Tracker) GetNextBatch(ctx context.Context) (int, error) {
	var batch int
	err := t.pool.QueryRow(ctx, `SELECT COALESCE(MAX(batch), 0) + 1 FROM _ysa_migrations`).Scan(&batch)
	return batch, err
}

// RecordMigration records a migration as applied
func (t *Tracker) RecordMigration(ctx context.Context, module, version string, batch int) error {
	_, err := t.pool.Exec(ctx,
		`INSERT INTO _ysa_migrations (module, version, batch) VALUES ($1, $2, $3)`,
		module, version, batch,
	)
	return err
}

// RemoveMigration removes a migration record by ID
func (t *Tracker) RemoveMigration(ctx context.Context, id int) error {
	_, err := t.pool.Exec(ctx, `DELETE FROM _ysa_migrations WHERE id = $1`, id)
	return err
}

// GetLastBatch returns all migrations from the most recent batch
func (t *Tracker) GetLastBatch(ctx context.Context) ([]MigrationRecord, error) {
	rows, err := t.pool.Query(ctx, `
		SELECT id, module, version, batch, applied_at 
		FROM _ysa_migrations 
		WHERE batch = (SELECT COALESCE(MAX(batch), 0) FROM _ysa_migrations)
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []MigrationRecord
	for rows.Next() {
		var r MigrationRecord
		if err := rows.Scan(&r.ID, &r.Module, &r.Version, &r.Batch, &r.AppliedAt); err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	return records, rows.Err()
}

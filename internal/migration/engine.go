package migration

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Engine handles database migrations
type Engine struct {
	pool    *pgxpool.Pool
	tracker *Tracker
}

// NewEngine creates a new migration engine
func NewEngine(pool *pgxpool.Pool) *Engine {
	return &Engine{
		pool:    pool,
		tracker: NewTracker(pool),
	}
}

// MigrationFile represents a discovered migration file
type MigrationFile struct {
	Module   string
	Version  string
	FileName string
	FilePath string
}

// RunMigrations discovers and runs all pending up migrations
func (e *Engine) RunMigrations(ctx context.Context, modulesDir string) (int, error) {
	// Ensure tracker table exists
	if err := e.tracker.EnsureTable(ctx); err != nil {
		return 0, fmt.Errorf("failed to setup migrations table: %w", err)
	}

	// Discover migration files
	files, err := e.discoverMigrations(modulesDir, "up")
	if err != nil {
		return 0, fmt.Errorf("failed to discover migrations: %w", err)
	}

	// Get already applied migrations
	applied, err := e.tracker.GetApplied(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Get next batch number
	batch, err := e.tracker.GetNextBatch(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get next batch: %w", err)
	}

	count := 0
	for _, f := range files {
		key := f.Module + ":" + f.Version
		if applied[key] {
			continue
		}

		// Read and execute migration
		sql, err := os.ReadFile(f.FilePath)
		if err != nil {
			return count, fmt.Errorf("failed to read migration %s: %w", f.FilePath, err)
		}

		log.Printf("Migrating: %s/%s", f.Module, f.FileName)
		if _, err := e.pool.Exec(ctx, string(sql)); err != nil {
			return count, fmt.Errorf("migration %s failed: %w", f.FileName, err)
		}

		if err := e.tracker.RecordMigration(ctx, f.Module, f.Version, batch); err != nil {
			return count, fmt.Errorf("failed to record migration %s: %w", f.FileName, err)
		}

		count++
	}

	return count, nil
}

// RollbackLastBatch rolls back all migrations from the last batch
func (e *Engine) RollbackLastBatch(ctx context.Context, modulesDir string) (int, error) {
	// Ensure tracker table exists
	if err := e.tracker.EnsureTable(ctx); err != nil {
		return 0, fmt.Errorf("failed to setup migrations table: %w", err)
	}

	// Get last batch migrations
	records, err := e.tracker.GetLastBatch(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get last batch: %w", err)
	}

	if len(records) == 0 {
		return 0, nil
	}

	count := 0
	// Roll back in reverse order
	for i := len(records) - 1; i >= 0; i-- {
		r := records[i]
		// Find the corresponding down migration file
		downFile := filepath.Join(modulesDir, r.Module, "migrations", r.Version+".down.sql")
		if _, err := os.Stat(downFile); os.IsNotExist(err) {
			return count, fmt.Errorf("down migration not found: %s", downFile)
		}

		sql, err := os.ReadFile(downFile)
		if err != nil {
			return count, fmt.Errorf("failed to read down migration %s: %w", downFile, err)
		}

		log.Printf("Rolling back: %s/%s", r.Module, r.Version)
		if _, err := e.pool.Exec(ctx, string(sql)); err != nil {
			return count, fmt.Errorf("rollback %s failed: %w", r.Version, err)
		}

		if err := e.tracker.RemoveMigration(ctx, r.ID); err != nil {
			return count, fmt.Errorf("failed to remove migration record: %w", err)
		}

		count++
	}

	return count, nil
}

// discoverMigrations finds all migration files of a given direction (up/down)
func (e *Engine) discoverMigrations(modulesDir, direction string) ([]MigrationFile, error) {
	var files []MigrationFile

	modules, err := os.ReadDir(modulesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return files, nil
		}
		return nil, err
	}

	for _, mod := range modules {
		if !mod.IsDir() {
			continue
		}

		migrationsPath := filepath.Join(modulesDir, mod.Name(), "migrations")
		entries, err := os.ReadDir(migrationsPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}

		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasSuffix(name, "."+direction+".sql") {
				continue
			}

			// Extract version: "001_create_users.up.sql" → "001_create_users"
			version := strings.TrimSuffix(name, "."+direction+".sql")

			files = append(files, MigrationFile{
				Module:   mod.Name(),
				Version:  version,
				FileName: name,
				FilePath: filepath.Join(migrationsPath, name),
			})
		}
	}

	// Sort by module name then version
	sort.Slice(files, func(i, j int) bool {
		if files[i].Module == files[j].Module {
			return files[i].Version < files[j].Version
		}
		return files[i].Module < files[j].Module
	})

	return files, nil
}

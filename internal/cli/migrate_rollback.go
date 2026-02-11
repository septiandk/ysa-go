package cli

import (
	"context"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/septiandk/ysa-go/internal/config"
	"github.com/septiandk/ysa-go/internal/database"
	"github.com/septiandk/ysa-go/internal/migration"
)

var migrateRollbackCmd = &cobra.Command{
	Use:   "migrate:rollback",
	Short: "Rollback the last migration batch",
	Long:  `Roll back all migrations from the most recent batch.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		pool, err := database.NewDBPool(cfg.Database)
		if err != nil {
			return fmt.Errorf("failed to connect to database: %w", err)
		}
		defer pool.Close()

		ctx := context.Background()
		engine := migration.NewEngine(pool)

		count, err := engine.RollbackLastBatch(ctx, "modules")
		if err != nil {
			return fmt.Errorf("rollback failed: %w", err)
		}

		if count == 0 {
			log.Println("No migrations to roll back.")
		} else {
			log.Printf("Rolled back %d migration(s) successfully.\n", count)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(migrateRollbackCmd)
}

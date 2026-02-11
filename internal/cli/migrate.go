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

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run pending database migrations",
	Long:  `Execute all pending database migrations from registered modules.`,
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

		count, err := engine.RunMigrations(ctx, "modules")
		if err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}

		if count == 0 {
			log.Println("No pending migrations.")
		} else {
			log.Printf("Ran %d migration(s) successfully.\n", count)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}

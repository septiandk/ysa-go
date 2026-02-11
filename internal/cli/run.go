package cli

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/septiandk/ysa-go/internal/config"
	"github.com/septiandk/ysa-go/internal/core"
	"github.com/septiandk/ysa-go/modules/auth"
	"github.com/septiandk/ysa-go/modules/compprofile"
	"github.com/septiandk/ysa-go/modules/dashboard"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the YSA application server",
	Long:  `Start the GoFiber HTTP/HTTPS server with all registered modules.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		app, err := core.NewApp(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize app: %w", err)
		}
		defer app.Close()

		// Register built-in modules
		app.RegisterModule(auth.New())
		app.RegisterModule(dashboard.New())
		app.RegisterModule(compprofile.New())

		log.Println("Starting YSA application...")
		return app.Start()
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}

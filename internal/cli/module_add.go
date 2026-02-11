package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/septiandk/ysa-go/internal/module"
)

var moduleAddCmd = &cobra.Command{
	Use:   "module:add <git-url>",
	Short: "Install a module from a Git repository",
	Long:  `Clones a module from a Git URL into the 'modules/' directory and removes its .git folder.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		gitURL := args[0]

		// extract repo name from URL as basic folder name
		// e.g. github.com/user/ysa-blog -> ysa-blog
		baseName := filepath.Base(gitURL)
		ext := filepath.Ext(baseName)
		if ext == ".git" {
			baseName = baseName[:len(baseName)-4]
		}

		targetDir := filepath.Join("modules", baseName)

		fmt.Printf("Installing module from %s...\n", gitURL)

		if err := module.PullModule(baseName, gitURL, targetDir); err != nil {
			return err
		}

		fmt.Printf("Module installed to %s\n", targetDir)
		fmt.Println("Register it in 'main.go' and run 'ysa migrate' to apply changes.")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(moduleAddCmd)
}

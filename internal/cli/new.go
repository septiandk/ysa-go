package cli

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"

	"github.com/spf13/cobra"
	"github.com/septiandk/ysa-go/templates"
)

var newCmd = &cobra.Command{
	Use:   "new [project-name]",
	Short: "Create a new YSA project",
	Long:  `Scaffold a new YSA project with the recommended directory structure and default configuration.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]
		projectDir := filepath.Join(".", projectName)

		if _, err := os.Stat(projectDir); !os.IsNotExist(err) {
			return fmt.Errorf("directory '%s' already exists", projectName)
		}

		fmt.Printf("Creating new project: %s...\n", projectName)

		if err := os.MkdirAll(projectDir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		// Template data
		data := struct {
			Name         string
			ModuleName   string
			RandomSecret string
		}{
			Name:         projectName,
			ModuleName:   projectName, // Default module name to project name
			RandomSecret: generateRandomSecret(),
		}

		// Files to generate
		files := map[string]string{
			"project/main.go.tmpl":    filepath.Join(projectDir, "main.go"),
			"project/config.yml.tmpl": filepath.Join(projectDir, "config.yml"),
			"project/go.mod.tmpl":     filepath.Join(projectDir, "go.mod"),
			"project/.env.tmpl":       filepath.Join(projectDir, ".env"),
		}

		// Render templates
		for tmplPath, targetPath := range files {
			tmplContent, err := templates.ProjectFiles.ReadFile(tmplPath)
			if err != nil {
				return fmt.Errorf("failed to read template %s: %w", tmplPath, err)
			}

			// Create target file
			f, err := os.Create(targetPath)
			if err != nil {
				return fmt.Errorf("failed to create file %s: %w", targetPath, err)
			}
			defer f.Close()

			t, err := template.New(filepath.Base(tmplPath)).Parse(string(tmplContent))
			if err != nil {
				return fmt.Errorf("failed to parse template %s: %w", tmplPath, err)
			}

			if err := t.Execute(f, data); err != nil {
				return fmt.Errorf("failed to execute template %s: %w", tmplPath, err)
			}
		}

		// Initialize git
		fmt.Println("Initializing git...")
		exec.Command("git", "init", projectDir).Run()

		// Run go mod tidy
		fmt.Println("Tidying dependencies...")
		cmdTidy := exec.Command("go", "mod", "tidy")
		cmdTidy.Dir = projectDir
		if err := cmdTidy.Run(); err != nil {
			fmt.Printf("Warning: direct 'go mod tidy' failed (expected if local replace is used). Run it manually inside '%s'.\n", projectName)
		}

		fmt.Printf("\nProject '%s' created successfully!\n", projectName)
		fmt.Printf("cd %s\n", projectName)
		fmt.Printf("go run main.go\n")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}

func generateRandomSecret() string {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "fallback-random-secret"
	}
	return hex.EncodeToString(bytes)
}

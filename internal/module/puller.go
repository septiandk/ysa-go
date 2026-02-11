package module

import (
	"fmt"
	"os"
	"os/exec"
)

// PullModule clones a git repository into the modules directory
func PullModule(name, gitURL, targetDir string) error {
	// Check if git is installed
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git is not installed")
	}

	// Clone
	cmd := exec.Command("git", "clone", gitURL, targetDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to clone module: %w", err)
	}

	// Remove .git directory to avoid nested repos
	if err := os.RemoveAll(targetDir + "/.git"); err != nil {
		return fmt.Errorf("failed to remove .git directory: %w", err)
	}

	return nil
}

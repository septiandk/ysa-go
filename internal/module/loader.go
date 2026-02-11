package module

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// Manifest represents the module.json file
type Manifest struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Description  string   `json:"description"`
	Dependencies []string `json:"dependencies"`
	Priority     int      `json:"priority"`
}

// LoadModules discovers and registers external modules from the modules/ directory
// Note: In this version, we only scan for manifests. Actual dynamic loading of Go plugins
// is complex. For ysa-go, we rely on `imports` in main.go for now, but this loader
// can be used to validate configurations or run migrations.
func LoadModules() {
	modulesDir := "modules"
	if _, err := os.Stat(modulesDir); os.IsNotExist(err) {
		return
	}

	entries, err := os.ReadDir(modulesDir)
	if err != nil {
		log.Printf("Warning: Failed to read modules directory: %v", err)
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifestPath := filepath.Join(modulesDir, entry.Name(), "module.json")
		if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
			continue
		}

		// Parse manifest
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			log.Printf("Warning: Failed to read manifest for %s: %v", entry.Name(), err)
			continue
		}

		var manifest Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			log.Printf("Warning: Failed to parse manifest for %s: %v", entry.Name(), err)
			continue
		}

		log.Printf("Module discovered: %s (%s)", manifest.Name, manifest.Version)
	}
}

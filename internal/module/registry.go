package module

import (
	"github.com/gofiber/fiber/v2"
	"github.com/septiandk/ysa-go/internal/types"
)

// Module defines the interface that all YSA modules must implement
type Module interface {
	// Name returns the unique module identifier
	Name() string

	// Description returns a human-readable description
	Description() string

	// Dependencies returns module names this module depends on
	Dependencies() []string

	// Priority returns the load order priority (lower = loaded first)
	Priority() int

	// Routes registers the module's routes with the Fiber router
	Routes(app *fiber.App, deps *types.Dependencies)

	// MigrationsDir returns the path to the module's migrations directory
	MigrationsDir() string
}

// Registry manages registered modules
type Registry struct {
	modules []Module
}

// NewRegistry creates a new module registry
func NewRegistry() *Registry {
	return &Registry{
		modules: make([]Module, 0),
	}
}

// Register adds a module to the registry
func (r *Registry) Register(m Module) {
	r.modules = append(r.modules, m)
}

// All returns all registered modules
func (r *Registry) All() []Module {
	return r.modules
}

// Get returns a module by name
func (r *Registry) Get(name string) Module {
	for _, m := range r.modules {
		if m.Name() == name {
			return m
		}
	}
	return nil
}

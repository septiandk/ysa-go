package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/septiandk/ysa-go/internal/types"
)

// AuthModule implements the Module interface
type AuthModule struct {
	handlers *Handlers
	service  *Service
}

// New creates a new auth module
func New() *AuthModule {
	return &AuthModule{}
}

func (m *AuthModule) Name() string           { return "ysa-auth" }
func (m *AuthModule) Description() string    { return "Authentication, Authorization & RBAC" }
func (m *AuthModule) Dependencies() []string { return nil }
func (m *AuthModule) Priority() int          { return 10 }
func (m *AuthModule) MigrationsDir() string  { return "modules/auth/migrations" }

// Routes registers auth routes
func (m *AuthModule) Routes(app *fiber.App, deps *types.Dependencies) {
	repo := NewRepository(deps.DB)
	m.service = NewService(repo, deps.Config.Auth.JWTSecret, deps.Config.Auth.JWTExpiry, deps.Config.Auth.BcryptCost)
	m.handlers = NewHandlers(m.service)

	// Public API endpoints
	api := app.Group("/api/auth")
	api.Post("/register", m.handlers.HandleAPIRegister)
	api.Post("/login", m.handlers.HandleAPILogin)

	// Protected API endpoints
	apiProtected := app.Group("/api/auth", JWTMiddleware(m.service))
	apiProtected.Get("/me", m.handlers.HandleAPIMe)

	// Public web pages
	app.Get("/login", m.handlers.HandleLoginPage)
	app.Post("/login", m.handlers.HandleLoginSubmit)
	app.Get("/register", m.handlers.HandleRegisterPage)
	app.Post("/register", m.handlers.HandleRegisterSubmit)
	app.Post("/logout", m.handlers.HandleLogout)
}

// GetService returns the auth service (used by other modules)
func (m *AuthModule) GetService() *Service {
	return m.service
}

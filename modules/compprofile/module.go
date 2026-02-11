package compprofile

import (
	"github.com/gofiber/fiber/v2"
	"github.com/septiandk/ysa-go/internal/types"
	"github.com/septiandk/ysa-go/modules/auth"
)

type CompProfileModule struct{}

func New() *CompProfileModule { return &CompProfileModule{} }

func (m *CompProfileModule) Name() string           { return "ysa-comp-profile" }
func (m *CompProfileModule) Description() string    { return "Company Profile & Branding" }
func (m *CompProfileModule) Dependencies() []string { return []string{"ysa-auth"} }
func (m *CompProfileModule) Priority() int          { return 30 }
func (m *CompProfileModule) MigrationsDir() string  { return "modules/compprofile/migrations" }

func (m *CompProfileModule) Routes(app *fiber.App, deps *types.Dependencies) {
	repo := NewRepository(deps.DB)
	svc := NewService(repo)
	authRepo := auth.NewRepository(deps.DB)
	authSvc := auth.NewService(authRepo, deps.Config.Auth.JWTSecret, deps.Config.Auth.JWTExpiry, deps.Config.Auth.BcryptCost)
	handlers := NewHandlers(svc, authSvc)

	// API routes
	api := app.Group("/api/company", auth.JWTMiddleware(authSvc))
	api.Get("/profile", handlers.HandleAPIGetProfile)
	api.Put("/profile", handlers.HandleAPIUpdateProfile)

	// Web routes
	web := app.Group("/dashboard/company", auth.JWTMiddleware(authSvc))
	web.Get("/", handlers.HandleCompanyPage)
	web.Post("/save", handlers.HandleCompanySaveSubmit)
}

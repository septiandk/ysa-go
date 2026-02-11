package core

import (
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/septiandk/ysa-go/internal/config"
	"github.com/septiandk/ysa-go/internal/database"
	"github.com/septiandk/ysa-go/internal/module"
	"github.com/septiandk/ysa-go/internal/types"
	"github.com/septiandk/ysa-go/web"
)

// App is the main application container
type App struct {
	Fiber    *fiber.App
	DB       *pgxpool.Pool
	Config   *config.AppConfig
	Deps     *types.Dependencies
	Registry *module.Registry
}

// NewApp creates and initializes a new YSA application
func NewApp(cfg *config.AppConfig) (*App, error) {
	// Initialize Fiber with HTML template engine
	fiberApp := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		DisableStartupMessage: false,
		ErrorHandler:          defaultErrorHandler,
	})

	pool, err := database.NewDBPool(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	deps := &types.Dependencies{
		DB:     pool,
		Config: cfg,
	}

	app := &App{
		Fiber:    fiberApp,
		DB:       pool,
		Config:   cfg,
		Deps:     deps,
		Registry: module.NewRegistry(),
	}

	// Setup middleware
	SetupMiddleware(fiberApp, cfg)

	// Serve embedded static files
	staticFS, err := fs.Sub(web.StaticFiles, "static")
	if err != nil {
		log.Printf("Warning: could not load static files: %v", err)
	} else {
		fiberApp.Use("/static", filesystem.New(filesystem.Config{
			Root: http.FS(staticFS),
		}))
	}

	// Health endpoint
	fiberApp.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    cfg.App.Name,
		})
	})

	return app, nil
}

// RegisterModule registers a module with the application
func (a *App) RegisterModule(m module.Module) {
	a.Registry.Register(m)
	m.Routes(a.Fiber, a.Deps)
	log.Printf("Module registered: %s", m.Name())
}

// Start starts the HTTP/HTTPS server
func (a *App) Start() error {
	return StartServer(a.Fiber, a.Config)
}

// Close cleans up resources
func (a *App) Close() {
	if a.DB != nil {
		a.DB.Close()
	}
}

// defaultErrorHandler handles application errors
func defaultErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}
	return c.Status(code).JSON(fiber.Map{
		"error":   true,
		"message": err.Error(),
	})
}

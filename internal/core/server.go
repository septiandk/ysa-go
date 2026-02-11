package core

import (
	"crypto/tls"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/septiandk/ysa-go/internal/config"
)

// StartServer starts the Fiber server with HTTP or HTTPS
func StartServer(app *fiber.App, cfg *config.AppConfig) error {
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("Shutting down server...")
		_ = app.Shutdown()
	}()

	if cfg.TLS.Enabled {
		// Check if cert files exist
		if _, err := os.Stat(cfg.TLS.CertFile); os.IsNotExist(err) {
			return fmt.Errorf("TLS cert file not found: %s. Run 'ysa https:generate' first", cfg.TLS.CertFile)
		}
		if _, err := os.Stat(cfg.TLS.KeyFile); os.IsNotExist(err) {
			return fmt.Errorf("TLS key file not found: %s. Run 'ysa https:generate' first", cfg.TLS.KeyFile)
		}

		tlsConfig := &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
		_ = tlsConfig // Fiber handles TLS config internally

		log.Printf("HTTPS server listening on https://%s\n", addr)
		return app.ListenTLS(addr, cfg.TLS.CertFile, cfg.TLS.KeyFile)
	}

	log.Printf("HTTP server listening on http://%s\n", addr)
	return app.Listen(addr)
}

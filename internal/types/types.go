package types

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/septiandk/ysa-go/internal/config"
)

// Dependencies holds shared dependencies injected into modules
type Dependencies struct {
	DB     *pgxpool.Pool
	Config *config.AppConfig
}

// Package service holds Teamboard's business logic. HTTP handlers stay thin
// and call into this package, which in turn uses the generated store queries
// and the policy package.
package service

import (
	"database/sql"
	"time"

	"github.com/rzhbadhon/teamboard/internal/auth"
	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/store"
)

// Services wires the dependencies every service method needs.
type Services struct {
	Cfg     config.Config
	DB      *sql.DB
	Q       *store.Queries
	Limiter *auth.Limiter
	// Now is injectable so tests can control time.
	Now func() time.Time
}

// New creates the service container.
func New(cfg config.Config, conn *sql.DB) *Services {
	return &Services{
		Cfg:     cfg,
		DB:      conn,
		Q:       store.New(conn),
		Limiter: auth.NewLimiter(cfg.LoginAttempts, cfg.LoginWindow),
		Now:     func() time.Time { return time.Now().UTC() },
	}
}

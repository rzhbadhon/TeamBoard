// Package service holds Teamboard's business logic. HTTP handlers stay thin
// and call into this package, which in turn uses the generated store queries
// and the policy package.
package service

import (
	"database/sql"
	"time"

	"github.com/rzhbadhon/Teamboard/internal/auth"
	"github.com/rzhbadhon/Teamboard/internal/config"
	"github.com/rzhbadhon/Teamboard/internal/store"
	"github.com/rzhbadhon/Teamboard/internal/week"
)

// Services wires the dependencies every service method needs.
type Services struct {
	Cfg     config.Config
	DB      *sql.DB
	Q       *store.Queries
	Limiter *auth.Limiter
	Week    week.Config
	// Now is injectable so tests can control time.
	Now func() time.Time
}

// New creates the service container.
func New(cfg config.Config, conn *sql.DB, wk week.Config) *Services {
	return &Services{
		Cfg:     cfg,
		DB:      conn,
		Q:       store.New(conn),
		Limiter: auth.NewLimiter(cfg.LoginAttempts, cfg.LoginWindow),
		Week:    wk,
		Now:     func() time.Time { return time.Now().UTC() },
	}
}

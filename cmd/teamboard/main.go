// Command teamboard is the single binary for the Teamboard app.
//
//	teamboard serve         run the web server (default)
//	teamboard migrate       apply database migrations and exit
//	teamboard create-admin  create the first administrator
//	teamboard seed          insert demo teams and accounts
package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/rzhbadhon/Teamboard/internal/config"
	"github.com/rzhbadhon/Teamboard/internal/db"
	httpapi "github.com/rzhbadhon/Teamboard/internal/http"
	"github.com/rzhbadhon/Teamboard/internal/service"
	"github.com/rzhbadhon/Teamboard/internal/week"
	"github.com/rzhbadhon/Teamboard/web"
)

// version is set by GoReleaser via -X main.version.
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command := "serve"
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}
	switch command {
	case "serve":
		return serveCommand(args)
	case "migrate":
		return migrateCommand(args)
	case "create-admin":
		return createAdminCommand(args)
	case "seed":
		return seedCommand(args)
	case "dev-reset":
		return devResetCommand(args)
	case "backup":
		return backupCommand(args)
	case "healthcheck":
		return healthcheckCommand(args)
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", command)
	}
}

func usage() {
	fmt.Print(`Teamboard - self-hosted team task manager
` + version + `

Usage: teamboard <command> [flags]

Commands:
  serve          Run the web server (default)
  migrate        Apply the embedded database migrations and exit
  create-admin   Create the first administrator account
  seed           Insert demo teams and one fake account per role (never in production)
  dev-reset      DEV ONLY: wipe the local database, re-migrate and re-seed it
  backup         Write a consistent database + uploads snapshot
  healthcheck    Check that the local server answers /healthz

Configuration is read from TEAMBOARD_* environment variables.
See docs/CONFIGURATION.md for the full list.
`)
}

func newLogger(cfg config.Config) *slog.Logger {
	if cfg.IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// loadAndMigrate loads the configuration and opens a migrated database.
func loadAndMigrate() (config.Config, *sql.DB, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, nil, err
	}
	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return config.Config{}, nil, err
	}
	if err := db.Migrate(conn); err != nil {
		_ = conn.Close()
		return config.Config{}, nil, err
	}
	return cfg, conn, nil
}

// newServices builds the service container (including the week rules).
func newServices(cfg config.Config, conn *sql.DB) (*service.Services, error) {
	loc, err := cfg.Location()
	if err != nil {
		return nil, err
	}
	wk, err := week.New(loc, cfg.WeekStart, cfg.WorkDays)
	if err != nil {
		return nil, err
	}
	return service.New(cfg, conn, wk), nil
}

func serveCommand(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	pprofAddr := fs.String("pprof", "", "serve Go pprof on this address, e.g. 127.0.0.1:6060 (development only)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, conn, err := loadAndMigrate()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	logger := newLogger(cfg)
	svc, err := newServices(cfg, conn)
	if err != nil {
		return err
	}

	// Demo accounts are for local development only; a production database that
	// still carries them is a security problem worth a loud warning.
	if cfg.IsProduction() {
		if demoAccounts, demoErr := svc.DemoAccountsPresent(context.Background()); demoErr == nil && len(demoAccounts) > 0 {
			logger.Warn("demo accounts exist in a production database; disable or remove them",
				"users", strings.Join(demoAccounts, ","))
		}
	}

	if *pprofAddr != "" {
		if cfg.IsProduction() {
			return errors.New("--pprof is disabled when TEAMBOARD_ENV=production")
		}
		if err := startPprof(*pprofAddr, logger); err != nil {
			return err
		}
	}

	webFS, err := web.Dist()
	if err != nil {
		return fmt.Errorf("embedded frontend: %w", err)
	}

	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           httpapi.New(cfg, svc, webFS, logger),
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("teamboard listening", "addr", cfg.Addr(), "env", cfg.Env, "db", cfg.DBPath)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownPeriod)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

func migrateCommand(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := db.Migrate(conn); err != nil {
		return err
	}
	fmt.Println("migrations applied:", cfg.DBPath)
	return nil
}

func createAdminCommand(args []string) error {
	fs := flag.NewFlagSet("create-admin", flag.ContinueOnError)
	username := fs.String("username", os.Getenv("TEAMBOARD_ADMIN_USERNAME"), "admin username")
	displayName := fs.String("display-name", os.Getenv("TEAMBOARD_ADMIN_DISPLAY_NAME"), "admin display name")
	password := fs.String("password", os.Getenv("TEAMBOARD_ADMIN_PASSWORD"), "admin password (prefer the interactive prompt)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, conn, err := loadAndMigrate()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	_ = cfg

	interactive := term.IsTerminal(int(os.Stdin.Fd()))
	reader := bufio.NewReader(os.Stdin)

	if *username == "" {
		if !interactive {
			return errors.New("--username (or TEAMBOARD_ADMIN_USERNAME) is required when not running in a terminal")
		}
		*username = prompt(reader, "Username [admin]: ", "admin")
	}
	if *displayName == "" {
		if !interactive {
			return errors.New("--display-name (or TEAMBOARD_ADMIN_DISPLAY_NAME) is required when not running in a terminal")
		}
		*displayName = prompt(reader, "Display name [Administrator]: ", "Administrator")
	}
	if *password == "" {
		if !interactive {
			return errors.New("--password (or TEAMBOARD_ADMIN_PASSWORD) is required when not running in a terminal")
		}
		first, err := readPassword("Password: ")
		if err != nil {
			return err
		}
		second, err := readPassword("Repeat password: ")
		if err != nil {
			return err
		}
		if first != second {
			return errors.New("passwords do not match")
		}
		*password = first
	}

	svc, err := newServices(cfg, conn)
	if err != nil {
		return err
	}
	admin, err := svc.EnsureFirstAdmin(context.Background(), *username, *displayName, *password)
	if err != nil {
		return err
	}
	fmt.Printf("created admin %q (id %d)\n", admin.Username, admin.ID)
	return nil
}

func seedCommand(args []string) error {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, conn, err := loadAndMigrate()
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	if cfg.IsProduction() {
		return errors.New("refusing to seed demo accounts: TEAMBOARD_ENV=production")
	}

	svc, err := newServices(cfg, conn)
	if err != nil {
		return err
	}
	result, err := svc.SeedDemo(context.Background())
	if err != nil {
		return err
	}
	printSeedResult(result)
	return nil
}

// printSeedResult prints the demo accounts. Passwords are random per run and
// shown exactly once; they exist nowhere in the source or the docs.
func printSeedResult(result service.SeedResult) {
	fmt.Println("demo teams:", strings.Join(result.Teams, ", "))
	fmt.Println("demo tasks created:", result.Tasks, "(existing tasks are kept)")
	fmt.Println("demo accounts:")
	for _, u := range result.Users {
		team := u.Team
		if team == "" {
			team = "-"
		}
		if u.Created {
			fmt.Printf("  %-8s %-14s role=%-7s team=%-12s password: %s\n", u.Username, u.DisplayName, u.Role, team, u.Password)
			continue
		}
		fmt.Printf("  %-8s %-14s role=%-7s team=%-12s already exists (password unchanged)\n", u.Username, u.DisplayName, u.Role, team)
	}
	fmt.Println("These passwords are shown once. Use `teamboard dev-reset` to start over in development.")
}

func prompt(reader *bufio.Reader, label, fallback string) string {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return fallback
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return fallback
	}
	return line
}

func readPassword(label string) (string, error) {
	fmt.Print(label)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

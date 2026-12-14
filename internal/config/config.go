// Package config loads Teamboard's configuration from environment variables
// (and, in development, an optional .env file).
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// EnvDevelopment and EnvProduction are the two supported runtime modes.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config is the fully resolved application configuration.
type Config struct {
	Env            string
	AppName        string
	Host           string
	Port           int
	DBPath         string
	UploadDir      string
	Timezone       string
	WeekStart      string
	WorkDays       []string
	MaxUploadMB    int64
	SessionTTL     time.Duration
	SecureCookies  bool
	LoginAttempts  int
	LoginWindow    time.Duration
	ShutdownPeriod time.Duration
}

// Default returns the configuration used when no environment variable is set.
func Default() Config {
	return Config{
		Env:            EnvDevelopment,
		AppName:        "Teamboard",
		Host:           "127.0.0.1",
		Port:           8080,
		DBPath:         "./data/teamboard.db",
		UploadDir:      "./data/uploads",
		Timezone:       "UTC",
		WeekStart:      "sunday",
		WorkDays:       []string{"sunday", "monday", "tuesday", "wednesday", "thursday"},
		MaxUploadMB:    10,
		SessionTTL:     7 * 24 * time.Hour,
		SecureCookies:  false,
		LoginAttempts:  10,
		LoginWindow:    15 * time.Minute,
		ShutdownPeriod: 10 * time.Second,
	}
}

// Load reads .env (development only, if present) and then the environment.
// Real environment variables always win over .env values.
func Load() (Config, error) {
	cfg := Default()

	// Best effort: we do not know the environment yet, so inspect it first.
	env := strings.ToLower(strings.TrimSpace(os.Getenv("TEAMBOARD_ENV")))
	if env == "" || env == EnvDevelopment {
		loadDotEnv(".env")
	}

	cfg.Env = getString("TEAMBOARD_ENV", cfg.Env)
	cfg.AppName = getString("TEAMBOARD_APP_NAME", cfg.AppName)
	cfg.Host = getString("TEAMBOARD_HOST", cfg.Host)
	cfg.DBPath = getString("TEAMBOARD_DB_PATH", cfg.DBPath)
	cfg.UploadDir = getString("TEAMBOARD_UPLOAD_DIR", cfg.UploadDir)
	cfg.Timezone = getString("TEAMBOARD_TIMEZONE", cfg.Timezone)
	cfg.WeekStart = strings.ToLower(getString("TEAMBOARD_WEEK_START", cfg.WeekStart))
	cfg.WorkDays = splitDays(getString("TEAMBOARD_WORK_DAYS", strings.Join(cfg.WorkDays, ",")))

	var err error
	if cfg.Port, err = getInt("TEAMBOARD_PORT", cfg.Port); err != nil {
		return Config{}, err
	}
	if v, err := getInt64("TEAMBOARD_MAX_UPLOAD_MB", cfg.MaxUploadMB); err != nil {
		return Config{}, err
	} else {
		cfg.MaxUploadMB = v
	}
	if v, err := getInt("TEAMBOARD_SESSION_TTL_HOURS", int(cfg.SessionTTL/time.Hour)); err != nil {
		return Config{}, err
	} else {
		cfg.SessionTTL = time.Duration(v) * time.Hour
	}
	if v, err := getInt("TEAMBOARD_LOGIN_ATTEMPTS", cfg.LoginAttempts); err != nil {
		return Config{}, err
	} else {
		cfg.LoginAttempts = v
	}
	if v, err := getInt("TEAMBOARD_LOGIN_WINDOW_MINUTES", int(cfg.LoginWindow/time.Minute)); err != nil {
		return Config{}, err
	} else {
		cfg.LoginWindow = time.Duration(v) * time.Minute
	}

	// Secure cookies default to on in production and off in development.
	defaultSecure := cfg.Env == EnvProduction
	cfg.SecureCookies = getBool("TEAMBOARD_SECURE_COOKIES", defaultSecure)

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// IsProduction reports whether the app runs in production mode.
func (c Config) IsProduction() bool { return c.Env == EnvProduction }

// Addr returns the listen address in host:port form.
func (c Config) Addr() string { return fmt.Sprintf("%s:%d", c.Host, c.Port) }

// Location returns the configured time zone.
func (c Config) Location() (*time.Location, error) { return time.LoadLocation(c.Timezone) }

// Validate checks the configuration for obvious mistakes.
func (c Config) Validate() error {
	if c.Env != EnvDevelopment && c.Env != EnvProduction {
		return fmt.Errorf("TEAMBOARD_ENV must be %q or %q, got %q", EnvDevelopment, EnvProduction, c.Env)
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("TEAMBOARD_PORT must be between 1 and 65535, got %d", c.Port)
	}
	if strings.TrimSpace(c.DBPath) == "" {
		return fmt.Errorf("TEAMBOARD_DB_PATH must not be empty")
	}
	if c.AppName == "" {
		return fmt.Errorf("TEAMBOARD_APP_NAME must not be empty")
	}
	if _, err := c.Location(); err != nil {
		return fmt.Errorf("TEAMBOARD_TIMEZONE: unknown time zone %q", c.Timezone)
	}
	if !IsWeekday(c.WeekStart) {
		return fmt.Errorf("TEAMBOARD_WEEK_START: unknown day %q", c.WeekStart)
	}
	if len(c.WorkDays) == 0 {
		return fmt.Errorf("TEAMBOARD_WORK_DAYS must list at least one day")
	}
	for _, d := range c.WorkDays {
		if !IsWeekday(d) {
			return fmt.Errorf("TEAMBOARD_WORK_DAYS: unknown day %q", d)
		}
	}
	if c.MaxUploadMB <= 0 {
		return fmt.Errorf("TEAMBOARD_MAX_UPLOAD_MB must be positive")
	}
	if c.SessionTTL <= 0 {
		return fmt.Errorf("TEAMBOARD_SESSION_TTL_HOURS must be positive")
	}
	if c.LoginAttempts <= 0 || c.LoginWindow <= 0 {
		return fmt.Errorf("login rate limit settings must be positive")
	}
	return nil
}

var weekdays = map[string]bool{
	"sunday": true, "monday": true, "tuesday": true, "wednesday": true,
	"thursday": true, "friday": true, "saturday": true,
}

// IsWeekday reports whether d is a full English weekday name in lower case.
func IsWeekday(d string) bool { return weekdays[d] }

func splitDays(raw string) []string {
	parts := strings.Split(raw, ",")
	days := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			days = append(days, p)
		}
	}
	return days
}

// loadDotEnv sets variables from a KEY=VALUE file without overwriting
// variables that already exist in the process environment.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func getString(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func getInt(key string, fallback int) (int, error) {
	raw := getString(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", key, raw)
	}
	return v, nil
}

func getInt64(key string, fallback int64) (int64, error) {
	raw := getString(key, "")
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", key, raw)
	}
	return v, nil
}

func getBool(key string, fallback bool) bool {
	raw := getString(key, "")
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return v
}

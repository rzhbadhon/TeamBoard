package config

import (
	"os"
	"testing"
	"time"
)

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
	if got := cfg.Addr(); got != "127.0.0.1:8080" {
		t.Fatalf("Addr() = %q", got)
	}
	if cfg.Host != "127.0.0.1" {
		t.Fatalf("default host = %q, want 127.0.0.1", cfg.Host)
	}
	if cfg.Port != 8080 {
		t.Fatalf("default port = %d, want 8080", cfg.Port)
	}
	if cfg.IsProduction() {
		t.Fatal("default env should be development")
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("TEAMBOARD_ENV", "production")
	t.Setenv("TEAMBOARD_APP_NAME", "Acme Board")
	t.Setenv("TEAMBOARD_PORT", "9090")
	t.Setenv("TEAMBOARD_TIMEZONE", "Asia/Dhaka")
	t.Setenv("TEAMBOARD_WEEK_START", "monday")
	t.Setenv("TEAMBOARD_WORK_DAYS", "sunday, monday, tuesday")
	t.Setenv("TEAMBOARD_SESSION_TTL_HOURS", "24")
	t.Setenv("TEAMBOARD_LOGIN_ATTEMPTS", "3")
	t.Setenv("TEAMBOARD_LOGIN_WINDOW_MINUTES", "1")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected production")
	}
	if cfg.AppName != "Acme Board" || cfg.Port != 9090 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Timezone != "Asia/Dhaka" || cfg.WeekStart != "monday" {
		t.Fatalf("unexpected time settings: %+v", cfg)
	}
	if len(cfg.WorkDays) != 3 || cfg.WorkDays[1] != "monday" {
		t.Fatalf("unexpected work days: %v", cfg.WorkDays)
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Fatalf("session ttl = %v", cfg.SessionTTL)
	}
	if !cfg.SecureCookies {
		t.Fatal("secure cookies should default to true in production")
	}
	if cfg.LoginAttempts != 3 || cfg.LoginWindow != time.Minute {
		t.Fatalf("unexpected rate limit: %d/%v", cfg.LoginAttempts, cfg.LoginWindow)
	}
	loc, err := cfg.Location()
	if err != nil || loc.String() != "Asia/Dhaka" {
		t.Fatalf("Location() = %v, %v", loc, err)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	cases := map[string]string{
		"TEAMBOARD_ENV":        "staging",
		"TEAMBOARD_PORT":       "not-a-port",
		"TEAMBOARD_TIMEZONE":   "Mars/Olympus",
		"TEAMBOARD_WEEK_START": "funday",
		"TEAMBOARD_WORK_DAYS":  "sunday,funday",
	}
	for key, val := range cases {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, val)
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s=%s", key, val)
			}
		})
	}
}

func TestValidateRejectsEmptyWorkDays(t *testing.T) {
	cfg := Default()
	cfg.WorkDays = nil
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestDotEnvDoesNotOverrideEnvironment(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.env"
	content := "TEAMBOARD_APP_NAME=FromFile\nTEAMBOARD_DB_PATH=./file.db\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEAMBOARD_APP_NAME", "FromEnv")
	t.Chdir(dir)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppName != "FromEnv" {
		t.Fatalf("environment should win, got %q", cfg.AppName)
	}
	if cfg.DBPath != "./file.db" {
		t.Fatalf(".env value should be used for unset keys, got %q", cfg.DBPath)
	}
}

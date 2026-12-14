package db

import (
	"path/filepath"
	"testing"
)

func TestOpenAndMigrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "test.db")
	conn, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer conn.Close()

	if err := Migrate(conn); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Running migrations again must be a no-op.
	if err := Migrate(conn); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	var mode string
	if err := conn.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", mode)
	}
	var fk int
	if err := conn.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys = %d, want 1", fk)
	}

	for _, table := range []string{"users", "teams", "sessions", "settings"} {
		var name string
		err := conn.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Fatalf("table %s missing: %v", table, err)
		}
	}
}

func TestForeignKeysEnforced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fk.db")
	conn, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := Migrate(conn); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`INSERT INTO users (username, display_name, password_hash, role) VALUES ('x','X','h','admin')`)
	if err != nil {
		t.Fatalf("insert user without team should work: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO users (username, display_name, password_hash, role, team_id) VALUES ('y','Y','h','lead', 999)`); err == nil {
		t.Fatal("expected foreign key violation for unknown team")
	}
}

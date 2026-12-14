package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/db"
)

// backupManifest travels with a backup so a restore can check what it holds.
type backupManifest struct {
	CreatedAt string `json:"created_at"`
	AppName   string `json:"app_name"`
	Database  string `json:"database"`
	Uploads   string `json:"uploads"`
	Note      string `json:"note"`
}

// backupCommand writes a consistent database snapshot with VACUUM INTO (safe
// on a live WAL database) and copies the uploads directory next to it.
func backupCommand(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	out := "./data/backup"
	if fs.NArg() > 0 {
		out = fs.Arg(0)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	dbFile := filepath.Join(out, "teamboard.db")
	// VACUUM INTO needs a SQL string literal; double single quotes in the path.
	escaped := strings.ReplaceAll(filepath.ToSlash(dbFile), "'", "''")
	if _, err := conn.Exec("VACUUM INTO '" + escaped + "'"); err != nil {
		_ = conn.Close()
		return fmt.Errorf("backup database: %w", err)
	}
	if err := conn.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}

	if err := copyDirectory(cfg.UploadDir, filepath.Join(out, "uploads")); err != nil {
		return err
	}
	manifest := backupManifest{
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		AppName:   cfg.AppName,
		Database:  "teamboard.db",
		Uploads:   "uploads",
		Note:      "Stop Teamboard before restoring this snapshot.",
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "manifest.json"), append(data, '\n'), 0o600); err != nil {
		return err
	}
	fmt.Println("backup written to", out)
	return nil
}

// healthcheckCommand is used as the container HEALTHCHECK: no shell needed.
func healthcheckCommand(args []string) error {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(cfg.Port) + "/healthz")
	if err != nil {
		return fmt.Errorf("healthz: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256))
	if err != nil {
		return err
	}
	if !strings.Contains(string(body), `"ok"`) {
		return fmt.Errorf("unexpected healthz body: %s", body)
	}
	return nil
}

// copyDirectory copies src into dst when src exists; a missing src is fine.
func copyDirectory(src, dst string) error {
	info, err := os.Stat(src)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", src)
	}
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		from := filepath.Join(src, entry.Name())
		to := filepath.Join(dst, entry.Name())
		if entry.IsDir() {
			if err := copyDirectory(from, to); err != nil {
				return err
			}
			continue
		}
		in, err := os.Open(from)
		if err != nil {
			return err
		}
		out, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			_ = in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		_ = in.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rzhbadhon/Teamboard/internal/config"
	"github.com/rzhbadhon/Teamboard/internal/db"
)

// devResetCommand wipes the local database (and optionally the uploads
// folder), re-runs the migrations and seeds fresh demo data with new random
// passwords. It refuses to touch a production configuration.
func devResetCommand(args []string) error {
	fs := flag.NewFlagSet("dev-reset", flag.ContinueOnError)
	keepUploads := fs.Bool("keep-uploads", false, "keep the files in the upload directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.IsProduction() {
		return errors.New("dev-reset is disabled when TEAMBOARD_ENV=production")
	}

	removed, err := removeDatabaseFiles(cfg.DBPath)
	if err != nil {
		return err
	}
	if !*keepUploads && cfg.UploadDir != "" {
		if err := os.RemoveAll(cfg.UploadDir); err != nil {
			return fmt.Errorf("remove uploads: %w", err)
		}
	}

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := db.Migrate(conn); err != nil {
		return err
	}

	svc, err := newServices(cfg, conn)
	if err != nil {
		return err
	}
	result, err := svc.SeedDemo(context.Background())
	if err != nil {
		return err
	}

	fmt.Printf("dev reset: removed %d file(s) at %s\n", removed, cfg.DBPath)
	if !*keepUploads {
		fmt.Printf("dev reset: cleared uploads at %s\n", cfg.UploadDir)
	}
	printSeedResult(result)
	return nil
}

// removeDatabaseFiles deletes the SQLite database and its WAL sidecars.
func removeDatabaseFiles(path string) (int, error) {
	removed := 0
	for _, name := range []string{path, path + "-wal", path + "-shm"} {
		err := os.Remove(name)
		switch {
		case err == nil:
			removed++
		case errors.Is(err, os.ErrNotExist):
		default:
			return removed, fmt.Errorf("remove %s: %w", filepath.Base(name), err)
		}
	}
	return removed, nil
}

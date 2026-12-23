// Command backup copies whatsup.db into a dated file and deletes old copies. It runs daily from a systemd timer, and before every deploy.
package main

import (
	"context"
	"log/slog"
	"time"
	"whatsupbot/internal/config"
	"whatsupbot/internal/infra/storage/sqlite"
	"whatsupbot/internal/util"
)

const backupTimeout = 5 * time.Minute

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), backupTimeout)
	defer cancel()

	// setup logger
	util.SetupLogger()

	// load config
	cfg, err := config.LoadBackup()
	if err != nil {
		util.Fatal("load config failed", err)
	}

	// backup
	now := time.Now()
	path, err := sqlite.Backup(ctx, cfg.AppDBPath, cfg.Dir, now)
	if err != nil {
		util.Fatal("backup failed", err)
	}

	// prune only after a good backup, so a broken one never costs the old copies
	deleted, err := sqlite.PruneBackups(cfg.Dir, now.AddDate(0, 0, -cfg.KeepDays))
	if err != nil {
		util.Fatal("prune backups failed", err)
	}

	slog.Info("backup created", "path", path, "deleted_old", deleted)
}

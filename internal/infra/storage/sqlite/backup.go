package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"whatsupbot/internal/util"
)

const (
	// mode=rw: a wrong path must fail, not create an empty database and "back it up"
	backupSourceTemplate = "file:%s?mode=rw&_busy_timeout=%d"
	backupCheckTemplate  = "file:%s?mode=ro"

	backupPrefix     = "whatsup-"
	backupSuffix     = ".db"
	backupTimeLayout = "20060102-150405"
)

// Backup writes a consistent copy of the database at dbPath into dir and returns its path. It is safe while the bot and the mcp server are running, and does not touch the schema. The copy only gets its final name after it passes an integrity check.
func Backup(ctx context.Context, dbPath, dir string, now time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", util.Wrap(err, "create backup directory failed")
	}

	target := filepath.Join(dir, backupPrefix+now.UTC().Format(backupTimeLayout)+backupSuffix)
	temporary := target + ".tmp"

	// created up front, because sqlite would make it readable by everyone
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return "", util.Wrap(err, "create backup file failed")
	}
	file.Close()
	defer os.Remove(temporary) // already renamed on success

	// copy
	source, err := sql.Open(driverName, fmt.Sprintf(backupSourceTemplate, dbPath, busyTimeout))
	if err != nil {
		return "", util.Wrap(err, "open database failed")
	}
	defer source.Close()

	if _, err := source.ExecContext(ctx, "VACUUM INTO ?", temporary); err != nil {
		return "", util.Wrap(err, "copy database failed")
	}

	// check
	if err := checkIntegrity(ctx, temporary); err != nil {
		return "", err
	}

	if err := os.Rename(temporary, target); err != nil {
		return "", util.Wrap(err, "rename backup failed")
	}

	return target, nil
}

func checkIntegrity(ctx context.Context, path string) error {
	db, err := sql.Open(driverName, fmt.Sprintf(backupCheckTemplate, path))
	if err != nil {
		return util.Wrap(err, "open backup failed")
	}
	defer db.Close()

	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return util.Wrap(err, "check backup failed")
	}
	if result != "ok" {
		return util.Wrap(errors.New(result), "backup is corrupt")
	}

	return nil
}

// PruneBackups deletes the backups in dir taken before the given time and returns how many. The age comes from the file name; any other file is left alone.
func PruneBackups(dir string, before time.Time) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, util.Wrap(err, "read backup directory failed")
	}

	deleted := 0
	for _, entry := range entries {
		takenAt, err := time.Parse(backupPrefix+backupTimeLayout+backupSuffix, entry.Name())
		if err != nil || !takenAt.Before(before) {
			continue
		}

		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
			return deleted, util.Wrap(err, "delete old backup failed")
		}
		deleted++
	}

	return deleted, nil
}

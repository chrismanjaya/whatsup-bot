package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// oldSchemaQuery is the schema as of December 2026, before settle up, plus the first web_sessions.
const oldSchemaQuery = `
	CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, jid TEXT NOT NULL UNIQUE, name TEXT NOT NULL, email TEXT, register_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, persona TEXT NOT NULL DEFAULT 'frankie');
	CREATE TABLE groups (id INTEGER PRIMARY KEY AUTOINCREMENT, jid TEXT NOT NULL UNIQUE, name TEXT NOT NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP);
	CREATE TABLE web_sessions (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL, token_hash TEXT NOT NULL UNIQUE, expires_at DATETIME NOT NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (user_id) REFERENCES users(id));
	CREATE TABLE group_members (group_id INTEGER NOT NULL, user_id INTEGER NOT NULL, PRIMARY KEY (group_id, user_id), FOREIGN KEY (group_id) REFERENCES groups(id), FOREIGN KEY (user_id) REFERENCES users(id));
	INSERT INTO users (id, jid, name) VALUES (1, 'alice@lid', 'alice');
	INSERT INTO web_sessions (user_id, token_hash, expires_at) VALUES (1, 'old', '2099-01-01 00:00:00+00:00');
	INSERT INTO groups (id, jid, name) VALUES (10, 'g1@g.us', 'g1@g.us');
	INSERT INTO group_members (group_id, user_id) VALUES (10, 1);
`

func countRows(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var count int
	if err := db.QueryRow(query).Scan(&count); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return count
}

func TestUpgradeOldDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open(driverName, dbPath)
	if err != nil {
		t.Fatalf("open old db: %v", err)
	}
	if _, err := old.Exec(oldSchemaQuery); err != nil {
		t.Fatalf("seed old db: %v", err)
	}
	old.Close()

	// running twice proves it is idempotent
	for range 2 {
		client, err := NewClient(context.Background(), Config{DBPath: dbPath})
		if err != nil {
			t.Fatalf("new client: %v", err)
		}
		db := client.Client()

		if got := countRows(t, db, `SELECT COUNT(*) FROM group_members WHERE split_from IS NULL`); got != 1 {
			t.Fatalf("kept %d old members, want 1", got)
		}
		if got := countRows(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('settlements', 'events', 'login_tokens', 'web_sessions', 'login_notices')`); got != 5 {
			t.Fatalf("created %d new tables, want 5", got)
		}

		if got := countRows(t, db, `SELECT COUNT(*) FROM web_sessions WHERE device = 'Unknown device' AND last_used_at IS NULL`); got != 1 {
			t.Fatalf("kept %d old sessions, want 1", got)
		}

		// the previous version can still write after a rollback
		if _, err := db.Exec(`INSERT OR IGNORE INTO group_members (group_id, user_id) VALUES (10, 1)`); err != nil {
			t.Fatalf("old insert: %v", err)
		}
		db.Close()
	}
}

// Groups that exist when settle up arrives start at the current month, once.
func TestStartBalancesRunsOnce(t *testing.T) {
	ctx := context.Background()
	client, err := NewClient(ctx, Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	defer db.Close()
	if _, err := db.Exec(`PRAGMA user_version = 0; INSERT INTO groups (jid, name) VALUES ('old@g.us', 'old')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// 31 Dec 18:00 UTC is already January in Jakarta
	if err := startBalances(ctx, db, time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("start balances: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO groups (jid, name) VALUES ('new@g.us', 'new')`); err != nil {
		t.Fatalf("add group: %v", err)
	}
	if err := startBalances(ctx, db, time.Date(2027, 3, 5, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("start balances again: %v", err)
	}

	if got := countRows(t, db, `SELECT COUNT(*) FROM groups WHERE (name = 'old' AND balance_since = '2027-01-01') OR (name = 'new' AND balance_since IS NULL)`); got != 2 {
		t.Fatalf("%d groups have the right start, want 2", got)
	}
}

func TestBackupAndRestore(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath, backupDir := filepath.Join(dir, "whatsup.db"), filepath.Join(dir, "backups")

	client, err := NewClient(ctx, Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO users (jid, name) VALUES ('alice@lid', 'alice')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	// taken while the database is open, so the row may still be only in the WAL file
	path, err := Backup(ctx, dbPath, backupDir, time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if filepath.Base(path) != "whatsup-20261223-030000.db" {
		t.Fatalf("path = %s", path)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("backup file = %v, %v; want mode 0600", info, err)
	}
	if entries, _ := os.ReadDir(backupDir); len(entries) != 1 {
		t.Fatalf("got %d files, want only the backup", len(entries))
	}

	if _, err := db.Exec(`DELETE FROM users`); err != nil {
		t.Fatalf("delete: %v", err)
	}

	// opening the copy as the app does is what a restore comes down to
	restored, err := NewClient(ctx, Config{DBPath: path})
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer restored.Client().Close()
	if got := countRows(t, restored.Client(), `SELECT COUNT(*) FROM users WHERE name = 'alice'`); got != 1 {
		t.Fatalf("restored %d users, want 1", got)
	}
}

func TestBackupMissingDatabase(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "missing.db")

	if _, err := Backup(context.Background(), dbPath, filepath.Join(dir, "backups"), time.Now()); err == nil {
		t.Fatal("backup of a missing database succeeded")
	}
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("missing database was created: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(dir, "backups")); len(entries) != 0 {
		t.Fatalf("left %d files behind", len(entries))
	}
}

func TestPruneBackups(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"whatsup-20261201-030000.db", "whatsup-20261222-030000.db", "whatsup-before-trip.db", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	deleted, err := PruneBackups(dir, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if err != nil || deleted != 1 {
		t.Fatalf("deleted %d, %v; want 1", deleted, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "whatsup-20261201-030000.db")); !os.IsNotExist(err) {
		t.Fatalf("old backup still there: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 3 {
		t.Fatalf("%d files left, want 3", len(entries))
	}
}

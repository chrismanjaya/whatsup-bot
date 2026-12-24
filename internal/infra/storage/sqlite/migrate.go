package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"whatsupbot/internal/util"
)

// columnMigration adds a column that initSchemaQuery already declares to a table created by an older version.
type columnMigration struct {
	table      string
	column     string
	definition string
}

var columnMigrations = []columnMigration{
	{table: "users", column: "persona", definition: "TEXT NOT NULL DEFAULT 'frankie'"},
	{table: "groups", column: "balance_since", definition: "TEXT"},
	{table: "group_members", column: "split_from", definition: "TEXT"},
	{table: "web_sessions", column: "device", definition: "TEXT NOT NULL DEFAULT 'Unknown device'"},
	{table: "web_sessions", column: "last_used_at", definition: "DATETIME"},
}

// migrate adds every missing column in columnMigrations. It is safe to run on every start, and by both the bot and the mcp server.
func migrate(ctx context.Context, db *sql.DB) error {
	for _, m := range columnMigrations {
		exists, err := hasColumn(ctx, db, m.table, m.column)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		query := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", m.table, m.column, m.definition)
		if _, err := db.ExecContext(ctx, query); err != nil {
			// another process may have added it between the check and the alter
			if strings.Contains(err.Error(), "duplicate column name") {
				continue
			}
			return util.Wrap(err, "add column "+m.table+"."+m.column+" failed")
		}
	}

	return nil
}

// balanceStartVersion is the PRAGMA user_version once startBalances has run.
const balanceStartVersion = 1

// startBalances makes every group that existed before settle up count its running balance from the first of the current month: older debts were settled outside the app. It runs once per database, so a group created later counts everything, and a restart next month changes nothing.
func startBalances(ctx context.Context, db *sql.DB, now time.Time) error {
	version, err := userVersion(ctx, db)
	if err != nil || version >= balanceStartVersion {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return util.Wrap(err, "begin balance start failed")
	}
	defer tx.Rollback() // no effect after commit

	// another process may have done it between the check and the lock
	if version, err = userVersion(ctx, tx); err != nil || version >= balanceStartVersion {
		return err
	}

	startOfMonth := now.In(util.Jakarta).Format("2006-01") + "-01"
	if _, err := tx.ExecContext(ctx, "UPDATE groups SET balance_since = ? WHERE balance_since IS NULL", startOfMonth); err != nil {
		return util.Wrap(err, "set balance start failed")
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", balanceStartVersion)); err != nil {
		return util.Wrap(err, "set user version failed")
	}

	if err := tx.Commit(); err != nil {
		return util.Wrap(err, "commit balance start failed")
	}
	return nil
}

func userVersion(ctx context.Context, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}) (int, error) {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, util.Wrap(err, "read user version failed")
	}
	return version, nil
}

func hasColumn(ctx context.Context, db *sql.DB, table, column string) (bool, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, util.Wrap(err, "read table info of "+table+" failed")
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			columnType string
			notNull    int
			defaultVal sql.NullString
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &columnType, &notNull, &defaultVal, &primaryKey); err != nil {
			return false, util.Wrap(err, "scan table info of "+table+" failed")
		}
		if name == column {
			return true, nil
		}
	}

	return false, rows.Err()
}

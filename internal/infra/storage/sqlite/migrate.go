package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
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

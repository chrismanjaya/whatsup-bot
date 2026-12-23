package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"whatsupbot/internal/util"

	_ "github.com/mattn/go-sqlite3"
)

type (
	Client struct {
		sqliteClient *sql.DB
		config       Config
	}
	Config struct {
		DBPath string
	}
)

const (
	driverName  = "sqlite3"
	busyTimeout = 5000

	// WAL lets the mcp server read while the bot writes to the same file.
	// Immediate transactions take the write lock up front, so one that reads before it writes waits for another process instead of failing with "database is locked".
	dataSourceNameTemplate = "file:%s?_foreign_keys=on&_busy_timeout=%d&_journal_mode=WAL&_txlock=immediate"
)

func NewClient(ctx context.Context, cfg Config) (*Client, error) {
	dataSourceName := fmt.Sprintf(dataSourceNameTemplate, cfg.DBPath, busyTimeout)

	// open connection
	sqliteClient, err := sql.Open(driverName, dataSourceName)
	if err != nil {
		return nil, util.Wrap(err, "open sqlite failed")
	}

	// init schema
	if _, err := sqliteClient.Exec(initSchemaQuery); err != nil {
		sqliteClient.Close()
		return nil, util.Wrap(err, "init schema failed")
	}

	// migrate databases created before a column was added
	if err := migrate(ctx, sqliteClient); err != nil {
		sqliteClient.Close()
		return nil, util.Wrap(err, "migrate schema failed")
	}

	if err := startBalances(ctx, sqliteClient, time.Now()); err != nil {
		sqliteClient.Close()
		return nil, util.Wrap(err, "start balances failed")
	}

	return &Client{
		sqliteClient: sqliteClient,
		config:       cfg,
	}, nil
}

func (s *Client) Client() *sql.DB {
	return s.sqliteClient
}

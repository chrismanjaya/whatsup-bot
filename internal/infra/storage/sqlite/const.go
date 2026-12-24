package sqlite

const (
	initSchemaQuery = `
		CREATE TABLE IF NOT EXISTS users (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			jid         TEXT NOT NULL UNIQUE,
			name        TEXT NOT NULL,
			email           TEXT,
			register_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			persona         TEXT NOT NULL DEFAULT 'frankie'
		);

		CREATE TABLE IF NOT EXISTS groups (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			jid        TEXT NOT NULL UNIQUE,
			name       TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			-- YYYY-MM-DD: the running balance ignores anything before this day; NULL counts everything
			balance_since TEXT
		);

		CREATE TABLE IF NOT EXISTS group_members (
			group_id INTEGER NOT NULL,
			user_id  INTEGER NOT NULL,
			-- YYYY-MM-DD: the member shares expenses from this day on; NULL shares everything
			split_from TEXT,
			PRIMARY KEY (group_id, user_id),
			FOREIGN KEY (group_id) REFERENCES groups(id),
			FOREIGN KEY (user_id)  REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS transactions (
			id               INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id          INTEGER NOT NULL,
			description      TEXT NOT NULL,
			type             TEXT NOT NULL CHECK (type IN ('CR', 'DB')),
			amount           INTEGER NOT NULL,
			category         TEXT,
			is_shared        INTEGER NOT NULL DEFAULT 0,
			group_id         INTEGER,
			message_id       TEXT,
			transaction_date DATETIME NOT NULL,
			created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id)  REFERENCES users(id),
			FOREIGN KEY (group_id) REFERENCES groups(id)
		);

		CREATE TABLE IF NOT EXISTS mcp_tokens (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL UNIQUE,
			token_hash TEXT NOT NULL UNIQUE,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		-- a payment from one member to another; never counted as an expense
		CREATE TABLE IF NOT EXISTS settlements (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			group_id        INTEGER NOT NULL,
			from_user_id    INTEGER NOT NULL,
			to_user_id      INTEGER NOT NULL,
			amount          INTEGER NOT NULL CHECK (amount > 0),
			settlement_date DATETIME NOT NULL,
			recorded_by     INTEGER NOT NULL,
			message_id      TEXT UNIQUE,
			created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CHECK (from_user_id <> to_user_id),
			FOREIGN KEY (group_id)     REFERENCES groups(id),
			FOREIGN KEY (from_user_id) REFERENCES users(id),
			FOREIGN KEY (to_user_id)   REFERENCES users(id),
			FOREIGN KEY (recorded_by)  REFERENCES users(id)
		);

		-- history of changes. entity_id has no foreign key: the event outlives the row it describes
		CREATE TABLE IF NOT EXISTS events (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			group_id    INTEGER,
			entity_type TEXT NOT NULL CHECK (entity_type IN ('transaction', 'settlement')),
			entity_id   INTEGER NOT NULL,
			actor_id    INTEGER NOT NULL,
			source      TEXT NOT NULL CHECK (source IN ('whatsapp', 'web')),
			action      TEXT NOT NULL CHECK (action IN ('add', 'update', 'delete', 'restore')),
			before      TEXT,
			after       TEXT,
			created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (group_id) REFERENCES groups(id),
			FOREIGN KEY (actor_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS login_tokens (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id    INTEGER NOT NULL,
			token_hash TEXT NOT NULL UNIQUE,
			expires_at DATETIME NOT NULL,
			used_at    DATETIME,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS web_sessions (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id      INTEGER NOT NULL,
			token_hash   TEXT NOT NULL UNIQUE,
			expires_at   DATETIME NOT NULL,
			created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			device       TEXT NOT NULL DEFAULT 'Unknown device',
			last_used_at DATETIME,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		-- sign-ins the website wants the bot to tell the user about; the bot deletes a row once it is sent
		CREATE TABLE IF NOT EXISTS login_notices (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id       INTEGER NOT NULL,
			device        TEXT NOT NULL,
			-- the devices signed out to make room; empty when none
			ended_devices TEXT NOT NULL DEFAULT '',
			signed_in_at  DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE INDEX IF NOT EXISTS idx_settlements_group_date ON settlements(group_id, settlement_date);
		CREATE INDEX IF NOT EXISTS idx_events_group           ON events(group_id, id);
		CREATE INDEX IF NOT EXISTS idx_transactions_user_date  ON transactions(user_id, transaction_date);
		CREATE INDEX IF NOT EXISTS idx_transactions_group_date ON transactions(group_id, transaction_date);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_message_id ON transactions(message_id);
	`
)

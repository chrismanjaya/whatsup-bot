package user_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite"
	"whatsupbot/internal/infra/storage/sqlite/user"
	"whatsupbot/internal/usecase/persona"

	_ "github.com/mattn/go-sqlite3"
)

// A database created before the persona column existed gets it on start, with the default persona for existing users.
func TestMigrateAddsPersonaColumn(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "old.db")

	old, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open old db: %v", err)
	}
	if _, err := old.Exec(`
		CREATE TABLE users (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			jid         TEXT NOT NULL UNIQUE,
			name        TEXT NOT NULL,
			email       TEXT,
			register_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO users (jid, name, email) VALUES ('alice@lid', 'alice', 'alice@mail.com');
	`); err != nil {
		t.Fatalf("seed old db: %v", err)
	}
	old.Close()

	// running twice proves the migration is idempotent
	for i := 0; i < 2; i++ {
		client, err := sqlite.NewClient(ctx, sqlite.Config{DBPath: dbPath})
		if err != nil {
			t.Fatalf("new client (run %d): %v", i+1, err)
		}

		found, err := user.NewRepo(client.Client()).FindByJID(ctx, "alice@lid")
		if err != nil || found == nil {
			t.Fatalf("find alice (run %d): %v, %v", i+1, found, err)
		}
		if found.Persona != string(persona.DefaultID) {
			t.Fatalf("existing user persona (run %d) = %q, want %q", i+1, found.Persona, persona.DefaultID)
		}
		client.Client().Close()
	}
}

func TestUpdatePersona(t *testing.T) {
	ctx := context.Background()

	client, err := sqlite.NewClient(ctx, sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	t.Cleanup(func() { db.Close() })

	repo := user.NewRepo(db)
	newUser := &domain.User{JID: "bob@lid", Name: "bob", Email: "bob@mail.com", Persona: string(persona.DefaultID)}
	if err := repo.Create(ctx, newUser); err != nil {
		t.Fatalf("create: %v", err)
	}

	for _, want := range []string{string(persona.DirectID), string(persona.FrankieID)} {
		if err := repo.UpdatePersona(ctx, newUser.ID, want); err != nil {
			t.Fatalf("update persona to %q: %v", want, err)
		}
		found, err := repo.FindByID(ctx, newUser.ID)
		if err != nil || found == nil {
			t.Fatalf("find: %v, %v", found, err)
		}
		if found.Persona != want {
			t.Fatalf("persona = %q, want %q", found.Persona, want)
		}
	}
}

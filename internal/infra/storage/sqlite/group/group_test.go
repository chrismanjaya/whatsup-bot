package group_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"whatsupbot/internal/infra/storage/sqlite"
	"whatsupbot/internal/infra/storage/sqlite/group"
	"whatsupbot/internal/util"
)

func TestGroupMembership(t *testing.T) {
	ctx := context.Background()
	client, err := sqlite.NewClient(ctx, sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		INSERT INTO users (id, jid, name) VALUES (1, 'alice@lid', 'alice'), (2, 'bob@lid', 'bob');
		INSERT INTO groups (id, jid, name) VALUES (10, 'g1@g.us', 'trip'), (20, 'g2@g.us', 'g2@g.us'), (30, 'g3@g.us', 'other');
		INSERT INTO group_members (group_id, user_id) VALUES (10, 1), (30, 2); -- as an older version saved them
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	repo := group.NewRepo(db)

	// a new member shares from today, an existing one is left as is
	for _, groupID := range []int64{10, 20} {
		if err := repo.AddMember(ctx, groupID, 1); err != nil {
			t.Fatalf("add member: %v", err)
		}
	}
	for groupID, want := range map[int64]string{10: "", 20: util.GetTodayLocalTimeString(time.DateOnly)} {
		var splitFrom sql.NullString
		if err := db.QueryRow(`SELECT split_from FROM group_members WHERE group_id = ? AND user_id = 1`, groupID).Scan(&splitFrom); err != nil {
			t.Fatalf("read split_from: %v", err)
		}
		if splitFrom.String != want {
			t.Fatalf("group %d split_from = %q, want %q", groupID, splitFrom.String, want)
		}
	}

	if err := repo.UpdateName(ctx, 20, "home"); err != nil {
		t.Fatalf("update name: %v", err)
	}

	groups, err := repo.GetListByUser(ctx, 1)
	if err != nil || len(groups) != 2 || groups[0].Name != "home" || groups[1].Name != "trip" {
		t.Fatalf("alice's groups = %+v, %v; want home and trip", groups, err)
	}
}

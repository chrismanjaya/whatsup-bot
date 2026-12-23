package transaction_test

import (
	"context"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite"
	"whatsupbot/internal/infra/storage/sqlite/transaction"
	"whatsupbot/internal/util"
)

func TestGetListByPeriodScope(t *testing.T) {
	ctx := context.Background()

	client, err := sqlite.NewClient(ctx, sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		INSERT INTO users (id, jid, name) VALUES (1, 'alice@lid', 'alice'), (2, 'bob@lid', 'bob');
		INSERT INTO groups (id, jid, name) VALUES (10, 'g1@g.us', 'g1'), (20, 'g2@g.us', 'g2');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	repo := transaction.NewRepo(db, domain.EventSourceWhatsApp)
	g1, g2 := int64(10), int64(20)
	day := time.Date(2026, 12, 5, 12, 0, 0, 0, util.Jakarta)

	seed := []struct {
		desc    string
		userID  int64
		groupID *int64
	}{
		{"alice personal", 1, nil},
		{"alice in g1", 1, &g1},
		{"bob in g1", 2, &g1},
		{"alice in g2", 1, &g2},
		{"bob personal", 2, nil},
	}
	for _, s := range seed {
		tx := &domain.Transaction{
			UserID:          s.userID,
			Description:     s.desc,
			Type:            domain.Expense,
			Amount:          1000,
			GroupID:         s.groupID,
			TransactionDate: day,
		}
		if err := repo.Create(ctx, tx); err != nil {
			t.Fatalf("create %q: %v", s.desc, err)
		}
	}

	from, to := day.AddDate(0, 0, -1), day.AddDate(0, 0, 1)

	tests := []struct {
		name    string
		userID  int64
		groupID *int64
		want    []string
	}{
		{"personal chat shows all of the user's transactions", 1, nil, []string{"alice in g1", "alice in g2", "alice personal"}},
		{"group chat shows every member's transactions in that group only", 1, &g1, []string{"alice in g1", "bob in g1"}},
		{"other group is isolated", 2, &g2, []string{"alice in g2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total, err := repo.GetListByPeriod(ctx, tt.userID, tt.groupID, from, to, "", -1, 0)
			if err != nil {
				t.Fatalf("GetListByPeriod: %v", err)
			}
			var descs []string
			for _, tx := range got {
				descs = append(descs, tx.Description)
			}
			sort.Strings(descs)
			if len(descs) != len(tt.want) || total != len(tt.want) {
				t.Fatalf("got %v (total %d), want %v", descs, total, tt.want)
			}
			for i := range descs {
				if descs[i] != tt.want[i] {
					t.Fatalf("got %v, want %v", descs, tt.want)
				}
			}
		})
	}
}

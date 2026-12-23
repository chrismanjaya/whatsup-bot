package transaction_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite"
	"whatsupbot/internal/infra/storage/sqlite/transaction"
	"whatsupbot/internal/util"
)

type loggedEvent struct {
	groupID       sql.NullInt64
	entityID      int64
	actorID       int64
	source        string
	action        string
	before, after sql.NullString
}

func openDB(t *testing.T, dbPath string) *sql.DB {
	t.Helper()
	client, err := sqlite.NewClient(context.Background(), sqlite.Config{DBPath: dbPath})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	t.Cleanup(func() { client.Client().Close() })
	return client.Client()
}

func seedGroup(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`
		INSERT INTO users (id, jid, name) VALUES (1, 'alice@lid', 'alice');
		INSERT INTO groups (id, jid, name) VALUES (10, 'g1@g.us', 'g1');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

func listEvents(t *testing.T, db *sql.DB) []loggedEvent {
	t.Helper()
	rows, err := db.Query(`SELECT group_id, entity_id, actor_id, source, action, before, after FROM events ORDER BY id`)
	if err != nil {
		t.Fatalf("query events: %v", err)
	}
	defer rows.Close()

	var events []loggedEvent
	for rows.Next() {
		var e loggedEvent
		if err := rows.Scan(&e.groupID, &e.entityID, &e.actorID, &e.source, &e.action, &e.before, &e.after); err != nil {
			t.Fatalf("scan event: %v", err)
		}
		events = append(events, e)
	}
	return events
}

func amountOf(t *testing.T, snapshot sql.NullString) int64 {
	t.Helper()
	var got struct {
		Amount int64 `json:"amount"`
	}
	if err := json.Unmarshal([]byte(snapshot.String), &got); err != nil {
		t.Fatalf("decode snapshot %q: %v", snapshot.String, err)
	}
	return got.Amount
}

func groupExpense(desc string) *domain.Transaction {
	groupID := int64(10)
	return &domain.Transaction{
		UserID:          1,
		Description:     desc,
		Type:            domain.Expense,
		Amount:          25000,
		Category:        domain.CategoryFood,
		IsShared:        true,
		GroupID:         &groupID,
		TransactionDate: time.Date(2026, 12, 5, 0, 0, 0, 0, util.Jakarta),
	}
}

func TestEveryChangeLogsOneEvent(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "test.db"))
	seedGroup(t, db)
	repo := transaction.NewRepo(db, domain.EventSourceWhatsApp)

	// add
	tx := groupExpense("kopi")
	if err := repo.Create(ctx, tx); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := repo.SetMessage(ctx, tx.ID, "msg-1"); err != nil {
		t.Fatalf("set message: %v", err)
	}

	// update, built like the amend usecase does: without owner or group
	change := &domain.Transaction{ID: tx.ID, Description: "kopi", Type: domain.Expense, Amount: 30000, Category: domain.CategoryFood, TransactionDate: tx.TransactionDate}
	if err := repo.Update(ctx, change); err != nil {
		t.Fatalf("update: %v", err)
	}
	// saving the same values again is not a change
	if err := repo.Update(ctx, change); err != nil {
		t.Fatalf("update again: %v", err)
	}

	found, err := repo.FindByID(ctx, tx.ID)
	if err != nil || found == nil || found.Amount != 30000 || found.UserID != 1 {
		t.Fatalf("find by id = %+v, %v; want alice's 30000", found, err)
	}

	// delete
	if err := repo.Delete(ctx, tx.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if found, err := repo.FindByID(ctx, tx.ID); err != nil || found != nil {
		t.Fatalf("find deleted = %+v, %v; want nil, nil", found, err)
	}

	events := listEvents(t, db)
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3: %+v", len(events), events)
	}
	for i, action := range []string{"add", "update", "delete"} {
		e := events[i]
		if e.action != action || e.source != "whatsapp" || e.entityID != tx.ID || e.actorID != 1 || e.groupID.Int64 != 10 {
			t.Fatalf("event %d = %+v, want %s by alice in group 10", i, e, action)
		}
	}

	add, update, remove := events[0], events[1], events[2]
	if add.before.Valid || amountOf(t, add.after) != 25000 {
		t.Fatalf("add event = %+v", add)
	}
	if amountOf(t, update.before) != 25000 || amountOf(t, update.after) != 30000 {
		t.Fatalf("update event = %+v", update)
	}
	if remove.after.Valid || amountOf(t, remove.before) != 30000 {
		t.Fatalf("delete event = %+v", remove)
	}
}

func TestChangeAndEventAreSavedTogether(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "test.db"))
	seedGroup(t, db)

	// the events table rejects this source, so the insert before it must be undone
	if err := transaction.NewRepo(db, "unknown").Create(ctx, groupExpense("kopi")); err == nil {
		t.Fatal("create succeeded without its event")
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM transactions`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("got %d transactions, %v; want none", count, err)
	}
}

func TestChangeMissingTransaction(t *testing.T) {
	ctx := context.Background()
	db := openDB(t, filepath.Join(t.TempDir(), "test.db"))
	repo := transaction.NewRepo(db, domain.EventSourceWhatsApp)

	for _, id := range []int64{0, 99} {
		if err := repo.Update(ctx, &domain.Transaction{ID: id}); !errors.Is(err, constant.ErrTransactionNotFound) {
			t.Fatalf("update %d: err = %v, want ErrTransactionNotFound", id, err)
		}
		if err := repo.Delete(ctx, id); !errors.Is(err, constant.ErrTransactionNotFound) {
			t.Fatalf("delete %d: err = %v, want ErrTransactionNotFound", id, err)
		}
	}
	if events := listEvents(t, db); len(events) != 0 {
		t.Fatalf("got events %+v, want none", events)
	}
}

// The bot and the web server are two processes with their own connections to one file.
func TestTwoClientsWriteAtTheSameTime(t *testing.T) {
	const perClient = 40

	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	bot, web := openDB(t, dbPath), openDB(t, dbPath)
	seedGroup(t, bot)

	var wg sync.WaitGroup
	for db, source := range map[*sql.DB]domain.EventSource{bot: domain.EventSourceWhatsApp, web: domain.EventSourceWeb} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			repo := transaction.NewRepo(db, source)
			for i := range perClient {
				tx := groupExpense(fmt.Sprint(source, i))
				if err := repo.Create(ctx, tx); err != nil {
					t.Errorf("%s create: %v", source, err)
					return
				}
				tx.Amount++
				if err := repo.Update(ctx, tx); err != nil {
					t.Errorf("%s update: %v", source, err)
					return
				}
			}
		}()
	}
	wg.Wait()

	if events := listEvents(t, bot); len(events) != 4*perClient {
		t.Fatalf("got %d events, want %d", len(events), 4*perClient)
	}
}

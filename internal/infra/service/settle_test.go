package service

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite"
	grouprepo "whatsupbot/internal/infra/storage/sqlite/group"
	settlementrepo "whatsupbot/internal/infra/storage/sqlite/settlement"
	transactionrepo "whatsupbot/internal/infra/storage/sqlite/transaction"
	userrepo "whatsupbot/internal/infra/storage/sqlite/user"
	groupuc "whatsupbot/internal/usecase/group"
	personauc "whatsupbot/internal/usecase/persona"
	settlementuc "whatsupbot/internal/usecase/settlement"
	transactionuc "whatsupbot/internal/usecase/transaction"
	useruc "whatsupbot/internal/usecase/user"
	"whatsupbot/internal/util"
)

const everyoneSettled = "Everyone is settled up"

// chat drives the bot like a WhatsApp group would, on a real database.
type chat struct {
	t       *testing.T
	db      *sql.DB
	bot     *Chatbot
	groupID int64
	sent    int
}

func newChat(t *testing.T, names ...string) *chat {
	t.Helper()
	client, err := sqlite.NewClient(context.Background(), sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	db := client.Client()
	t.Cleanup(func() { db.Close() })

	groupRepo, userRepo := grouprepo.NewRepo(db), userrepo.NewRepo(db)
	transactionRepo := transactionrepo.NewRepo(db, domain.EventSourceWhatsApp)
	settlements := settlementuc.NewModule(groupRepo, settlementrepo.NewRepo(db, domain.EventSourceWhatsApp), transactionRepo)

	c := &chat{t: t, db: db, bot: &Chatbot{
		registerUser:     useruc.NewRegister(userRepo),
		validateUser:     useruc.NewValidate(userRepo),
		validateGroup:    groupuc.NewValidate(groupRepo, userRepo),
		amendTransaction: transactionuc.NewAmend(transactionRepo),
		splitTransaction: settlements.SplitUsecase(),
		getBalance:       settlements.GetBalanceUsecase(),
		recordSettlement: settlements.RecordUsecase(),
		amendSettlement:  settlements.AmendUsecase(),
		picker:           personauc.NewPicker(),
	}}
	for _, name := range names {
		c.say(name, "register "+name)
	}

	group, err := groupRepo.FindByJID(context.Background(), "g1@g.us")
	if err != nil || group == nil {
		t.Fatalf("find group: %v, %v", group, err)
	}
	c.groupID = group.ID
	if _, err := db.Exec(`UPDATE users SET persona = 'direct'`); err != nil {
		t.Fatalf("set persona: %v", err)
	}
	return c
}

func (c *chat) process(message *IncomingMessage) (string, string) {
	c.t.Helper()
	message.ChatJID, message.IsGroup, message.ReceivedAt = "g1@g.us", true, time.Now().In(util.Jakarta)

	var texts []string
	lastID := ""
	for _, reply := range c.bot.ProcessIncomingMessage(context.Background(), message) {
		texts = append(texts, reply.Text)
		if reply.Metadata.Settlement != nil {
			c.sent++
			lastID = fmt.Sprint("bot-", c.sent)
			if err := c.bot.UpdateSettlementMessageID(context.Background(), reply.Metadata.Settlement.ID, lastID); err != nil {
				c.t.Fatalf("update message id: %v", err)
			}
		}
	}
	return strings.Join(texts, "\n---\n"), lastID
}

// say returns the bot's answer and the ID of its last settlement confirmation.
func (c *chat) say(name, text string, mentions ...string) (string, string) {
	c.t.Helper()
	return c.process(&IncomingMessage{SenderJID: name + "@lid", Text: text, MentionedJIDs: mentions})
}

func (c *chat) reply(name, messageID, text string) (string, string) {
	c.t.Helper()
	return c.process(&IncomingMessage{SenderJID: name + "@lid", Text: text, StanzaID: messageID, QuotedText: "*SETTLEMENT*", IsReply: true})
}

func (c *chat) spend(name string, amount int64) {
	c.t.Helper()
	if _, err := c.db.Exec(`
		INSERT INTO transactions (user_id, description, type, amount, category, is_shared, group_id, transaction_date)
		SELECT id, 'x', 'DB', ?, 'food', 1, ?, ? FROM users WHERE name = ?`,
		amount, c.groupID, time.Now().In(util.Jakarta), name); err != nil {
		c.t.Fatalf("spend: %v", err)
	}
}

func (c *chat) count(query string) int {
	c.t.Helper()
	var count int
	if err := c.db.QueryRow(query).Scan(&count); err != nil {
		c.t.Fatalf("%s: %v", query, err)
	}
	return count
}

func expectText(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestSettleConversation(t *testing.T) {
	c := newChat(t, "alice", "bob")
	c.spend("bob", 300_000)

	got, _ := c.say("alice", "settle")
	expectText(t, got, "alice has to pay *IDR150,000*", "alice → bob: *IDR150,000*", "settle all")

	// part, then fix it
	got, id := c.say("alice", "settle 100rb")
	expectText(t, got, "*SETTLEMENT*\n- From: *alice*\n- To: *bob*\n- Amount: *IDR100,000*", "alice → bob: *IDR50,000*")
	got, _ = c.reply("bob", id, "delete")
	expectText(t, got, "Only its owner")
	got, _ = c.reply("alice", id, "ok makasih")
	expectText(t, got, "Reply with a new amount")
	got, id = c.reply("alice", id, "change to 120rb")
	expectText(t, got, "Amount: *IDR120,000*", "alice → bob: *IDR30,000*")

	// the rest: settle and split agree
	got, _ = c.say("alice", "lunas")
	expectText(t, got, "Amount: *IDR30,000*", everyoneSettled)
	got, _ = c.say("bob", "split")
	expectText(t, got, "bob: IDR300,000", "Total: *IDR300,000*", everyoneSettled)
	got, _ = c.say("alice", "lunas")
	expectText(t, got, "Nothing to pay there")

	// delete the first one
	got, _ = c.reply("alice", id, "hapus")
	expectText(t, got, "Payment deleted", "alice → bob: *IDR120,000*")
	got, _ = c.reply("alice", id, "hapus")
	expectText(t, got, "Payment not found")

	// add, update, add, delete; never an expense
	if got := c.count(`SELECT COUNT(*) FROM events WHERE entity_type = 'settlement' AND source = 'whatsapp' AND actor_id = 1 AND group_id IS NOT NULL`); got != 4 {
		t.Fatalf("got %d settlement events, want 4", got)
	}
	if got := c.count(`SELECT COUNT(*) FROM transactions`); got != 1 {
		t.Fatalf("got %d transactions, want 1", got)
	}
}

func TestSettleReceivedFromMember(t *testing.T) {
	c := newChat(t, "alice", "bob")
	c.spend("bob", 300_000)

	// a mention may carry an ID the member did not register with, followed by the one they did
	got, _ := c.say("bob", "settle 50rb from @628111", "628111@s.whatsapp.net", "alice@lid")
	expectText(t, got, "From: *alice*", "To: *bob*", "alice → bob: *IDR100,000*")
	got, _ = c.say("bob", "settle all from Alice")
	expectText(t, got, "Amount: *IDR100,000*", everyoneSettled)
}

func TestSettleWithSeveralMembers(t *testing.T) {
	c := newChat(t, "alice", "bob", "carol")
	c.spend("bob", 300_000)
	c.spend("carol", 300_000)

	got, _ := c.say("alice", "settle 50rb")
	expectText(t, got, "more than one person")
	got, _ = c.say("alice", "settle 50rb @bob")
	expectText(t, got, "To: *bob*", "alice → carol: *IDR100,000*", "alice → bob: *IDR50,000*")

	// one confirmation each, saved together, with one balance at the end
	got, _ = c.say("alice", "settle all")
	if n := strings.Count(got, "*SETTLEMENT*"); n != 2 || strings.Count(got, everyoneSettled) != 1 {
		t.Fatalf("got %d confirmations in:\n%s", n, got)
	}
}

func TestSettleRejects(t *testing.T) {
	c := newChat(t, "alice", "bob")
	c.spend("bob", 300_000)

	for text, want := range map[string]string{
		"settle 150":             "amount doesn't look right",
		"settle 20000jt":         "amount doesn't look right",
		"settle 50rb hotel":      "No other member",
		"settle 50rb @alice":     "No other member",
		"settle 50rb @628999":    "No other member",
		"settle all from @bob":   "Nothing to pay there",
		"settle 50rb from alice": "No other member",
	} {
		got, _ := c.say("alice", text)
		expectText(t, got, want)
	}
	if got := c.count(`SELECT COUNT(*) FROM settlements`); got != 0 {
		t.Fatalf("saved %d settlements, want none", got)
	}

	replies := c.bot.ProcessIncomingMessage(context.Background(), &IncomingMessage{ChatJID: "alice@lid", SenderJID: "alice@lid", Text: "settle"})
	if len(replies) != 1 {
		t.Fatalf("got %d replies in a private chat", len(replies))
	}
	expectText(t, replies[0].Text, "Send that in the group")
}

func TestBalanceStartsOnDate(t *testing.T) {
	c := newChat(t, "alice", "bob")
	c.spend("bob", 300_000)

	tomorrow := time.Now().In(util.Jakarta).AddDate(0, 0, 1)
	if _, err := c.db.Exec(`UPDATE groups SET balance_since = ?`, tomorrow.Format(time.DateOnly)); err != nil {
		t.Fatalf("set balance start: %v", err)
	}

	got, _ := c.say("alice", "split")
	expectText(t, got, "bob: IDR300,000", "since "+tomorrow.Format("2 Jan 2006"), everyoneSettled)
}

package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	alice, bob, carol = 1, 2, 3
	home, trip        = 1, 2
)

// spend records an expense the way the bot does; groupID 0 is a private chat.
func (s *site) spend(userID, groupID int64, day, text string, amount int64, category domain.Category) int64 {
	s.t.Helper()
	return s.record(domain.Expense, userID, groupID, day, text, amount, category)
}

func (s *site) record(kind domain.TransactionType, userID, groupID int64, day, text string, amount int64, category domain.Category) int64 {
	s.t.Helper()
	transaction := &domain.Transaction{
		UserID: userID, Type: kind, Description: text, Amount: amount, Category: category,
		TransactionDate: s.day(day), CreatedAt: time.Now(),
	}
	if groupID > 0 {
		transaction.GroupID, transaction.IsShared = &groupID, true
	}
	if err := s.transactions.Create(context.Background(), transaction); err != nil {
		s.t.Fatalf("record %s: %v", text, err)
	}
	return transaction.ID
}

func (s *site) settle(groupID, from, to int64, day string, amount int64) {
	s.t.Helper()
	settlement := &domain.Settlement{GroupID: groupID, FromUserID: from, ToUserID: to, Amount: amount, SettlementDate: s.day(day), RecordedBy: from}
	if err := s.settlements.Create(context.Background(), []*domain.Settlement{settlement}); err != nil {
		s.t.Fatalf("settle: %v", err)
	}
}

func (s *site) day(value string) time.Time {
	s.t.Helper()
	date, err := time.ParseInLocation(time.DateOnly, value, util.Jakarta)
	if err != nil {
		s.t.Fatal(err)
	}
	return date
}

func (b *browser) open(target string) string {
	b.t.Helper()
	status, _, body := b.get(target)
	if status != http.StatusOK {
		b.t.Fatalf("%s = %d", target, status)
	}
	return body
}

func expectNone(t *testing.T, what, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(body, text) {
			t.Fatalf("%s shows %q", what, text)
		}
	}
}

func TestPrivateExpensesStayPrivate(t *testing.T) {
	s := newSite(t)
	s.spend(alice, 0, "2026-12-20", "alice-secret", 777000, domain.CategoryGift)
	s.spend(alice, home, "2026-12-20", "home-dinner", 50000, domain.CategoryFood)
	s.spend(alice, trip, "2026-12-20", "trip-hotel", 40000, domain.CategoryHousing)
	s.spend(bob, 0, "2026-12-20", "bob-secret", 888000, domain.CategoryGift)
	s.record(domain.Income, alice, 0, "2026-12-20", "alice-salary", 999000, domain.CategorySalary)
	s.record(domain.Income, alice, trip, "2026-12-20", "trip-refund", 666000, domain.CategoryOther)
	a, b, c := s.signIn(alice, 0), s.signIn(bob, 0), s.signIn(carol, 0)

	// my personal space shows my private expenses, and nothing from a group
	for _, view := range []string{viewCalendar, viewTransactions, viewHistory} {
		body := a.open(s.url + "/personal/" + view)
		expect(t, view, http.StatusOK, http.StatusOK, body, "alice-secret", "Rp777.000", "alice-salary", "Rp999.000")
		expectNone(t, "personal "+view, body, "home-dinner", "trip-hotel", "bob-secret", "trip-refund")
	}

	// another member never sees them, whatever they add to the address
	for _, query := range []string{"", "?user=1", "?user_id=1", "?hide_member=2", "?q=secret", "?before=999"} {
		for _, view := range []string{viewCalendar, viewTransactions, viewHistory} {
			expectNone(t, "bob's "+view+query, b.open(s.url+"/personal/"+view+query), "alice-secret", "777.000", "alice-salary")
			expectNone(t, "carol's "+view+query, c.open(s.url+"/personal/"+view+query), "alice-secret", "bob-secret")
		}
	}

	// no group shows a private expense, not even to its owner, nor any income
	for _, reader := range []*browser{a, b} {
		for _, view := range views {
			body := reader.open(s.url + spacePath(trip, view.Key))
			expectNone(t, "group "+view.Key, body, "alice-secret", "bob-secret", "777.000", "888.000", "home-dinner", "trip-refund", "alice-salary")
		}
	}

	// private expenses don't move the balance: only half the hotel is owed
	expect(t, "balance", http.StatusOK, http.StatusOK, b.open(s.url+spacePath(trip, viewBalance)), "You owe Alice", "Rp20.000")

	// there are no other addresses in the personal space
	for _, path := range []string{"/personal/nope", "/personal/2/calendar"} {
		status, _, _ := a.get(s.url + path)
		expect(t, path, status, http.StatusNotFound, "")
	}
	status, _, body := newBrowser(t).get(s.url + "/personal/calendar")
	expect(t, "signed out", status, http.StatusUnauthorized, body, "Sign in from WhatsApp")
}

func TestBalanceMatchesSettle(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-11-28", "flights", 300001, domain.CategoryTransport)
	s.spend(bob, trip, "2026-12-03", "lunch", 90000, domain.CategoryFood)
	s.spend(alice, trip, "2026-12-05", "taxi", 60000, domain.CategoryTransport)
	s.settle(trip, bob, alice, "2026-12-10", 35000)

	balance, err := s.balance.Execute(context.Background(), &domain.Group{ID: trip})
	if err != nil {
		t.Fatal(err)
	}
	owed := balance.Members[0].Amount
	if owed != 150000-45000+30000-35000 {
		t.Fatalf("alice is owed %d", owed)
	}

	a, b := s.signIn(alice, 0), s.signIn(bob, 0)
	body := a.open(s.url + spacePath(trip, viewBalance))
	expect(t, "alice", http.StatusOK, http.StatusOK, body,
		"owes you", rupiah(owed), "Rp360.001", minus+"Rp225.001", minus+"Rp35.000", // how it adds up
		"Spent in December", "Rp150.000", "Rp150.001 less than November", "Rp75.000")
	expect(t, "bob", http.StatusOK, http.StatusOK, b.open(s.url+spacePath(trip, viewBalance)), "You owe Alice", rupiah(owed))
	expect(t, "summary", http.StatusOK, http.StatusOK, b.open(s.url+spacePath(trip, viewCalendar)), "You owe", rupiah(owed))

	// a day the balance doesn't count shows no share
	if _, err := s.db.Exec(`UPDATE groups SET balance_since = '2026-12-01' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	november := a.open(s.url + spacePath(trip, viewTransactions) + "?date=2026-11")
	expect(t, "november", http.StatusOK, http.StatusOK, november, "flights")
	expectNone(t, "november", november, "you lent")
	expect(t, "since", http.StatusOK, http.StatusOK, a.open(s.url+spacePath(trip, viewBalance)), "Counts everything from Tue, 1 Dec")
}

func TestTransactionsShowOneMonth(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-09-30", "september-end", 1000, domain.CategoryFood)
	s.spend(alice, trip, "2026-12-01", "december-first", 2000, domain.CategoryFood)
	s.spend(bob, trip, "2026-12-31", "december-last", 4000, domain.CategoryTransport)
	s.settle(trip, bob, alice, "2026-10-15", 500)
	a := s.signIn(alice, 0)
	target := s.url + spacePath(trip, viewTransactions)

	body := a.open(target)
	expect(t, "december", http.StatusOK, http.StatusOK, body, "December 2026", "Rp6.000", "2 expenses", "you lent Rp1.000", "you owe Rp2.000", "Show October 2026", "date=2026-10")
	expectNone(t, "december", body, "september-end")
	if strings.Index(body, "december-last") > strings.Index(body, "december-first") {
		t.Fatal("the newest expense is not on top")
	}

	// empty months are skipped, but a month with only a settlement is not
	body = a.open(target + "?date=2026-10")
	expect(t, "october", http.StatusOK, http.StatusOK, body, "paid you", "Rp500", "0 expenses", "Show September 2026")
	body = a.open(target + "?date=2026-09")
	expect(t, "september", http.StatusOK, http.StatusOK, body, "september-end")
	expectNone(t, "september", body, `class="outline older"`)
	expect(t, "empty month", http.StatusOK, http.StatusOK, a.open(target+"?date=2026-08"), "No expenses this month.")
}

func TestFilter(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-12-01", "Nasi Goreng", 1000, domain.CategoryFood)
	s.spend(bob, trip, "2026-12-02", "train", 2000, domain.CategoryTransport)
	s.settle(trip, bob, alice, "2026-12-03", 700)
	a := s.signIn(alice, 0)
	const food, train, payment = ">Nasi Goreng<", ">train<", "Rp700<"

	tests := []struct {
		name  string
		query string
		want  []string
		none  []string
	}{
		{"nothing hidden", "", []string{food, train, payment, "Rp3.000"}, []string{"Show all"}},
		{"hide a member", "hide_member=2", []string{food, "Rp1.000", "Show all"}, []string{train, payment}},
		{"hide a category", "hide_category=food", []string{train, payment, "Show Food"}, []string{food}},
		{"hide settlements", "hide_category=settlement", []string{food, train}, []string{payment}},
		{"only one category", "only_category=food", []string{food, "Show Transport", "Show all again", "Show all<"}, []string{train, payment}},
		{"only wins over hidden", "only_category=food&hide_category=food", []string{food}, []string{train, payment}},
		{"only a category of another month", "only_category=gift", []string{"Nothing matches the filter", "Hide Gift"}, []string{food, train, payment}},
		{"only nonsense is ignored", "only_category=nope", []string{food, train, payment}, []string{"Show all<", "nope"}},
		{"search ignores case", "q=nasi", []string{food, `value="nasi"`}, []string{train, payment}},
		{"search a category", "q=transport", []string{train}, []string{food}},
		{"nothing left", "q=zzz", []string{"Nothing matches the filter"}, []string{food, train, payment}},
		{"nonsense is ignored", "date=soon&hide_member=x&hide_category=nope&hide_member=-1", []string{food, train, payment}, []string{"Show all", "nope"}},
		{"a search is not markup", "q=" + url.QueryEscape(`"><script>alert(1)</script>`), []string{"Nothing matches"}, []string{"<script>alert"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, view := range []string{viewTransactions, viewCalendar} {
				body := a.open(s.url + spacePath(trip, view) + "?" + tt.query)
				if view == viewTransactions {
					expect(t, view, http.StatusOK, http.StatusOK, body, tt.want...)
				}
				expectNone(t, view, body, tt.none...)
			}
		})
	}
}

func TestFilterOnly(t *testing.T) {
	today := parseDay("2026-12-22")
	s := parseState(trip, viewCalendar, url.Values{"hide_category": {"tax"}}, today)

	// one category, then another next to it, then back to all
	s = s.withCategories("food")
	if s.isCategoryHidden("food") || !s.isCategoryHidden("transport") || !s.isCategoryHidden("tax") {
		t.Fatalf("only food: %+v", s)
	}
	s = s.withCategoryToggled("transport")
	if s.isCategoryHidden("food") || s.isCategoryHidden("transport") || !s.isCategoryHidden("tax") {
		t.Fatalf("food and transport: %+v", s)
	}
	if next := s.withMonth(1); parseState(trip, viewCalendar, next.values(), today).isCategoryHidden("transport") {
		t.Fatal("the next month forgot the filter")
	}
	s = s.withCategoryToggled("food").withCategoryToggled("transport")
	if s.isCategoryHidden("food") || s.isCategoryHidden("tax") || s.filterCount() != 0 {
		t.Fatalf("none left: %+v", s)
	}

	// the same for a member, by hiding the others
	w := newSite(t)
	w.spend(alice, trip, "2026-12-01", "hotel", 1000, domain.CategoryHousing)
	a := w.signIn(alice, 0)
	target := w.url + spacePath(trip, viewTransactions)
	expect(t, "members", 200, 200, a.open(target), `hide_member=2" data-key="Alice (You)" aria-label="Show only Alice (You)"`)
	expect(t, "only alice", 200, 200, a.open(target+"?hide_member=2"), `data-key="Alice (You)" aria-label="Show all again"`, `aria-label="Show only &lt;b&gt;Bob`)
}

func TestCalendar(t *testing.T) {
	s := newSite(t)
	for i := range 6 {
		s.spend(alice, trip, "2026-12-05", fmt.Sprintf("item-%d", i), 1000, domain.CategoryFood)
	}
	s.spend(alice, trip, "2026-11-30", "month-before", 5000, domain.CategoryFood)
	a := s.signIn(alice, 0)
	target := s.url + spacePath(trip, viewCalendar)
	selected := regexp.MustCompile(`<section class="day" id="day-([0-9-]+)">`)

	tests := []struct {
		query        string
		wantSelected string
		wantCells    int
	}{
		{"", "2026-12-22", 35},                     // today, in Jakarta
		{"?date=2026-12-05", "2026-12-05", 35},     // a day
		{"?date=2026-11", "2026-11-30", 35},        // the newest day with an entry
		{"?date=2026-08", "2026-08-01", 42},        // nothing there: the first
		{"?date=2026-02-31", "2026-12-22", 35},     // no such day
		{"?date=9999-01-01", "2026-12-22", 35},     // out of range
		{"?date=2026-12&q=item", "2026-12-22", 35}, // a filter keeps the month
	}
	for _, tt := range tests {
		body := a.open(target + tt.query)
		match := selected.FindAllStringSubmatch(body, -1)
		if len(match) != 1 || match[0][1] != tt.wantSelected {
			t.Fatalf("%q selected %v, want %s", tt.query, match, tt.wantSelected)
		}
		if cells := strings.Count(body, ` cell"`); cells != tt.wantCells {
			t.Fatalf("%q has %d cells, want %d", tt.query, cells, tt.wantCells)
		}
	}

	// a busy day says how many more there are; days around the month show too
	body := a.open(target)
	expect(t, "busy day", http.StatusOK, http.StatusOK, body, "3 more", "Sat, 5 Dec, 6 expenses, Rp6.000", "Mon, 30 Nov, 1 expense, Rp5.000", "month-before")
	if strings.Contains(body, "style=") {
		t.Fatal("the content security policy blocks inline styles")
	}
}

func TestHistory(t *testing.T) {
	s := newSite(t)
	ctx := context.Background()
	id := s.spend(alice, trip, "2026-12-05", "dinner", 1000, domain.CategoryOther)
	changed, err := s.transactions.FindByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	changed.Amount, changed.Category = 2500, domain.CategoryFood
	if err := s.transactions.Update(ctx, changed); err != nil {
		t.Fatal(err)
	}
	if err := s.transactions.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	s.settle(trip, bob, alice, "2026-12-06", 700)

	body := s.signIn(alice, 0).open(s.url + spacePath(trip, viewHistory))
	expect(t, "history", http.StatusOK, http.StatusOK, body,
		"added", "updated", "deleted", "Amount changed from Rp1.000 to Rp2.500", "Category changed from Other to Food",
		"paid you</strong>", "Rp700, Sun, 6 Dec", "Rp2.500, Food, Sat, 5 Dec")

	// older changes are one link away, with none lost or shown twice
	for i := range 120 {
		s.spend(alice, home, "2026-12-07", fmt.Sprintf("bulk-%03d.", i), 1, domain.CategoryFood)
	}
	a := s.signIn(alice, 0)
	seen, pages := "", 0
	older := regexp.MustCompile(`class="outline older" href="([^"]+)"`)
	for next := spacePath(home, viewHistory); next != ""; pages++ {
		body := a.open(s.url + next)
		seen += body
		next = ""
		if match := older.FindStringSubmatch(body); match != nil {
			next = strings.ReplaceAll(match[1], "&amp;", "&")
		}
	}
	if pages != 3 {
		t.Fatalf("got %d pages, want 3", pages)
	}
	for i := range 120 {
		if count := strings.Count(seen, fmt.Sprintf("bulk-%03d.", i)); count != 1 {
			t.Fatalf("change %d shows %d times", i, count)
		}
	}
}

func TestSpacePicker(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)

	// another space keeps the view and month, not the filter
	body := a.open(s.url + spacePath(trip, viewBalance) + "?date=2026-10&hide_member=2")
	expect(t, "picker", http.StatusOK, http.StatusOK, body, `href="/groups/1/balance?date=2026-10"`, `href="/personal/balance?date=2026-10"`)
	expectNone(t, "personal tabs", a.open(s.url+"/personal/calendar"), "Members", "not in a group yet")
}

func TestCompression(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)
	req, _ := http.NewRequest(http.MethodGet, s.url+spacePath(trip, viewCalendar), nil)
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := a.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.Header.Get("Content-Encoding") != "gzip" || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("headers = %v", resp.Header)
	}
}

func TestSettleUpStandsOut(t *testing.T) {
	s := newSite(t)
	s.settle(trip, alice, bob, "2026-12-05", 700)
	for i := range 6 {
		s.spend(alice, trip, "2026-12-05", fmt.Sprintf("item-%d", i), 1000, domain.CategoryFood)
	}
	s.spend(alice, trip, "2026-12-06", "kopi", 1000, domain.CategoryFood)
	a := s.signIn(alice, 0)

	// the day is outlined, and the settlement shows although four newer expenses fill the cell
	target := s.url + spacePath(trip, viewCalendar) + "?date=2026-12-05"
	body := a.open(target)
	expect(t, "calendar", 200, 200, body, `chip is-plain is-settlement" title="You paid &lt;b&gt;Bob`, "4 more")
	if got := strings.Count(body, "has-settlement"); got != 1 {
		t.Fatalf("%d days outlined, want 1", got)
	}
	expectNone(t, "hidden", a.open(target+"&hide_category=settlement"), "has-settlement", "is-settlement")

	// history words it apart from an expense
	page := s.url + "/groups/2/settlements"
	status, _, _ := a.post(page, paymentFor("2", "1", "5000", "2026-12-20"))
	expect(t, "record", status, 200, "")
	status, _, _ = a.post(page+"/2/delete", nil)
	expect(t, "delete", status, 200, "")
	expect(t, "history", 200, 200, a.open(s.url+"/groups/2/history"), "action-settle", "recorded a settle-up:", "action-delete", "deleted a settle-up:", "&lt;b&gt;Bob&lt;/b&gt; paid you")
}

package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"whatsupbot/internal/domain"
)

// dump lists every transaction and counts the events, to see whether anything changed.
func (s *site) dump() string {
	s.t.Helper()
	rows, err := s.db.Query(`
		SELECT id || '|' || user_id || '|' || IFNULL(group_id, '-') || '|' || description || '|' || amount || '|' || category || '|' || substr(transaction_date, 1, 10)
		FROM transactions ORDER BY id`)
	if err != nil {
		s.t.Fatal(err)
	}
	defer rows.Close()

	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			s.t.Fatal(err)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (s *site) countEvents(action domain.EventAction) int {
	s.t.Helper()
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM events WHERE action = ?`, action).Scan(&count); err != nil {
		s.t.Fatal(err)
	}
	return count
}

func formFor(amount, description, category, date string) url.Values {
	return url.Values{"amount": {amount}, "description": {description}, "category": {category}, "date": {date}}
}

func TestOnlyTheOwnerChangesAnExpense(t *testing.T) {
	s := newSite(t)
	shared := s.spend(alice, trip, "2026-12-20", "trip-hotel", 40000, domain.CategoryHousing)
	atHome := s.spend(alice, home, "2026-12-20", "home-dinner", 50000, domain.CategoryFood)
	private := s.spend(alice, 0, "2026-12-20", "alice-secret", 777000, domain.CategoryGift)
	income := s.record(domain.Income, alice, trip, "2026-12-20", "trip-refund", 666000, domain.CategoryOther)
	deleted := s.spend(alice, trip, "2026-12-20", "gone-taxi", 30000, domain.CategoryTransport)
	deletedPrivate := s.spend(alice, 0, "2026-12-20", "gone-secret", 30000, domain.CategoryGift)
	for _, id := range []int64{deleted, deletedPrivate} {
		if err := s.transactions.Delete(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c, visitor := s.signIn(alice, 0), s.signIn(bob, 0), s.signIn(carol, 0), newBrowser(t)
	before := s.dump()

	inTrip, inHome, inPersonal, inUnknown := "/groups/2", "/groups/1", "/personal", "/groups/99"
	tests := []struct {
		name  string
		who   *browser
		space string
		id    int64
		want  int
	}{
		{"another member", b, inTrip, shared, http.StatusForbidden},
		{"someone outside the group", c, inTrip, shared, http.StatusNotFound},
		{"signed out", visitor, inTrip, shared, http.StatusUnauthorized},
		{"another group, through mine", b, inTrip, atHome, http.StatusNotFound},
		{"another group", b, inHome, atHome, http.StatusNotFound},
		{"private, through my personal space", b, inPersonal, private, http.StatusNotFound},
		{"private, through a group", b, inTrip, private, http.StatusNotFound},
		{"shared, through my personal space", b, inPersonal, shared, http.StatusNotFound},
		{"my own, through another group", a, inHome, shared, http.StatusNotFound},
		{"my own private one, through a group", a, inTrip, private, http.StatusNotFound},
		{"an income", a, inTrip, income, http.StatusNotFound},
		{"unknown group", a, inUnknown, shared, http.StatusNotFound},
		{"unknown expense", a, inTrip, 999, http.StatusNotFound},
	}
	for _, tt := range tests {
		for _, action := range []string{"", "/move", "/delete"} {
			target := fmt.Sprintf("%s%s/expenses/%d%s", s.url, tt.space, tt.id, action)
			status, _, body := tt.who.post(target, formFor("1000", "hacked", "food", "2026-12-01"))
			expect(t, tt.name+action, status, tt.want, body)
			expectNone(t, tt.name+action, body, "alice-secret")
		}
		status, _, body := tt.who.get(fmt.Sprintf("%s%s/expenses/%d/edit", s.url, tt.space, tt.id))
		expect(t, tt.name+" editing", status, tt.want, body)
		if tt.want != http.StatusForbidden {
			for _, path := range []string{fmt.Sprintf("/%d", tt.id), fmt.Sprintf("/new?copy=%d", tt.id)} {
				status, _, body := tt.who.get(s.url + tt.space + "/expenses" + path)
				expect(t, tt.name+" reading "+path, status, tt.want, body)
				expectNone(t, tt.name+" reading "+path, body, "alice-secret")
			}
		}
	}

	// undoing a delete has the same rules
	for _, tt := range []struct {
		who   *browser
		space string
		id    int64
		want  int
	}{
		{b, inTrip, deleted, http.StatusForbidden},
		{c, inTrip, deleted, http.StatusNotFound},
		{visitor, inTrip, deleted, http.StatusUnauthorized},
		{b, inPersonal, deletedPrivate, http.StatusNotFound},
		{b, inTrip, deletedPrivate, http.StatusNotFound},
		{a, inHome, deleted, http.StatusNotFound},
		{a, inTrip, shared, http.StatusNotFound}, // not deleted
	} {
		status, _, _ := tt.who.post(fmt.Sprintf("%s%s/expenses/%d/restore", s.url, tt.space, tt.id), nil)
		expect(t, fmt.Sprintf("restore %d in %s", tt.id, tt.space), status, tt.want, "")
	}

	// nor can someone add to a group they are not in, or from another website
	for _, path := range []string{"/expenses", "/expenses/quick"} {
		form := formFor("1000", "hacked", "food", "2026-12-01")
		form.Set("text", "hacked 10rb")
		status, _, _ := c.post(s.url+inTrip+path, form)
		expect(t, "add outside", status, http.StatusNotFound, "")
		status, _, _ = visitor.post(s.url+inPersonal+path, form)
		expect(t, "add signed out", status, http.StatusUnauthorized, "")
		status, _, _ = a.post(s.url+inTrip+path, form, "Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site")
		expect(t, "add from another website", status, http.StatusForbidden, "")
	}

	if after := s.dump(); after != before {
		t.Fatalf("something changed:\n%s\n\nwas:\n%s", after, before)
	}

	// another member can look, without a form
	body := b.open(fmt.Sprintf("%s%s/expenses/%d", s.url, inTrip, shared))
	expect(t, "details", http.StatusOK, http.StatusOK, body, "trip-hotel", "you owe Rp20.000", "Only Alice can change")
	expectNone(t, "details", body, `name="amount"`, "/delete", "/edit")
	expectNone(t, "bob's calendar", b.open(s.url+inTrip+"/calendar"), "data-move")
}

func TestAddEditMoveDeleteUndo(t *testing.T) {
	s := newSite(t)
	b := s.signIn(bob, 0)
	page := s.url + "/groups/2/expenses"

	// add: back on the page it came from, on the day of the expense, without the filter that would hide it
	status, path, body := b.post(page+"?view=transactions&date=2026-12-22&q=nothing", formFor("1,5jt", "  <i>hotel</i>   bali ", "housing", "2026-11-30"))
	expect(t, "add", status, http.StatusOK, body, "Added &lt;i&gt;hotel&lt;/i&gt; bali as Housing", "November 2026", "Rp1.500.000", `id="expense-1"`)
	if path != "/groups/2/transactions" {
		t.Fatalf("landed on %s", path)
	}
	if got := s.dump(); got != "1|2|2|<i>hotel</i> bali|1500000|housing|2026-11-30" {
		t.Fatalf("saved %s", got)
	}

	// edit
	body = b.open(page + "/1/edit?view=transactions&date=2026-11")
	expect(t, "form", status, http.StatusOK, body, `value="1.500.000"`, `" selected>Housing</option>`, `value="2026-11-30"`, `max="2026-12-22"`, "WhatsApp group. Split equally")
	expect(t, "category icon", 200, 200, body, `data-path="`+lookOf(domain.CategoryHousing).Icon+`"`) // not escaped like a link
	status, _, body = b.post(page+"/1?view=transactions&date=2026-11", formFor("1.400.000", "hotel bali", "housing", "2026-11-30"))
	expect(t, "edit", status, http.StatusOK, body, "Changes saved", "Rp1.400.000")

	// saving without a change leaves no trace in history
	b.post(page+"/1", formFor("1.400.000", "hotel bali", "housing", "2026-11-30"))
	if got := s.countEvents(domain.EventActionUpdate); got != 1 {
		t.Fatalf("%d updates in history, want 1", got)
	}

	// move, and undo it with what the notice offers
	status, path, body = b.post(page+"/1/move?view=calendar&date=2026-11-30", url.Values{"date": {"2026-12-05"}})
	expect(t, "move", status, http.StatusOK, body, "Moved to Sat, 5 Dec", "/groups/2/expenses/1/move?", `name="date" value="2026-11-30"`, "December 2026")
	if path != "/groups/2/calendar" {
		t.Fatalf("landed on %s", path)
	}
	b.post(page+"/1/move", url.Values{"date": {"2026-11-30"}})
	if got := s.dump(); got != "1|2|2|hotel bali|1400000|housing|2026-11-30" {
		t.Fatalf("after moving back: %s", got)
	}

	// delete and undo: the same entry again, with its WhatsApp message
	if err := s.transactions.SetMessage(t.Context(), 1, "wa-1"); err != nil {
		t.Fatal(err)
	}
	original, _ := s.transactions.FindByID(t.Context(), 1)
	status, _, body = b.post(page+"/1/delete?view=calendar", nil)
	expect(t, "delete", status, http.StatusOK, body, "Expense deleted", "/groups/2/expenses/1/restore?")
	if got := s.dump(); got != "" {
		t.Fatalf("after delete: %s", got)
	}
	status, _, body = b.post(page+"/1/restore?view=calendar", nil)
	expect(t, "undo", status, http.StatusOK, body, "Expense restored", "November 2026")
	restored, err := s.transactions.FindByMessage(t.Context(), "wa-1")
	if err != nil || restored == nil || restored.ID != 1 || !restored.CreatedAt.Equal(original.CreatedAt) || !restored.TransactionDate.Equal(original.TransactionDate) {
		t.Fatalf("restored %+v, %v; want %+v", restored, err, original)
	}
	status, _, _ = b.post(page+"/1/restore", nil)
	expect(t, "undo twice", status, http.StatusNotFound, "")

	expect(t, "history", http.StatusOK, http.StatusOK, b.open(s.url+"/groups/2/history"),
		"restored", "deleted", "Amount changed from Rp1.500.000 to Rp1.400.000", "Date changed from")

	// the script gets the address to open instead of a page
	status, _, body = b.post(page+"/1/delete", nil, scriptHeader, "fetch")
	expect(t, "script", status, http.StatusNoContent, body)
}

func TestQuickAdd(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)

	// the category is the one last used for the same words
	s.spend(alice, 0, "2026-12-01", "Kopi", 20000, domain.CategoryHobby)
	status, path, body := a.post(s.url+"/personal/expenses/quick?view=calendar", url.Values{"text": {"kopi 25rb"}, "date": {"2026-12-20"}})
	expect(t, "quick add", status, http.StatusOK, body, "Added kopi as Hobby", "Rp25.000")
	if path != "/personal/calendar" {
		t.Fatalf("landed on %s", path)
	}

	// just after midnight in Jakarta it is still the day before in UTC: the expense is on Jakarta's day
	a.post(s.url+"/groups/1/expenses/quick", url.Values{"text": {"nasi goreng 30k"}, "date": {"2026-12-22"}})
	want := "1|1|-|Kopi|20000|hobby|2026-12-01\n2|1|-|kopi|25000|hobby|2026-12-20\n3|1|1|nasi goreng|30000|other|2026-12-22"
	if got := s.dump(); got != want {
		t.Fatalf("saved:\n%s\nwant:\n%s", got, want)
	}

	// "More options" opens the full form with what was typed, and saves nothing
	status, _, body = a.post(s.url+"/groups/1/expenses/quick", url.Values{"text": {"sate 40rb"}, "date": {"2026-12-20"}, "more": {"1"}})
	expect(t, "more options", status, http.StatusOK, body, `value="40.000"`, `value="sate"`, `value="2026-12-20"`)
	if got := s.dump(); got != want {
		t.Fatalf("more options saved something:\n%s", got)
	}

	// what is missing is asked for in the form, with the rest filled in
	status, _, body = a.post(s.url+"/groups/1/expenses/quick", url.Values{"text": {"martabak"}, "date": {"2026-12-20"}})
	expect(t, "no amount", status, http.StatusUnprocessableEntity, body, "Enter an amount", `value="martabak"`, `value="2026-12-20"`)
	status, _, body = a.post(s.url+"/groups/1/expenses/quick", url.Values{"text": {"50rb"}, "date": {"2026-12-20"}})
	expect(t, "no description", status, http.StatusUnprocessableEntity, body, "Say what it was for", `value="50.000"`)
}

func TestExpenseFormErrors(t *testing.T) {
	s := newSite(t)
	id := s.spend(alice, home, "2026-12-20", "dinner", 50000, domain.CategoryFood)
	a := s.signIn(alice, 0)
	before := s.dump()

	for _, tt := range []struct {
		name string
		form url.Values
		want int
		text string
	}{
		{"no amount", formFor("", "x", "food", "2026-12-20"), 422, "Enter an amount"},
		{"zero", formFor("0", "x", "food", "2026-12-20"), 422, "Enter an amount"},
		{"negative", formFor("-5000", "x", "food", "2026-12-20"), 422, "Enter an amount"},
		{"too much", formFor("10000000001", "x", "food", "2026-12-20"), 422, "Enter an amount"},
		{"words", formFor("<b>many</b>", "x", "food", "2026-12-20"), 422, "&lt;b&gt;many&lt;/b&gt;"},
		{"no description", formFor("5000", "   ", "food", "2026-12-20"), 422, "Say what it was for"},
		{"long description", formFor("5000", strings.Repeat("é", 101), "food", "2026-12-20"), 422, "Say what it was for"},
		{"future", formFor("5000", "x", "food", "2026-12-23"), 422, "in the future"},
		{"no date", formFor("5000", "x", "food", ""), 422, "Choose a date"},
		{"typing slip", formFor("5000", "x", "food", "0026-12-20"), 422, "Choose a date"},
		{"unknown category", formFor("5000", "x", "bribes", "2026-12-20"), 400, "Nothing was changed"},
	} {
		for _, path := range []string{"", entryPath(id)} {
			status, _, body := a.post(s.url+"/groups/1/expenses"+path, tt.form)
			expect(t, tt.name+path, status, tt.want, body, tt.text)
		}
	}
	for _, date := range []string{"2026-12-23", "", "nope"} {
		status, _, _ := a.post(s.url+"/groups/1/expenses/1/move", url.Values{"date": {date}})
		expect(t, "move to "+date, status, http.StatusBadRequest, "")
	}
	status, _, _ := a.post(s.url+"/groups/1/expenses/1", formFor("5000", "x", "", "2026-12-20"))
	expect(t, "edit without category", status, http.StatusBadRequest, "")

	if after := s.dump(); after != before {
		t.Fatalf("something changed:\n%s", after)
	}

	// a small or missing amount from WhatsApp stays editable
	free := s.spend(alice, home, "2026-12-19", "donut", 0, domain.CategoryFood)
	status, _, body := a.post(fmt.Sprintf("%s/groups/1/expenses/%d/move", s.url, free), url.Values{"date": {"2026-12-18"}})
	expect(t, "move without amount", status, http.StatusOK, body, "Moved to Fri, 18 Dec")
	status, _, body = a.post(fmt.Sprintf("%s/groups/1/expenses/%d", s.url, free), formFor("500", "donut", "food", "2026-12-18"))
	expect(t, "small amount", status, http.StatusOK, body, "Rp500")

	// a notice about something the reader can't see says nothing
	secret := s.spend(bob, 0, "2026-12-20", "bob-secret", 1000, domain.CategoryGift)
	body = a.open(fmt.Sprintf("%s/groups/1/calendar?done=added&id=%d", s.url, secret))
	expectNone(t, "notice", body, "bob-secret", `class="toast"`)
}

func TestTransactionRowsNameTheCategoryOnlyInTheIcon(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-12-20", "sate", 50000, domain.CategoryFood)
	for _, view := range []string{viewTransactions, viewCalendar} {
		body := s.signIn(bob, 0).open(s.url + spacePath(trip, view))
		expect(t, view, http.StatusOK, http.StatusOK, body, `role="img" aria-label="Food"`, "Alice paid")
		expectNone(t, view, body, "<small>Food", "Food, Alice")
	}
}

func TestDetailsAndDuplicate(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)
	id := s.record(domain.Income, alice, 0, "2026-12-05", "bonus", 1500000, domain.CategorySalary)
	page := fmt.Sprintf("%s/personal/expenses", s.url)
	before := s.dump()

	// my own opens as details, not as a form
	body := a.open(fmt.Sprintf("%s/%d?view=calendar&date=2026-12-05", page, id))
	expect(t, "details", 200, 200, body, `sheet-amount income">Rp1.500.000`, "<dd>Income</dd>", "<dd>Salary</dd>", "Sat, 5 Dec",
		"/personal/expenses/1/edit?", "/personal/expenses/1/delete?", "/personal/expenses/new?", "copy=1", "Duplicate")
	expectNone(t, "details", body, `name="amount"`, "can change this", "Paid by")

	// a duplicate is only filled in: the user adds it
	body = a.open(page + "/new?copy=1&view=calendar&date=2026-12-22")
	expect(t, "duplicate", 200, 200, body, "Add transaction", `value="1.500.000"`, `value="bonus"`, `" selected>Salary</option>`, `value="CR" checked`, `value="2026-12-05"`, `action="/personal/expenses?`)
	expectNone(t, "duplicate", body, "data-edits")
	expect(t, "edit", 200, 200, a.open(page+"/1/edit"), "data-edits", `value="1.500.000"`)
	if after := s.dump(); after != before {
		t.Fatalf("something was saved:\n%s", after)
	}
	status, _, _ := a.get(page + "/new?copy=nope")
	expect(t, "copy of nothing", status, http.StatusNotFound, "")
}

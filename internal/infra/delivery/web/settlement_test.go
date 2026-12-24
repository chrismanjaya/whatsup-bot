package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"whatsupbot/internal/domain"
)

// dumpSettlements lists every settlement, to see whether anything changed.
func (s *site) dumpSettlements() string {
	s.t.Helper()
	rows, err := s.db.Query(`
		SELECT id || '|' || group_id || '|' || from_user_id || '>' || to_user_id || '|' || amount || '|' || substr(settlement_date, 1, 10) || '|' || recorded_by
		FROM settlements ORDER BY id`)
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

func (s *site) pay(groupID, from, to, recordedBy, amount int64, date string) int64 {
	s.t.Helper()
	settlement := &domain.Settlement{GroupID: groupID, FromUserID: from, ToUserID: to, Amount: amount, SettlementDate: parseDay(date), RecordedBy: recordedBy}
	if err := s.settlements.Create(s.t.Context(), []*domain.Settlement{settlement}); err != nil {
		s.t.Fatal(err)
	}
	return settlement.ID
}

func paymentFor(member, received, amount, date string) url.Values {
	return url.Values{"member": {member}, "received": {received}, "amount": {amount}, "date": {date}}
}

func TestSettleUp(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-12-20", "hotel", 300000, domain.CategoryHousing)
	a, b := s.signIn(alice, 0), s.signIn(bob, 0)
	page := s.url + "/groups/2/settlements"

	// the balance opens the form with the person and amount filled in, from either side
	expect(t, "bob's balance", 200, 200, b.open(s.url+"/groups/2/balance"), "You owe Alice", "/groups/2/settlements/new?", "member=1")
	body := b.open(page + "/new?view=balance&member=1")
	expect(t, "bob's form", 200, 200, body, `value="150.000"`, `value="" checked`, `value="1" required checked`, `value="2026-12-22"`)
	expectNone(t, "bob's form", body, `name="member" value="2"`)
	expect(t, "alice's form", 200, 200, a.open(page+"/new?view=balance&member=2&received=1"), `value="150.000"`, `name="received" value="1" checked`)
	expect(t, "form without a member", 200, 200, a.open(page+"/new"), `value="150.000"`, `name="received" value="1" checked`)

	// record a part, then the rest
	status, path, body := b.post(page+"?view=balance", paymentFor("1", "", "100rb", "2026-12-21"))
	expect(t, "part", status, 200, body, "Recorded: You paid Alice Rp100.000", "You owe Alice", "Rp50.000", "Settlements you paid")
	if path != "/groups/2/balance" {
		t.Fatalf("landed on %s", path)
	}
	status, _, body = a.post(page+"?view=balance", paymentFor("2", "1", "50.000", "2026-12-22"))
	expect(t, "rest", status, 200, body, "Everyone is settled up", "Record a payment")
	want := "1|2|2>1|100000|2026-12-21|2\n2|2|2>1|50000|2026-12-22|1"
	if got := s.dumpSettlements(); got != want {
		t.Fatalf("saved:\n%s\nwant:\n%s", got, want)
	}

	// it opens from the lists, and is not spending
	body = b.open(s.url + "/groups/2/transactions")
	expect(t, "list", 200, 200, body, `id="settlement-1"`, "/groups/2/settlements/1?", "Rp300.000</strong> spent, 1 expense")

	// edit: saving without a change leaves no trace in history
	expect(t, "edit form", 200, 200, b.open(page+"/1/edit"), "Edit payment", "You paid Alice", `value="100.000"`, `value="2026-12-21"`)
	b.post(page+"/1", url.Values{"amount": {"100000"}, "date": {"2026-12-21"}})
	if got := s.countEvents(domain.EventActionUpdate); got != 0 {
		t.Fatalf("%d updates in history, want 0", got)
	}
	status, _, body = b.post(page+"/1?view=balance", url.Values{"amount": {"90rb"}, "date": {"2026-12-20"}})
	expect(t, "edit", status, 200, body, "Changes saved", "You owe Alice", "Rp10.000")

	// delete and undo: the same payment again, with its WhatsApp message
	if err := s.settlements.SetMessage(t.Context(), 1, "wa-1"); err != nil {
		t.Fatal(err)
	}
	before := s.dumpSettlements()
	status, _, body = b.post(page+"/1/delete?view=balance", nil)
	expect(t, "delete", status, 200, body, "Payment deleted", "/groups/2/settlements/1/restore?", "Rp100.000")
	status, _, body = b.post(page+"/1/restore?view=transactions", nil)
	expect(t, "undo", status, 200, body, "Payment restored")
	restored, err := s.settlements.FindByMessage(t.Context(), "wa-1")
	if err != nil || restored == nil || restored.ID != 1 || s.dumpSettlements() != before {
		t.Fatalf("restored %+v, %v:\n%s", restored, err, s.dumpSettlements())
	}
	status, _, _ = b.post(page+"/1/restore", nil)
	expect(t, "undo twice", status, http.StatusNotFound, "")

	expect(t, "history", 200, 200, a.open(s.url+"/groups/2/history"), "restored", "Amount changed from Rp100.000 to Rp90.000", "Date changed from")
}

func TestOnlyTheRecorderChangesASettlement(t *testing.T) {
	s := newSite(t)
	// alice was paid by bob, and recorded it: bob is in it but may not change it
	paid := s.pay(trip, bob, alice, alice, 50000, "2026-12-20")
	deleted := s.pay(trip, bob, alice, alice, 60000, "2026-12-20")
	if err := s.settlements.Delete(t.Context(), deleted); err != nil {
		t.Fatal(err)
	}
	a, b, c, visitor := s.signIn(alice, 0), s.signIn(bob, 0), s.signIn(carol, 0), newBrowser(t)
	before := s.dumpSettlements()

	for _, tt := range []struct {
		name  string
		who   *browser
		space string
		id    int64
		want  int
	}{
		{"the other side", b, "/groups/2", paid, http.StatusForbidden},
		{"someone outside the group", c, "/groups/2", paid, http.StatusNotFound},
		{"signed out", visitor, "/groups/2", paid, http.StatusUnauthorized},
		{"through another group", a, "/groups/1", paid, http.StatusNotFound},
		{"through personal", a, "/personal", paid, http.StatusNotFound},
		{"unknown", a, "/groups/2", 999, http.StatusNotFound},
	} {
		for _, action := range []string{"", "/delete"} {
			status, _, _ := tt.who.post(fmt.Sprintf("%s%s/settlements/%d%s", s.url, tt.space, tt.id, action), paymentFor("1", "", "1000", "2026-12-01"))
			expect(t, tt.name+action, status, tt.want, "")
		}
		status, _, _ := tt.who.get(fmt.Sprintf("%s%s/settlements/%d/edit", s.url, tt.space, tt.id))
		expect(t, tt.name+" editing", status, tt.want, "")
		if tt.want != http.StatusForbidden {
			status, _, _ := tt.who.get(fmt.Sprintf("%s%s/settlements/%d", s.url, tt.space, tt.id))
			expect(t, tt.name+" reading", status, tt.want, "")
		}
		if tt.id == paid {
			status, _, _ := tt.who.post(fmt.Sprintf("%s%s/settlements/%d/restore", s.url, tt.space, deleted), nil)
			expect(t, tt.name+" restoring", status, tt.want, "")
		}
	}

	// nor can someone add to a group they are not in, or from another website
	form := paymentFor("1", "", "1000", "2026-12-20")
	status, _, _ := c.post(s.url+"/groups/2/settlements", form)
	expect(t, "add outside", status, http.StatusNotFound, "")
	status, _, _ = b.post(s.url+"/groups/2/settlements", form, "Origin", "https://evil.example", "Sec-Fetch-Site", "cross-site")
	expect(t, "add from another website", status, http.StatusForbidden, "")

	if after := s.dumpSettlements(); after != before {
		t.Fatalf("something changed:\n%s", after)
	}

	// the other side can look, without a form
	body := b.open(fmt.Sprintf("%s/groups/2/settlements/%d", s.url, paid))
	expect(t, "details", 200, 200, body, "You paid Alice", "Rp50.000", "Only Alice can change")
	expectNone(t, "details", body, `name="amount"`, "/delete", "/edit")
	body = s.signIn(alice, 0).open(fmt.Sprintf("%s/groups/2/settlements/%d", s.url, paid))
	expect(t, "own details", 200, 200, body, "Rp50.000", "/delete?", "/edit?")
	expectNone(t, "own details", body, `name="amount"`, "Only")
	expectNone(t, "notice", b.open(fmt.Sprintf("%s/groups/2/balance?done=paid&id=%d", s.url, paid)), `class="toast"`)
}

func TestSettlementFormErrors(t *testing.T) {
	s := newSite(t)
	if _, err := s.db.Exec(`UPDATE groups SET balance_since = '2026-12-01' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	id := s.pay(trip, bob, alice, bob, 50000, "2026-12-20")
	b := s.signIn(bob, 0)
	before := s.dumpSettlements()

	for _, tt := range []struct {
		name  string
		form  url.Values
		text  string
		isNew bool // the field is only in the form for a new one
	}{
		{"no amount", paymentFor("1", "", "", "2026-12-20"), "Enter an amount", false},
		{"zero", paymentFor("1", "", "0", "2026-12-20"), "Enter an amount", false},
		{"too much", paymentFor("1", "", "10000000001", "2026-12-20"), "Enter an amount", false},
		{"words", paymentFor("1", "", "<b>many</b>", "2026-12-20"), "&lt;b&gt;many&lt;/b&gt;", false},
		{"future", paymentFor("1", "", "5000", "2026-12-23"), "in the future", false},
		{"no date", paymentFor("1", "", "5000", ""), "Choose a date", false},
		{"before the balance", paymentFor("1", "", "5000", "2026-11-30"), "The balance starts on 1 December 2026", false},
		{"nobody", paymentFor("", "", "5000", "2026-12-20"), "Choose who", true},
		{"oneself", paymentFor("2", "", "5000", "2026-12-20"), "Choose who", true},
		{"someone outside the group", paymentFor("3", "", "5000", "2026-12-20"), "Choose who", true},
	} {
		status, _, body := b.post(s.url+"/groups/2/settlements", tt.form)
		expect(t, tt.name, status, 422, body, tt.text)
		expectNone(t, tt.name, body, "Carol")
		if !tt.isNew {
			status, _, body = b.post(s.url+"/groups/2/settlements"+entryPath(id), tt.form)
			expect(t, tt.name+" editing", status, 422, body, tt.text)
		}
	}
	if after := s.dumpSettlements(); after != before {
		t.Fatalf("something changed:\n%s", after)
	}

	// alone in a group there is nobody to settle with
	a := s.signIn(alice, 0)
	status, _, _ := a.get(s.url + "/groups/1/settlements/new")
	expect(t, "alone", status, http.StatusNotFound, "")
	expectNone(t, "alone", a.open(s.url+"/groups/1/balance"), "Record a payment")
}

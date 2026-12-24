package web

import (
	"net/http"
	"net/url"
	"testing"

	"whatsupbot/internal/domain"
)

func (s *site) typeOf(id int64) domain.TransactionType {
	s.t.Helper()
	transaction, err := s.transactions.FindByID(s.t.Context(), id)
	if err != nil || transaction == nil {
		s.t.Fatalf("find %d: %+v, %v", id, transaction, err)
	}
	return transaction.Type
}

func TestIncomeInPersonal(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)
	page := s.url + "/personal/expenses"
	s.spend(alice, 0, "2026-12-20", "kopi", 25000, domain.CategoryFood)

	// add in one line; the category of an earlier expense with the same words doesn't count
	s.spend(alice, 0, "2026-11-20", "gaji", 1000, domain.CategoryHobby)
	status, _, body := a.post(page+"/quick?view=calendar", url.Values{"text": {"gaji 10jt"}, "date": {"2026-12-20"}})
	expect(t, "quick income", status, http.StatusOK, body, "Added gaji as Other",
		`<span class="entry-amount income">Rp10.000.000`, `<span class="entry-amount expense">Rp25.000`,
		// it isn't spending
		"<strong>Rp25.000</strong>", "Rp10.000.000 received", "1 expense, Rp25.000, income Rp10.000.000")
	if got := s.typeOf(3); got != domain.Income {
		t.Fatalf("saved as %s", got)
	}
	expect(t, "month", 200, 200, a.open(s.url+"/personal/transactions?date=2026-12"),
		`<strong>Rp25.000</strong> spent, 1 expense, <b class="income">Rp10.000.000</b> received`, `id="expense-3"`)

	// the form shows the type, and changes it
	expect(t, "form", 200, 200, a.open(page+"/3"), `value="CR" checked`, "Edit transaction")
	form := formFor("10.000.000", "gaji", "salary", "2026-12-20")
	form.Set("type", "DB")
	a.post(page+"/3", form)
	if got := s.typeOf(3); got != domain.Expense {
		t.Fatalf("changed to %s", got)
	}
	form.Set("type", "CR")
	a.post(page+"/3", form)
	expect(t, "history", 200, 200, a.open(s.url+"/personal/history"), "Type changed from Income to Expense", "Type changed from Expense to Income", "Income Rp10.000.000")

	// a wrong field keeps the chosen type
	form.Set("amount", "")
	status, _, body = a.post(page, form)
	expect(t, "error", status, http.StatusUnprocessableEntity, body, `value="CR" checked`)

	// move, delete and undo keep it an income
	a.post(page+"/3/move", url.Values{"date": {"2026-12-19"}})
	status, _, body = a.post(page+"/3/delete", nil)
	expect(t, "delete", status, http.StatusOK, body, "Transaction deleted")
	status, _, _ = a.post(page+"/3/restore", nil)
	expect(t, "restore", status, http.StatusOK, "")
	if got := s.typeOf(3); got != domain.Income {
		t.Fatalf("restored as %s", got)
	}

	form = formFor("5000", "x", "food", "2026-12-20")
	form.Set("type", "nope")
	status, _, _ = a.post(page, form)
	expect(t, "unknown type", status, http.StatusBadRequest, "")
}

func TestGroupsOnlyTakeExpenses(t *testing.T) {
	s := newSite(t)
	b := s.signIn(bob, 0)
	page := s.url + "/groups/2/expenses"
	id := s.spend(bob, trip, "2026-12-20", "taxi", 60000, domain.CategoryTransport)
	before := s.dump()

	expectNone(t, "form", b.open(page+"/new"), `name="type"`)
	expect(t, "form", 200, 200, b.open(page+"/new"), "Add expense")

	form := formFor("5000", "x", "food", "2026-12-20")
	form.Set("type", "CR")
	for _, path := range []string{"", entryPath(id)} {
		status, _, _ := b.post(page+path, form)
		expect(t, "income in a group"+path, status, http.StatusBadRequest, "")
	}
	if after := s.dump(); after != before {
		t.Fatalf("something changed:\n%s", after)
	}

	// paying a helper from the group is an expense
	b.post(page+"/quick", url.Values{"text": {"gaji pembantu 2jt"}, "date": {"2026-12-20"}})
	if got := s.typeOf(id + 1); got != domain.Expense {
		t.Fatalf("saved as %s", got)
	}
}

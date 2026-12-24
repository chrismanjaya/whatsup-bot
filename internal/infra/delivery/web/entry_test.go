package web

import (
	"net/http"
	"testing"

	"whatsupbot/internal/domain"
)

func TestAmountTone(t *testing.T) {
	if got := amountToneOf(domain.Expense); got != amountExpense {
		t.Errorf("expense = %q", got)
	}
	if got := amountToneOf(domain.Income); got != amountIncome {
		t.Errorf("income = %q", got)
	}
}

func TestAmountsShowTheirTone(t *testing.T) {
	s := newSite(t)
	id := s.spend(alice, trip, "2026-12-20", "taxi", 60000, domain.CategoryTransport)
	s.settle(trip, bob, alice, "2026-12-20", 35000)
	b := s.signIn(bob, 0)

	for _, view := range []string{viewCalendar, viewTransactions} {
		body := b.open(s.url + spacePath(trip, view))
		expect(t, view, http.StatusOK, http.StatusOK, body,
			`<span class="entry-amount expense">Rp60.000`,
			`<span class="entry-amount">Rp35.000`, // a settlement is neither
		)
	}

	// the details of someone else's expense
	body := b.open(s.url + "/groups/2/expenses" + entryPath(id))
	expect(t, "details", http.StatusOK, http.StatusOK, body, `<p class="sheet-amount expense">Rp60.000`)
}

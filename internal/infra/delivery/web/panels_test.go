package web

import (
	"net/http"
	"strings"
	"testing"

	"whatsupbot/internal/domain"
)

func TestHiddenPanels(t *testing.T) {
	s := newSite(t)
	a := s.signIn(alice, 0)
	open := func(path, cookie string) string {
		req, _ := http.NewRequest(http.MethodGet, s.url+path, nil)
		req.Header.Set("Cookie", "panels="+cookie)
		status, _, body := a.do(req)
		expect(t, path, status, http.StatusOK, body)
		return body
	}

	for cookie, want := range map[string]string{
		"":                   `class=""`,
		"no-side":            `class="no-side "`,
		"no-days":            `class="no-days"`,
		"no-side.no-days":    `class="no-side no-days"`,
		`x.is-loading.no-si`: `class=""`, // only known names reach the page
	} {
		expect(t, cookie, 200, 200, open("/groups/1/calendar", cookie), `<html lang="en" `+want+">")
	}

	// only the calendar has a panel of the selected day, and a date picker below the month
	expect(t, "calendar", 200, 200, open("/groups/1/calendar", ""), `data-panel="no-days"`, "month-menu")
	body := open("/groups/1/transactions", "")
	expect(t, "transactions", 200, 200, body, `data-panel="no-side"`)
	expectNone(t, "transactions", body, `data-panel="no-days"`, "month-menu")
}

func TestOthersExpensesAreLighter(t *testing.T) {
	s := newSite(t)
	s.spend(alice, trip, "2026-12-20", "hotel", 40000, domain.CategoryHousing)
	s.spend(bob, trip, "2026-12-20", "taxi", 30000, domain.CategoryTransport)
	s.spend(alice, 0, "2026-12-20", "kopi", 25000, domain.CategoryFood)
	a := s.signIn(alice, 0)

	body := a.open(s.url + "/groups/2/calendar?date=2026-12-20")
	expect(t, "calendar", 200, 200, body, `chip tone-housing" title="hotel`, `chip tone-transport is-others" title="taxi`)
	body = s.signIn(bob, 0).open(s.url + "/groups/2/calendar?date=2026-12-20")
	expect(t, "bob's calendar", 200, 200, body, `chip tone-housing is-others" title="hotel`, `chip tone-transport" title="taxi`)

	if body := a.open(s.url + "/groups/2/transactions?date=2026-12"); strings.Count(body, " is-others") != 1 || strings.Count(body, " is-mine") != 1 {
		t.Fatal("the list doesn't tell the two apart")
	}
	expectNone(t, "personal", a.open(s.url+"/personal/calendar?date=2026-12-20"), "is-others")
}

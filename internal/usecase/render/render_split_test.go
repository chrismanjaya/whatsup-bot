package render

import (
	"testing"
	"time"
	"whatsupbot/internal/domain"
	settlementuc "whatsupbot/internal/usecase/settlement"
)

func TestRenderSplit(t *testing.T) {
	chris, cookie, dan := &domain.User{Name: "chris"}, &domain.User{Name: "cookie"}, &domain.User{Name: "dan"}
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	got := RenderSplit(&settlementuc.SplitResult{
		MonthExpenses: []settlementuc.MemberExpense{{User: chris}, {User: cookie, Amount: 50000}, {User: dan, Amount: 25000}},
		MonthTotal:    75000,
		Balance: &settlementuc.Balance{
			Since:     &since,
			Members:   []settlementuc.MemberBalance{{User: chris, Amount: -25000}, {User: cookie, Amount: 25000}, {User: dan}},
			Transfers: []settlementuc.Transfer{{From: chris, To: cookie, Amount: 25000}},
		},
	})

	want := "*This month's expenses*\n" +
		"* chris: IDR0\n" +
		"* cookie: IDR50,000\n" +
		"* dan: IDR25,000\n" +
		"\n" +
		"Total: *IDR75,000*\n" +
		"\n" +
		"*Balance* _(since 1 Dec 2026)_\n" +
		"* chris has to pay *IDR25,000*\n" +
		"* cookie gets back *IDR25,000*\n" +
		"* dan is settled up\n" +
		"\n" +
		"*Who pays whom*\n" +
		"* chris → cookie: *IDR25,000*"

	if len(got) != 1 || got[0].Text != want {
		t.Fatalf("got:\n%+v\n\nwant:\n%s", got, want)
	}
}

func TestRenderBalanceAllSettled(t *testing.T) {
	got := RenderBalance(&settlementuc.Balance{Members: []settlementuc.MemberBalance{{User: &domain.User{Name: "a"}}}})

	want := "*Balance*\n* a is settled up\n\n*Who pays whom*\n_Everyone is settled up_ ✅"
	if len(got) != 1 || got[0].Text != want {
		t.Fatalf("got:\n%+v\n\nwant:\n%s", got, want)
	}
}

func TestRenderSettlement(t *testing.T) {
	from, to := &domain.User{Name: "chris"}, &domain.User{Name: "cookie"}
	settlement := &domain.Settlement{ID: 7, Amount: 25000, SettlementDate: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)}

	got := RenderSettlements(
		[]settlementuc.SettlementDetail{{Settlement: settlement, From: from, To: to}},
		&settlementuc.Balance{Members: []settlementuc.MemberBalance{{User: from}}},
	)

	want := "*SETTLEMENT*\n" +
		"- From: *chris*\n" +
		"- To: *cookie*\n" +
		"- Amount: *IDR25,000*\n" +
		"- Date: *23 Dec 2026*\n" +
		"\n" +
		"*Balance*\n* chris is settled up\n\n*Who pays whom*\n_Everyone is settled up_ ✅\n" +
		"\n" +
		"_*Reply to this message with a new amount, or delete_"
	if len(got) != 1 || got[0].Text != want || got[0].Metadata.Settlement != settlement {
		t.Fatalf("got:\n%+v\n\nwant:\n%s", got, want)
	}
}

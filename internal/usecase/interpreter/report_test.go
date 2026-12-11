package interpreter

import (
	"context"
	"errors"
	"testing"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	transactionuc "whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

func jakartaDay(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, util.Jakarta)
}

func reportParsed(start, end string, transactionType domain.TransactionType) *domain.ParsedMessage {
	return &domain.ParsedMessage{
		Valid: true,
		ReportMessage: &domain.ParsedReportMessage{
			StartDate:  start,
			EndDate:    end,
			DateLayout: "2006-01-02",
			Type:       transactionType,
		},
	}
}

func TestParseSummary(t *testing.T) {
	ctx := context.Background()

	got, err := New(&fakeParser{summary: reportParsed("2026-10-01", "2026-10-28", domain.Expense)}).ParseSummary(ctx, "rekap pengeluaran bulan ini")
	if err != nil || got.Type != domain.Expense || !got.Period.Start.Equal(jakartaDay(2026, 10, 1)) || !got.Period.End.Equal(jakartaDay(2026, 10, 28)) {
		t.Fatalf("got %+v, err %v", got, err)
	}

	// reversed dates are swapped
	got, err = New(&fakeParser{summary: reportParsed("2026-10-28", "2026-10-01", "")}).ParseSummary(ctx, "summary")
	if err != nil || !got.Period.Start.Before(got.Period.End) {
		t.Fatalf("reversed period not swapped: %+v, err %v", got, err)
	}

	notSummary := reportParsed("2026-10-01", "2026-10-28", "")
	notSummary.Valid = false
	if _, err := New(&fakeParser{summary: notSummary}).ParseSummary(ctx, "bayar laporan pajak 50k"); !errors.Is(err, constant.ErrInvalidRequest) {
		t.Fatalf("not a summary: err = %v, want ErrInvalidRequest", err)
	}

	if _, err := New(&fakeParser{summary: reportParsed("someday", "2026-10-28", "")}).ParseSummary(ctx, "summary"); !errors.Is(err, constant.ErrUnclearReportPeriod) {
		t.Fatalf("bad date: err = %v, want ErrUnclearReportPeriod", err)
	}

	if _, err := New(&fakeParser{err: errors.New("boom")}).ParseSummary(ctx, "summary"); !errors.Is(err, constant.ErrInternal) {
		t.Fatalf("parser failure: err = %v, want ErrInternal", err)
	}
}

func TestParseDetailStartsAtFirstPage(t *testing.T) {
	got, err := New(&fakeParser{detail: reportParsed("2026-10-27", "2026-10-27", "")}).ParseDetail(context.Background(), "transaksi kemarin")
	if err != nil || got.Page != 1 || !got.Period.Start.Equal(jakartaDay(2026, 10, 27)) {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestParseDetailPage(t *testing.T) {
	quoted := "*PAGE 2/5*\n- Period: *01/10/26 – 28/10/26*\n- Showing: *11-20 of 45*"

	tests := []struct {
		reply string
		want  int
	}{
		{reply: "next", want: 3},
		{reply: "lanjut", want: 3},
		{reply: "prev", want: 1},
		{reply: "4", want: 4},
		{reply: "page 5 please", want: 5},
		{reply: "hmm", want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.reply, func(t *testing.T) {
			got, err := New(&fakeParser{}).ParseDetailPage(tt.reply, quoted)
			if err != nil || got.Page != tt.want {
				t.Fatalf("got %+v, err %v; want page %d", got, err, tt.want)
			}
			if !got.Period.Start.Equal(jakartaDay(2026, 10, 1)) || !got.Period.End.Equal(jakartaDay(2026, 10, 28)) {
				t.Fatalf("period = %+v, want 1-28 Oct 2026", got.Period)
			}
		})
	}

	if _, err := New(&fakeParser{}).ParseDetailPage("next", "not a page"); !errors.Is(err, constant.ErrInvalidRequest) {
		t.Fatalf("non page quote: err = %v, want ErrInvalidRequest", err)
	}
}

func TestParseAmend(t *testing.T) {
	ctx := context.Background()
	target := &domain.Transaction{ID: 7}

	update := &domain.ParsedMessage{Valid: true, TransactionMessage: &domain.ParsedTransactionMessage{
		Action:      domain.TRANSACTION_ACTION_UPDATE,
		Type:        "XX", // invalid: stays unchanged
		Amount:      30000,
		Category:    "transport",
		Description: "taxi",
		Date:        "2026-10-27",
		DateLayout:  "2006-01-02",
	}}
	action, change, err := New(&fakeParser{amend: update}).ParseAmend(ctx, "jadi taxi 30k kemarin", target)
	if err != nil || action != transactionuc.AmendActionUpdate {
		t.Fatalf("action %v, err %v; want update", action, err)
	}
	if change.Type != "" || change.Amount != 30000 || change.Category != domain.CategoryTransport || change.Description != "taxi" || change.Date == nil || !change.Date.Equal(jakartaDay(2026, 10, 27)) {
		t.Fatalf("change = %+v", change)
	}

	del := &domain.ParsedMessage{Valid: true, TransactionMessage: &domain.ParsedTransactionMessage{Action: domain.TRANSACTION_ACTION_DELETE}}
	if action, _, err := New(&fakeParser{amend: del}).ParseAmend(ctx, "hapus", target); err != nil || action != transactionuc.AmendActionDelete {
		t.Fatalf("delete: action %v, err %v", action, err)
	}

	invalid := &domain.ParsedMessage{Valid: false}
	if _, _, err := New(&fakeParser{amend: invalid}).ParseAmend(ctx, "???", target); !errors.Is(err, constant.ErrInvalidRequest) {
		t.Fatalf("invalid: err = %v, want ErrInvalidRequest", err)
	}
}

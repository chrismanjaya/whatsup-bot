package web

import (
	"time"

	"whatsupbot/internal/domain"
)

type monthData struct {
	Name       string
	Total      string
	Count      string
	Income     string // received; empty when there is none
	Entries    []entry
	EmptyText  string
	ClearURL   string // empty when no filter is on
	OlderURL   string // the newest earlier month with an entry; empty when there is none
	OlderLabel string
	IsPersonal bool
}

func newMonthData(entries []entry, previousDay *time.Time, s state) monthData {
	total, count := sumExpenses(entries)
	data := monthData{
		Name:       monthLabel(s.Date),
		Total:      rupiah(total),
		Count:      plural(count, "expense"),
		Entries:    entries,
		EmptyText:  "No " + s.noun() + "s this month.",
		IsPersonal: s.GroupID == 0,
	}
	if income := sumIncome(entries); income > 0 {
		data.Income = rupiah(income)
	}
	if s.filterCount() > 0 {
		data.EmptyText = "Nothing matches the filter this month."
		data.ClearURL = s.withoutFilter().url()
	}
	if previousDay != nil {
		older := s.withDay(startOfDay(*previousDay)).withMonth(0)
		data.OlderURL = older.url()
		data.OlderLabel = "Show " + monthLabel(older.Date)
	}
	return data
}

// periodOf covers the month of date.
func periodOf(date time.Time) domain.TransactionPeriod {
	first := startOfMonth(date)
	return domain.TransactionPeriod{Start: first, End: first.AddDate(0, 1, -1)}
}

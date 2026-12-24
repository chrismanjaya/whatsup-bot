package web

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"whatsupbot/internal/domain"
	settlementuc "whatsupbot/internal/usecase/settlement"
)

const (
	daysInWeek = 7

	// a cell has room for this many lines; the last one says how many more there are
	maxChips = 4
	maxDots  = 3
)

type (
	calendarData struct {
		Summary summaryData
		Quick   quickData
		LastDay string // yyyy-mm-dd: an entry can't be moved past it
		Cells   []cellData
		Days    []dayData // every day of the month; only the selected one shows
	}

	// summaryData is the number above the selected day: the balance, or what was spent in the personal space.
	summaryData struct {
		Label  string
		Amount string
		Tone   string // "owe", "gain" or empty
		Income string // what was received; empty when nothing was
	}

	// quickData is the field that adds an expense to the selected day in one line.
	quickData struct {
		Action   string
		Date     string
		IsHidden bool // the selected day is in the future
	}

	cellData struct {
		dateLink
		Label string
		Title string // for screen readers
		Chips []entry
		More  int
		Dots  []entry

		HasSettlement bool // the day is outlined
	}

	// dateLink is a day in the big or the small calendar.
	dateLink struct {
		ID         string // yyyy-mm-dd
		Name       string // "Sat, 5 Dec"
		Number     int
		URL        string
		IsToday    bool
		IsSelected bool
		IsOutside  bool // belongs to the month before or after
		IsWeekend  bool
	}

	dayData struct {
		ID         string
		Title      string
		Total      string
		Income     string // empty when there is none
		Entries    []entry
		EmptyText  string
		IsSelected bool
		IsFuture   bool
	}

	miniData struct {
		Title       string
		PreviousURL string
		NextURL     string
		Days        []dateLink
	}
)

// gridOf returns the first and last day of the weeks that hold the month. Weeks start on Sunday.
func gridOf(date time.Time) domain.TransactionPeriod {
	first := startOfMonth(date)
	last := first.AddDate(0, 1, -1)
	return domain.TransactionPeriod{
		Start: first.AddDate(0, 0, -int(first.Weekday())),
		End:   last.AddDate(0, 0, int(time.Saturday-last.Weekday())),
	}
}

func newDateLinks(s state, today time.Time) []dateLink {
	grid := gridOf(s.Date)
	links := make([]dateLink, 0, 6*daysInWeek)
	for day := grid.Start; !day.After(grid.End); day = day.AddDate(0, 0, 1) {
		links = append(links, dateLink{
			ID:         isoDay(day),
			Name:       dateLabel(day, today),
			Number:     day.Day(),
			URL:        s.withDay(day).url(),
			IsToday:    isoDay(day) == isoDay(today),
			IsSelected: s.HasDay && day.Equal(s.Date),
			IsOutside:  day.Month() != s.Date.Month(),
			IsWeekend:  isWeekend(day),
		})
	}
	return links
}

// newMiniData is the small calendar in the sidebar. Its days open the calendar.
func newMiniData(s state, today time.Time) miniData {
	return miniData{
		Title:       monthLabel(s.Date),
		PreviousURL: s.withMonth(-1).url(),
		NextURL:     s.withMonth(1).url(),
		Days:        newDateLinks(s.withView(viewCalendar), today),
	}
}

func newCalendarData(entries []entry, s state, today time.Time, summary summaryData) calendarData {
	byDay := make(map[string][]entry)
	for _, e := range entries {
		byDay[e.Day] = append(byDay[e.Day], e)
	}

	data := calendarData{
		Summary: summary,
		Quick:   quickData{Action: s.expenseURL("/quick"), Date: isoDay(s.Date), IsHidden: isoDay(s.Date) > isoDay(today)},
		LastDay: isoDay(today),
	}
	for _, link := range newDateLinks(s, today) {
		day, _ := time.Parse(time.DateOnly, link.ID)
		data.Cells = append(data.Cells, newCellData(link, day, byDay[link.ID], today))
		if !link.IsOutside {
			data.Days = append(data.Days, newDayData(link, day, byDay[link.ID], s, today))
		}
	}
	return data
}

func newCellData(link dateLink, day time.Time, entries []entry, today time.Time) cellData {
	cell := cellData{dateLink: link, Label: fmt.Sprint(link.Number), Title: link.Name}
	if link.Number == 1 {
		cell.Label = day.Format("Jan 2")
	}
	if link.IsToday {
		cell.Title += ", today"
	}
	if len(entries) == 0 {
		return cell
	}

	if total, count := sumExpenses(entries); count > 0 {
		cell.Title += ", " + plural(count, "expense") + ", " + rupiah(total)
	}
	if income := sumIncome(entries); income > 0 {
		cell.Title += ", income " + rupiah(income)
	}
	if settlements := countSettlements(entries); settlements > 0 {
		cell.Title += ", " + plural(settlements, "settlement")
		cell.HasSettlement = true
		// first, so a busy day doesn't leave them out
		entries = slices.Clone(entries)
		slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(settlementOrder(a), settlementOrder(b)) })
	}

	cell.Chips = entries
	if len(entries) > maxChips {
		cell.Chips = entries[:maxChips-1]
		cell.More = len(entries) - len(cell.Chips)
	}
	cell.Dots = entries[:min(len(entries), maxDots)]
	return cell
}

func settlementOrder(e entry) int {
	if e.IsSettlement() {
		return 0
	}
	return 1
}

func countSettlements(entries []entry) int {
	var count int
	for _, e := range entries {
		if e.IsSettlement() {
			count++
		}
	}
	return count
}

func newDayData(link dateLink, day time.Time, entries []entry, s state, today time.Time) dayData {
	data := dayData{
		ID:         link.ID,
		Title:      dayLabel(day, today),
		Entries:    entries,
		IsSelected: link.IsSelected,
		IsFuture:   link.ID > isoDay(today),
	}
	if total, count := sumExpenses(entries); count > 0 {
		data.Total = rupiah(total)
	}
	if income := sumIncome(entries); income > 0 {
		data.Income = rupiah(income)
	}

	switch {
	case data.IsFuture:
		data.EmptyText = "This day is in the future."
	case s.filterCount() > 0:
		data.EmptyText = "Nothing matches the filter."
	default:
		data.EmptyText = "No " + s.noun() + "s."
	}
	return data
}

// selectDay picks a day when the address names only a month: today, or the newest day with an entry.
func (s state) selectDay(monthEntries []entry, today time.Time) state {
	if s.HasDay {
		return s
	}
	if startOfMonth(today).Equal(startOfMonth(s.Date)) {
		return s.withDay(startOfDay(today))
	}
	if len(monthEntries) > 0 {
		return s.withDay(time.Date(s.Date.Year(), s.Date.Month(), monthEntries[0].DayNumber, 0, 0, 0, 0, s.Date.Location()))
	}
	return s.withDay(startOfMonth(s.Date))
}

func newBalanceSummary(balance *settlementuc.Balance, reader *domain.User) summaryData {
	amount := findMember(balance, reader).Amount
	switch {
	case amount < 0:
		return summaryData{Label: "You owe", Amount: rupiah(-amount), Tone: toneOwe}
	case amount > 0:
		return summaryData{Label: "You are owed", Amount: rupiah(amount), Tone: toneGain}
	default:
		return summaryData{Label: "Your balance", Amount: "Settled up"}
	}
}

package web

import (
	"cmp"
	"slices"
	"time"

	"whatsupbot/internal/domain"
	settlementuc "whatsupbot/internal/usecase/settlement"
	spaceuc "whatsupbot/internal/usecase/space"
)

const (
	toneOwe  = "owe"
	toneGain = "gain"

	// the smallest visible bar, in percent
	minBar = 2
)

type (
	balanceData struct {
		Transfers []transferData // empty when everyone is settled up
		RecordURL string         // records any other payment; empty when the reader is alone, or has a transfer to settle
		Note      string
		Lines     []balanceLine // how the reader's balance adds up

		MonthName  string
		MonthTotal string
		Comparison string
		Payers     []payerData
		Share      string // the reader's part of the month
		Categories []categoryBar
	}

	// personalBalanceData is what came in and went out of the personal space in one month.
	personalBalanceData struct {
		MonthName  string
		Balance    string
		Tone       string // colour class; empty when it is zero
		Received   string
		Spent      string
		Total      string // spent, without a sign
		Comparison string
		Expenses   []categoryBar
		Income     []categoryBar
	}

	transferData struct {
		Text      string
		Amount    string
		Tone      string
		SettleURL string // empty when the reader has no part in it
	}

	balanceLine struct {
		Label   string
		Value   string
		IsTotal bool
	}

	payerData struct {
		personData
		Amount string
		Start  float64 // percent of the bar
		Width  float64
	}

	categoryBar struct {
		look
		Amount string
		Width  float64 // percent of the largest
	}
)

// newBalanceData shows the running balance next to the month in s. entries covers that month and the one before.
func newBalanceData(balance *settlementuc.Balance, result *spaceuc.EntriesResult, reader *domain.User, s state, today time.Time) balanceData {
	p := people{reader: reader, members: result.Members}
	data := balanceData{
		Note:      "Unpaid amounts carry over from month to month.",
		Lines:     newBalanceLines(findMember(balance, reader)),
		MonthName: s.Date.Format("January"),
	}
	if balance.Since != nil {
		data.Note = "Counts everything from " + dateLabel(*balance.Since, today) + ". " + data.Note
	}
	for _, transfer := range balance.Transfers {
		data.Transfers = append(data.Transfers, newTransferData(transfer, p, s))
	}
	hasOwn := slices.ContainsFunc(data.Transfers, func(t transferData) bool { return t.SettleURL != "" })
	if !hasOwn && len(balance.Members) > 1 {
		data.RecordURL = s.settlementURL("/new")
	}

	entries := newEntries(result, reader, s.withoutFilter())
	month := entriesOf(entries, s.Date)
	total, _ := sumExpenses(month)
	previousMonth := startOfMonth(s.Date).AddDate(0, -1, 0)
	previous, _ := sumExpenses(entriesOf(entries, previousMonth))
	data.MonthTotal = rupiah(total)
	data.Comparison = compareMonths(total, previous, previousMonth.Format("January"))
	data.Payers = newPayers(month, total, p)
	data.Categories = newCategoryBars(month, func(e entry) bool { return e.IsExpense })

	var share int64
	for _, expense := range result.Expenses {
		if expense.TransactionDate.In(s.Date.Location()).Format(monthLayout) == s.Date.Format(monthLayout) {
			share += expense.Share
		}
	}
	data.Share = rupiah(share)
	return data
}

// newPersonalBalanceData sums up the month in s. result covers that month and the one before.
func newPersonalBalanceData(result *spaceuc.EntriesResult, reader *domain.User, s state) personalBalanceData {
	entries := newEntries(result, reader, s.withoutFilter())
	month := entriesOf(entries, s.Date)
	spent, _ := sumExpenses(month)
	received := sumIncome(month)
	previousMonth := startOfMonth(s.Date).AddDate(0, -1, 0)
	previous, _ := sumExpenses(entriesOf(entries, previousMonth))

	data := personalBalanceData{
		MonthName:  s.Date.Format("January"),
		Balance:    rupiah(received - spent),
		Received:   rupiah(received),
		Spent:      negative(spent),
		Total:      rupiah(spent),
		Comparison: compareMonths(spent, previous, previousMonth.Format("January")),
		Expenses:   newCategoryBars(month, func(e entry) bool { return e.IsExpense }),
		Income:     newCategoryBars(month, func(e entry) bool { return e.IsIncome }),
	}
	switch {
	case received > spent:
		data.Tone = amountIncome
	case received < spent:
		data.Balance, data.Tone = negative(spent-received), amountExpense
	}
	return data
}

func newTransferData(transfer settlementuc.Transfer, p people, s state) transferData {
	data := transferData{Amount: rupiah(transfer.Amount), SettleURL: s.settleURL(transfer, p.reader)}
	switch p.reader.ID {
	case transfer.From.ID:
		data.Text, data.Tone = "You owe "+transfer.To.Name, toneOwe
	case transfer.To.ID:
		data.Text, data.Tone = transfer.From.Name+" owes you", toneGain
	default:
		data.Text = transfer.From.Name + " owes " + transfer.To.Name
	}
	return data
}

func newBalanceLines(member settlementuc.MemberBalance) []balanceLine {
	lines := []balanceLine{
		{Label: "You paid for the group", Value: rupiah(member.Paid)},
		{Label: "Your share", Value: negative(member.Share)},
	}
	if member.SettlementsPaid > 0 {
		lines = append(lines, balanceLine{Label: "Settlements you paid", Value: rupiah(member.SettlementsPaid)})
	}
	if member.SettlementsReceived > 0 {
		lines = append(lines, balanceLine{Label: "Settlements you received", Value: negative(member.SettlementsReceived)})
	}

	total := balanceLine{Label: "Settled up", Value: rupiah(0), IsTotal: true}
	if member.Amount < 0 {
		total.Label, total.Value = "You owe", rupiah(-member.Amount)
	} else if member.Amount > 0 {
		total.Label, total.Value = "You are owed", rupiah(member.Amount)
	}
	return append(lines, total)
}

func negative(amount int64) string {
	if amount == 0 {
		return rupiah(0)
	}
	return minus + rupiah(amount)
}

func compareMonths(total, previous int64, previousName string) string {
	switch {
	case previous == 0:
		return "Nothing spent in " + previousName
	case total == previous:
		return "The same as " + previousName
	case total > previous:
		return rupiah(total-previous) + " more than " + previousName
	default:
		return rupiah(previous-total) + " less than " + previousName
	}
}

func newPayers(month []entry, total int64, p people) []payerData {
	paid := make(map[int64]int64)
	for _, e := range month {
		if e.IsExpense {
			paid[e.PayerID] += e.Amount
		}
	}

	var payers []payerData
	var start float64
	for _, member := range p.members {
		amount := paid[member.User.ID]
		payer := payerData{personData: p.find(member.User.ID), Amount: rupiah(amount), Start: start}
		if total > 0 {
			payer.Width = float64(amount) / float64(total) * 100
			start += payer.Width
		}
		payers = append(payers, payer)
	}
	return payers
}

// newCategoryBars adds up the entries that isCounted picks, the largest category first.
func newCategoryBars(month []entry, isCounted func(entry) bool) []categoryBar {
	type sum struct {
		category string
		amount   int64
	}
	var sums []sum
	for _, e := range month {
		if !isCounted(e) {
			continue
		}
		i := slices.IndexFunc(sums, func(s sum) bool { return s.category == e.Category })
		if i < 0 {
			i = len(sums)
			sums = append(sums, sum{category: e.Category})
		}
		sums[i].amount += e.Amount
	}
	slices.SortFunc(sums, func(a, b sum) int {
		return cmp.Or(cmp.Compare(b.amount, a.amount), cmp.Compare(a.category, b.category))
	})

	bars := make([]categoryBar, 0, len(sums))
	for _, s := range sums {
		bar := categoryBar{look: lookOf(domain.Category(s.category)), Amount: rupiah(s.amount), Width: minBar}
		if largest := sums[0].amount; largest > 0 {
			bar.Width = max(minBar, float64(s.amount)/float64(largest)*100)
		}
		bars = append(bars, bar)
	}
	return bars
}

func findMember(balance *settlementuc.Balance, user *domain.User) settlementuc.MemberBalance {
	for _, member := range balance.Members {
		if member.User.ID == user.ID {
			return member
		}
	}
	return settlementuc.MemberBalance{User: user}
}

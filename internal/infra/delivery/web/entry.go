package web

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"whatsupbot/internal/domain"
	spaceuc "whatsupbot/internal/usecase/space"
	"whatsupbot/internal/util"
)

const (
	personColors  = 5
	unknownPerson = "Former member"

	// colour classes of an amount
	amountExpense = "expense"
	amountIncome  = "income"
)

type (
	// people names the members of a space from the reader's side.
	people struct {
		reader  *domain.User
		members []*domain.GroupMember
	}

	personData struct {
		Name    string // "You" for the reader
		Initial string
		Color   int
	}

	// entry is an expense, an income or a settlement on the page.
	entry struct {
		ID        int64
		Day       string // yyyy-mm-dd
		CreatedAt time.Time
		PayerID   int64
		Category  string
		Amount    int64
		IsExpense bool
		IsIncome  bool // only in the personal space

		// shown
		DayNumber  int
		Weekday    string
		IsWeekend  bool
		Look       look
		Text       string
		Payer      personData
		PayerText  string // empty for a settlement, and in the personal space
		AmountIDR  string
		AmountTone string // colour class: money spent or received; empty in a group, which only has expenses
		ShareText  string
		IsLent     bool
		IsMine     bool   // shown in green; never in the personal space, where every entry is
		URL        string // opens it
		MoveURL    string // changes its day; empty when the reader may not
	}
)

func (p people) find(userID int64) personData {
	index := slices.IndexFunc(p.members, func(member *domain.GroupMember) bool { return member.User.ID == userID })
	if index < 0 {
		return personData{Name: unknownPerson, Initial: "?", Color: personColors - 1}
	}

	name := p.members[index].User.Name
	person := personData{Name: name, Initial: initialOf(name), Color: index % personColors}
	if userID == p.reader.ID {
		person.Name = "You"
	}
	return person
}

// object names someone at the end of a sentence: "Bob paid you".
func (p people) object(userID int64) string {
	if userID == p.reader.ID {
		return "you"
	}
	return p.find(userID).Name
}

// payment says who paid whom.
func (p people) payment(settlement *domain.Settlement) string {
	return p.paid(settlement.FromUserID, settlement.ToUserID)
}

func (p people) paid(fromUserID, toUserID int64) string {
	return p.find(fromUserID).Name + " paid " + p.object(toUserID)
}

// newEntries lists the expenses and settlements that pass the filter, newest first.
func newEntries(result *spaceuc.EntriesResult, reader *domain.User, s state) []entry {
	p := people{reader: reader, members: result.Members}

	entries := make([]entry, 0, len(result.Expenses)+len(result.Settlements))
	for _, expense := range result.Expenses {
		entries = append(entries, newExpenseEntry(expense, p, s))
	}
	for _, settlement := range result.Settlements {
		entries = append(entries, newSettlementEntry(settlement, p, s))
	}

	entries = slices.DeleteFunc(entries, func(e entry) bool { return !s.isShowing(e) })
	slices.SortStableFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(b.Day, a.Day), b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.ID, a.ID))
	})
	return entries
}

func newExpenseEntry(expense spaceuc.Expense, p people, s state) entry {
	e := newEntry(expense.TransactionDate, expense.Amount)
	e.ID = expense.ID
	e.CreatedAt = expense.CreatedAt
	e.PayerID = expense.UserID
	e.Category = expense.Category.String()
	e.IsIncome = expense.Type == domain.Income
	e.IsExpense = !e.IsIncome
	e.Look = lookOf(expense.Category)
	e.Text = expense.Description
	e.Payer = p.find(expense.UserID)
	e.URL = s.expenseURL(entryPath(e.ID))
	if expense.UserID == p.reader.ID {
		e.MoveURL = s.expenseURL(entryPath(e.ID) + "/move")
	}
	if s.GroupID == 0 {
		e.AmountTone = amountToneOf(expense.Type)
		return e
	}

	e.IsMine = expense.UserID == p.reader.ID
	e.PayerText = e.Payer.Name + " paid"

	// what it does to the reader's balance
	lent := expense.Amount - expense.Share
	switch {
	case !expense.IsCounted:
	case e.IsMine && lent > 0:
		e.ShareText, e.IsLent = "you lent "+rupiah(lent), true
	case !e.IsMine && expense.Share > 0:
		e.ShareText = "you owe " + rupiah(expense.Share)
	}
	return e
}

func newSettlementEntry(settlement *domain.Settlement, p people, s state) entry {
	e := newEntry(settlement.SettlementDate, settlement.Amount)
	e.ID = settlement.ID
	e.CreatedAt = settlement.CreatedAt
	e.PayerID = settlement.FromUserID
	e.Category = categorySettlement
	e.Look = settlementLook
	e.Payer = p.find(settlement.FromUserID)
	e.Text = p.payment(settlement)
	e.URL = s.settlementURL(entryPath(e.ID))
	e.IsMine = settlement.FromUserID == p.reader.ID
	return e
}

func newEntry(date time.Time, amount int64) entry {
	date = date.In(util.Jakarta)
	return entry{
		Day:       isoDay(date),
		DayNumber: date.Day(),
		Weekday:   date.Format("Mon"),
		IsWeekend: isWeekend(date),
		Amount:    amount,
		AmountIDR: rupiah(amount),
	}
}

func amountToneOf(kind domain.TransactionType) string {
	if kind == domain.Income {
		return amountIncome
	}
	return amountExpense
}

func (s state) isShowing(e entry) bool {
	if slices.Contains(s.HiddenMembers, e.PayerID) || s.isCategoryHidden(e.Category) {
		return false
	}
	return s.Search == "" || strings.Contains(strings.ToLower(e.Text+" "+e.Look.Label), strings.ToLower(s.Search))
}

// IsSettlement reports whether the entry is neither an expense nor an income.
func (e entry) IsSettlement() bool {
	return !e.IsExpense && !e.IsIncome
}

// IsOthers reports whether another member of the group paid the expense. Those show in a lighter colour. A settlement is between two members and has a look of its own.
func (e entry) IsOthers() bool {
	return e.PayerText != "" && !e.IsMine
}

// Anchor is the ID of the entry on the page.
func (e entry) Anchor() string {
	return entryAnchor(!e.IsSettlement(), e.ID)
}

// Detail is the line under the text: who paid. The icon shows the category.
func (e entry) Detail() string {
	switch {
	case e.IsSettlement():
		return "Settlement"
	case e.PayerText == "":
		return ""
	case e.IsMine:
		return "you paid"
	default:
		return e.PayerText
	}
}

// sumExpenses adds up what was spent. Income and settlements are not spending.
func sumExpenses(entries []entry) (int64, int) {
	var total int64
	var count int
	for _, e := range entries {
		if e.IsExpense {
			total += e.Amount
			count++
		}
	}
	return total, count
}

func sumIncome(entries []entry) int64 {
	var total int64
	for _, e := range entries {
		if e.IsIncome {
			total += e.Amount
		}
	}
	return total
}

// entriesOf returns the entries dated in the month of date.
func entriesOf(entries []entry, date time.Time) []entry {
	month := date.Format(monthLayout)
	var result []entry
	for _, e := range entries {
		if strings.HasPrefix(e.Day, month) {
			result = append(result, e)
		}
	}
	return result
}

func initialOf(name string) string {
	initial, _ := utf8.DecodeRuneInString(strings.TrimSpace(name))
	if initial == utf8.RuneError {
		return "?"
	}
	return string(unicode.ToUpper(initial))
}

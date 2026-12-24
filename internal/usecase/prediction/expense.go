package prediction

import (
	"slices"
	"strings"
	"time"
)

// maxMoneyWords is the longest an amount gets: "rp 25 rb"
const maxMoneyWords = 3

var (
	yesterdayWords = []string{"kemarin", "yesterday"}
	// incomeWords make a line an income when it starts with one: "bayar gaji 2jt" is still an expense
	incomeWords = []string{"gaji", "gajian", "salary", "payday", "income", "pemasukan", "bonus", "thr", "refund", "cashback", "dividen", "dividend"}
)

// ExpenseLine is a short expense such as "kopi 25rb kemarin", read without AI. A field that was not found is empty.
type ExpenseLine struct {
	Description string
	Amount      int64
	Date        time.Time
	IsIncome    bool // a guess from the first word
}

// ParseAmount reads an amount typed into an amount field: 45000, 45.000, 45rb or 1,5jt. Unlike in a message, a small number without a unit means what it says.
func ParseAmount(text string) (amount int64, ok bool) {
	amount, _, ok = readMoney(strings.ToLower(strings.TrimSpace(text)))
	return amount, ok
}

// ParseExpenseLine reads a short expense. The date is day, unless the text says yesterday, which is counted from today.
func ParseExpenseLine(text string, day, today time.Time) ExpenseLine {
	words := strings.Fields(text)
	line := ExpenseLine{Date: day}

	// read the day
	if i := slices.IndexFunc(words, func(word string) bool { return containsString(yesterdayWords, strings.ToLower(word)) }); i >= 0 {
		line.Date = today.AddDate(0, 0, -1)
		words = slices.Delete(words, i, i+1)
	}

	// read the amount: the first one with a unit, else the last number, so "iphone 12000 2jt" costs 2jt
	start, size := 0, 0
	for i := 0; i < len(words); i++ {
		amount, unit, length := moneyAt(words[i:])
		if length == 0 {
			continue
		}
		line.Amount, start, size = amount, i, length
		if unit != "" {
			break
		}
		i += length - 1
	}
	words = slices.Delete(words, start, start+size)

	line.Description = strings.Join(words, " ")
	line.IsIncome = len(words) > 0 && containsString(incomeWords, strings.ToLower(words[0]))
	return line
}

// moneyAt reads the longest amount that words start with; length is 0 when they start with something else.
func moneyAt(words []string) (amount int64, unit string, length int) {
	for length = min(maxMoneyWords, len(words)); length > 0; length-- {
		text := strings.ToLower(strings.Join(words[:length], " "))
		if amount, ok := parseMoney(text); ok {
			_, unit, _ := readMoney(text)
			return amount, unit, length
		}
	}
	return 0, "", 0
}

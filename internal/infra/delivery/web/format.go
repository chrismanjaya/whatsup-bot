package web

import (
	"fmt"
	"strings"
	"time"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"whatsupbot/internal/util"
)

// minus is as wide as a digit, unlike a hyphen.
const minus = "−"

func rupiah(amount int64) string {
	return util.FormatCurrency(amount, "IDR", language.Indonesian)
}

// groupDigits writes an amount for a field that already says Rp: 45.000
func groupDigits(amount int64) string {
	return message.NewPrinter(language.Indonesian).Sprintf("%d", amount)
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

// capitalize suits plain English words.
func capitalize(word string) string {
	return strings.ToUpper(word[:1]) + word[1:]
}

func monthLabel(date time.Time) string {
	return date.Format("January 2006")
}

// dayLabel names a day as the reader would: the year only shows when it is not this year.
func dayLabel(date, today time.Time) string {
	date = date.In(util.Jakarta)
	switch {
	case util.IsSameDay(date, today):
		return "Today"
	case util.IsSameDay(date, today.AddDate(0, 0, -1)):
		return "Yesterday"
	default:
		return dateLabel(date, today)
	}
}

func dateLabel(date, today time.Time) string {
	date = date.In(util.Jakarta)
	if date.Year() == today.Year() {
		return date.Format("Mon, 2 Jan")
	}
	return date.Format("Mon, 2 Jan 2006")
}

// isoDay is the calendar day in Jakarta, in a form that sorts by date.
func isoDay(date time.Time) string {
	return date.In(util.Jakarta).Format(time.DateOnly)
}

func startOfDay(date time.Time) time.Time {
	date = date.In(util.Jakarta)
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, util.Jakarta)
}

func startOfMonth(date time.Time) time.Time {
	return startOfDay(date).AddDate(0, 0, 1-date.In(util.Jakarta).Day())
}

func isWeekend(date time.Time) bool {
	return date.Weekday() == time.Sunday || date.Weekday() == time.Saturday
}

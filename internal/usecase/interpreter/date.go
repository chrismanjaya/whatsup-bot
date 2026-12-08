package interpreter

import (
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// parseDate reads a date the parser (or a quoted bot message) wrote, in Jakarta time; nil when empty or malformed.
func parseDate(value, layout string) *time.Time {
	if value == "" {
		return nil
	}

	date, err := time.ParseInLocation(layout, value, util.Jakarta)
	if err != nil {
		util.LogWarn("invalid date from message", nil, "input", value, "layout", layout)
		return nil
	}

	return &date
}

// parsePeriod builds an inclusive period from two dates, swapping them when reversed; nil when either is unreadable.
func parsePeriod(start, end, layout string) *domain.TransactionPeriod {
	startDate, endDate := parseDate(start, layout), parseDate(end, layout)
	if startDate == nil || endDate == nil {
		return nil
	}

	if endDate.Before(*startDate) {
		startDate, endDate = endDate, startDate
	}

	return &domain.TransactionPeriod{Start: *startDate, End: *endDate}
}

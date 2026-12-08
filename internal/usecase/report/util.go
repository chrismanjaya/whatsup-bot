package report

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

func ValidateUser(ctx context.Context, user *domain.User) (bool, int64) {
	if user == nil {
		return false, 0
	}

	if user.ID <= 0 {
		return false, 0
	}

	return true, user.ID
}

func ValidateTransactionRange(transactionPeriod *domain.TransactionPeriod) bool {
	if transactionPeriod == nil {
		return false
	}

	// period exceed 3 month
	if !transactionPeriod.End.Before(transactionPeriod.Start.AddDate(0, 3, 0)) {
		return false
	}

	return true
}

// validatePeriod rejects a missing period and one longer than ValidateTransactionRange allows.
func validatePeriod(period domain.TransactionPeriod) (*domain.TransactionPeriod, error) {
	if period.Start.IsZero() || period.End.IsZero() || period.End.Before(period.Start) {
		return nil, util.Wrap(constant.ErrUnclearReportPeriod, "invalid transaction period")
	}

	if !ValidateTransactionRange(&period) {
		return nil, util.Wrap(constant.ErrInvalidReportPeriodRange, "invalid transaction range")
	}

	return &period, nil
}

// groupIDOf returns the group's ID to scope a report to, or nil for a
// personal (non-group) chat.
func groupIDOf(group *domain.Group) *int64 {
	if group == nil || group.ID <= 0 {
		return nil
	}
	id := group.ID
	return &id
}

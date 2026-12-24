package space

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

const (
	maxDescriptionRunes = 100
	minExpenseYear      = 2000 // an earlier year is a typing slip
)

type (
	// Expense is an expense, or an income in the private space, with what it means for the user who looks at it.
	Expense struct {
		*domain.Transaction
		Share     int64 // the user's own part
		IsCounted bool  // the running balance includes it
	}

	// ExpenseInput is what the user typed for an expense.
	ExpenseInput struct {
		Type        domain.TransactionType // empty: an expense when adding, unchanged when updating
		Description string
		Amount      int64
		Category    domain.Category // empty: pick one for the user, only when adding
		Date        time.Time
	}
)

func newExpense(transaction *domain.Transaction, members []*domain.GroupMember, user *domain.User, group *domain.Group) Expense {
	position := slices.IndexFunc(members, func(member *domain.GroupMember) bool { return member.User.ID == user.ID })
	return Expense{
		Transaction: transaction,
		Share:       settlement.Shares(members, transaction)[position],
		IsCounted:   group != nil && (group.BalanceSince == nil || dayOf(transaction.TransactionDate) >= dayOf(*group.BalanceSince)),
	}
}

// getExpense returns an expense of the space. One from another space, another user's private one or a group's income is reported as not found, so its ID tells nothing.
func getExpense(ctx context.Context, transactionRepo TransactionRepository, user *domain.User, group *domain.Group, id int64) (*domain.Transaction, error) {
	transaction, err := transactionRepo.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find expense failed", err)
	}
	if !isInSpace(transaction, user, group) {
		return nil, util.Wrap(constant.ErrTransactionNotFound, "expense not in this space")
	}
	return transaction, nil
}

// getOwnExpense returns an expense of the space that the user may change.
func getOwnExpense(ctx context.Context, groupRepo GroupRepository, transactionRepo TransactionRepository, user *domain.User, group *domain.Group, id int64) (*domain.Transaction, error) {
	if _, err := getMembers(ctx, groupRepo, user, group); err != nil {
		return nil, err
	}
	transaction, err := getExpense(ctx, transactionRepo, user, group, id)
	if err != nil {
		return nil, err
	}
	if transaction.UserID != user.ID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the owner can change an expense")
	}
	return transaction, nil
}

func isInSpace(transaction *domain.Transaction, user *domain.User, group *domain.Group) bool {
	switch {
	case transaction == nil:
		return false
	case group == nil:
		return transaction.GroupID == nil && transaction.UserID == user.ID
	default:
		return transaction.GroupID != nil && *transaction.GroupID == group.ID && transaction.Type == domain.Expense
	}
}

// clean returns the input with tidy spaces, or why it can't be saved. The upper limit of the amount is checked where every expense is saved.
func (in ExpenseInput) clean(group *domain.Group, now time.Time) (ExpenseInput, error) {
	if in.Type != "" && !in.Type.Valid() {
		return in, util.Wrap(constant.ErrInvalidRequest, "unknown type")
	}
	if in.Type == domain.Income && group != nil {
		return in, util.Wrap(constant.ErrInvalidRequest, "groups only have expenses")
	}
	if in.Amount <= 0 {
		return in, util.Wrap(constant.ErrInvalidTransactionAmount, "amount must be above zero")
	}

	in.Description = strings.Join(strings.Fields(in.Description), " ")
	if in.Description == "" || !utf8.ValidString(in.Description) || utf8.RuneCountInString(in.Description) > maxDescriptionRunes {
		return in, util.Wrap(constant.ErrInvalidDescription, "description is empty or too long")
	}
	if in.Category != "" && !in.Category.Valid() {
		return in, util.Wrap(constant.ErrInvalidRequest, "unknown category")
	}
	return in, validateDate(in.Date, now)
}

func validateDate(date, now time.Time) error {
	if date.Year() < minExpenseYear {
		return util.Wrap(constant.ErrUnclearTransactionDate, "date is missing or too old")
	}
	if dayOf(date) > dayOf(now) {
		return util.Wrap(constant.ErrFutureTransactionDate, "date is in the future")
	}
	return nil
}

// changedDate returns the new date, or nil when it is still the same day: the time of day is kept then, and history shows no change.
func changedDate(transaction *domain.Transaction, date time.Time) *time.Time {
	if dayOf(date) == dayOf(transaction.TransactionDate) {
		return nil
	}
	return &date
}

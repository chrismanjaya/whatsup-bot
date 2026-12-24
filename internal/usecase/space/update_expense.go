package space

import (
	"context"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

// UpdateExpense changes an expense of the user.
type UpdateExpense struct {
	groupRepo       GroupRepository
	transactionRepo TransactionRepository
	amender         Amender
}

func NewUpdateExpense(groupRepo GroupRepository, transactionRepo TransactionRepository, amender Amender) *UpdateExpense {
	return &UpdateExpense{groupRepo: groupRepo, transactionRepo: transactionRepo, amender: amender}
}

// Execute replaces every field with input.
func (uc *UpdateExpense) Execute(ctx context.Context, user *domain.User, group *domain.Group, id int64, input ExpenseInput, now time.Time) error {
	// validate access
	target, err := getOwnExpense(ctx, uc.groupRepo, uc.transactionRepo, user, group, id)
	if err != nil {
		return err
	}

	// validate input
	input, err = input.clean(group, now)
	if err != nil {
		return err
	}
	if input.Category == "" {
		return util.Wrap(constant.ErrInvalidRequest, "no category")
	}

	return amend(ctx, uc.amender, transaction.AmendRequest{
		User:   user,
		Target: target,
		Action: transaction.AmendActionUpdate,
		Change: transaction.TransactionDraft{
			Type:        input.Type,
			Amount:      input.Amount,
			Category:    input.Category,
			Description: input.Description,
			Date:        changedDate(target, input.Date),
		},
	})
}

// Move changes only the day, so it also works for an entry whose other fields the form would refuse, such as one recorded without an amount. It returns the day the expense was on.
func (uc *UpdateExpense) Move(ctx context.Context, user *domain.User, group *domain.Group, id int64, date, now time.Time) (time.Time, error) {
	// validate access
	target, err := getOwnExpense(ctx, uc.groupRepo, uc.transactionRepo, user, group, id)
	if err != nil {
		return time.Time{}, err
	}

	// validate date
	if err := validateDate(date, now); err != nil {
		return time.Time{}, err
	}

	return target.TransactionDate, amend(ctx, uc.amender, transaction.AmendRequest{
		User:   user,
		Target: target,
		Action: transaction.AmendActionUpdate,
		Change: transaction.TransactionDraft{Date: changedDate(target, date)},
	})
}

func amend(ctx context.Context, amender Amender, req transaction.AmendRequest) error {
	if _, err := amender.Execute(ctx, req); err != nil {
		return util.Wrap(err, "change expense failed")
	}
	return nil
}

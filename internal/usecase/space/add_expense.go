package space

import (
	"context"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

// AddExpense saves a new expense paid by the user, or an income in the private space.
type AddExpense struct {
	groupRepo GroupRepository
	suggester CategorySuggester
	recorder  Recorder
}

func NewAddExpense(groupRepo GroupRepository, suggester CategorySuggester, recorder Recorder) *AddExpense {
	return &AddExpense{groupRepo: groupRepo, suggester: suggester, recorder: recorder}
}

func (uc *AddExpense) Execute(ctx context.Context, user *domain.User, group *domain.Group, input ExpenseInput, now time.Time) (*domain.Transaction, error) {
	now = now.In(util.Jakarta) // the stored date keeps its time zone, and lists compare the day in it

	// validate access
	if _, err := getMembers(ctx, uc.groupRepo, user, group); err != nil {
		return nil, err
	}

	// validate input
	input, err := input.clean(group, now)
	if err != nil {
		return nil, err
	}
	if input.Type == "" {
		input.Type = domain.Expense
	}

	// pick a category
	if input.Category == "" {
		input.Category = uc.suggester.Execute(ctx, user, input.Type, input.Description, input.Amount)
	}

	// save expense: one for today keeps the time, like in WhatsApp
	draft := transaction.TransactionDraft{
		Type:        input.Type,
		Amount:      input.Amount,
		Category:    input.Category,
		Description: input.Description,
	}
	if dayOf(input.Date) != dayOf(now) {
		draft.Date = &input.Date
	}
	result, err := uc.recorder.Execute(ctx, transaction.RecordRequest{
		UserID:     user.ID,
		GroupID:    groupIDOf(group),
		Draft:      draft,
		ReceivedAt: now,
	})
	if err != nil {
		return nil, util.Wrap(err, "save expense failed")
	}
	return result, nil
}

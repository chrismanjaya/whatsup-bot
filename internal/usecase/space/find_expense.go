package space

import (
	"context"

	"whatsupbot/internal/domain"
)

type (
	// FindExpense shows one expense to anyone in its space.
	FindExpense struct {
		groupRepo       GroupRepository
		transactionRepo TransactionRepository
	}

	ExpenseResult struct {
		Members []*domain.GroupMember
		Expense Expense
		IsOwner bool // the user may change it
	}
)

func NewFindExpense(groupRepo GroupRepository, transactionRepo TransactionRepository) *FindExpense {
	return &FindExpense{groupRepo: groupRepo, transactionRepo: transactionRepo}
}

func (uc *FindExpense) Execute(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*ExpenseResult, error) {
	// validate access
	members, err := getMembers(ctx, uc.groupRepo, user, group)
	if err != nil {
		return nil, err
	}

	// find expense
	transaction, err := getExpense(ctx, uc.transactionRepo, user, group, id)
	if err != nil {
		return nil, err
	}
	return &ExpenseResult{
		Members: members,
		Expense: newExpense(transaction, members, user, group),
		IsOwner: transaction.UserID == user.ID,
	}, nil
}

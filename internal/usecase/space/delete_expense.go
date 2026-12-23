package space

import (
	"context"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

// DeleteExpense deletes an expense of the user, and puts it back.
type DeleteExpense struct {
	groupRepo       GroupRepository
	transactionRepo TransactionRepository
	amender         Amender
}

func NewDeleteExpense(groupRepo GroupRepository, transactionRepo TransactionRepository, amender Amender) *DeleteExpense {
	return &DeleteExpense{groupRepo: groupRepo, transactionRepo: transactionRepo, amender: amender}
}

func (uc *DeleteExpense) Execute(ctx context.Context, user *domain.User, group *domain.Group, id int64) error {
	// validate access
	target, err := getOwnExpense(ctx, uc.groupRepo, uc.transactionRepo, user, group, id)
	if err != nil {
		return err
	}

	return amend(ctx, uc.amender, transaction.AmendRequest{User: user, Target: target, Action: transaction.AmendActionDelete})
}

// Undo puts a deleted expense back as it was, and returns it.
func (uc *DeleteExpense) Undo(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*domain.Transaction, error) {
	// validate access
	if _, err := getMembers(ctx, uc.groupRepo, user, group); err != nil {
		return nil, err
	}
	deleted, err := uc.transactionRepo.FindDeleted(ctx, id)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find deleted expense failed", err)
	}
	if !isInSpace(deleted, user, group) {
		return nil, util.Wrap(constant.ErrTransactionNotFound, "no deleted expense in this space")
	}
	if deleted.UserID != user.ID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the owner can restore an expense")
	}

	// restore
	if err := uc.transactionRepo.Restore(ctx, deleted); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "restore expense failed", err)
	}
	return deleted, nil
}

package transaction

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type Amend struct {
	transactionRepo TransactionRepository
	now             func() time.Time
}

func NewAmend(
	transactionRepo TransactionRepository,
) *Amend {
	return &Amend{
		transactionRepo: transactionRepo,
		now:             time.Now,
	}
}

type (
	AmendOutcome int32

	// AmendAction is what the user's reply asks to do with the transaction.
	AmendAction int32

	// AmendRequest applies Action to Target, which must come from Target and belong to User. For an update, Change's zero fields keep the current values.
	AmendRequest struct {
		User   *domain.User
		Target *domain.Transaction
		Action AmendAction
		Change TransactionDraft
	}

	AmendResult struct {
		Outcome     AmendOutcome
		Transaction *domain.Transaction
	}
)

const (
	AmendOutcomeUnknown AmendOutcome = 0
	AmendOutcomeUpdated AmendOutcome = 1
	AmendOutcomeDeleted AmendOutcome = 2
)

const (
	AmendActionNone   AmendAction = 0
	AmendActionUpdate AmendAction = 1
	AmendActionDelete AmendAction = 2
)

// IsConfirmation reports whether messageID is the bot's confirmation of a saved transaction, i.e. whether a reply to it is an amend.
func (uc *Amend) IsConfirmation(ctx context.Context, messageID string) (bool, error) {
	if messageID == "" {
		return false, nil
	}

	transaction, err := uc.transactionRepo.FindByMessage(ctx, messageID)
	if err != nil {
		return false, util.WrapStd(constant.ErrInternal, "lookup reply transaction failed", err)
	}

	return transaction != nil, nil
}

// Target finds the transaction whose confirmation message (messageID) the user replied to, and checks the user owns it.
func (uc *Amend) Target(ctx context.Context, user *domain.User, messageID string) (*domain.Transaction, error) {
	isValidUser, userID := ValidateUser(user)
	if !isValidUser {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	target, err := uc.transactionRepo.FindByMessage(ctx, messageID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "lookup reply transaction failed", err)
	}

	if target == nil {
		return nil, util.WrapStd(constant.ErrTransactionNotFound, "lookup reply transaction not found", nil)
	}

	if target.UserID != userID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the owner can change a transaction")
	}

	return target, nil
}

func (uc *Amend) Execute(ctx context.Context, req AmendRequest) (*AmendResult, error) {
	isValidUser, userID := ValidateUser(req.User)
	if !isValidUser {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	if req.Target == nil {
		return nil, util.Wrap(constant.ErrTransactionNotFound, "no target transaction")
	}

	if req.Target.UserID != userID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the owner can change a transaction")
	}

	switch req.Action {
	case AmendActionUpdate:
		return uc.UpdateTransaction(ctx, req.Target, req.Change)
	case AmendActionDelete:
		return uc.DeleteTransaction(ctx, req.Target)
	default:
		return uc.UnknownTransaction(ctx, req.Target)
	}
}

func (uc *Amend) DeleteTransaction(ctx context.Context, existing *domain.Transaction) (*AmendResult, error) {
	if err := uc.transactionRepo.Delete(ctx, existing.ID); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "delete transaction failed", err)
	}

	return &AmendResult{
		Outcome:     AmendOutcomeDeleted,
		Transaction: existing,
	}, nil
}

func (uc *Amend) UpdateTransaction(ctx context.Context, existing *domain.Transaction, change TransactionDraft) (*AmendResult, error) {
	// validate change
	if err := validateChange(change, uc.now()); err != nil {
		return nil, util.Wrap(err, "validate change failed")
	}

	updatedTransaction := constructUpdatedTransaction(existing, change)
	if err := uc.transactionRepo.Update(ctx, updatedTransaction); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "update transaction failed", err)
	}

	return &AmendResult{
		Outcome:     AmendOutcomeUpdated,
		Transaction: updatedTransaction,
	}, nil
}

// validateChange applies the same limits as recording, to the changed fields only: a zero amount or a nil date means unchanged.
func validateChange(change TransactionDraft, now time.Time) error {
	if change.Amount < 0 || change.Amount > maxTransactionAmount {
		return util.Wrap(constant.ErrInvalidTransactionAmount, "amount out of range")
	}

	if change.Date != nil && isAfterDay(*change.Date, now) {
		return util.Wrap(constant.ErrFutureTransactionDate, "transaction date in the future")
	}

	return nil
}

// constructUpdatedTransaction copies existing and applies every set (non-zero, valid) field of change.
func constructUpdatedTransaction(existing *domain.Transaction, change TransactionDraft) *domain.Transaction {
	updated := &domain.Transaction{
		ID:              existing.ID,
		Description:     existing.Description,
		Type:            existing.Type,
		Amount:          existing.Amount,
		Category:        existing.Category,
		TransactionDate: existing.TransactionDate,
	}

	if change.Type.Valid() {
		updated.Type = change.Type
	}
	if change.Description != "" {
		updated.Description = change.Description
	}
	if change.Amount > 0 {
		updated.Amount = change.Amount
	}
	if change.Category.Valid() {
		updated.Category = change.Category
	}
	if change.Date != nil {
		updated.TransactionDate = *change.Date
	}

	return updated
}

func (uc *Amend) UnknownTransaction(ctx context.Context, existing *domain.Transaction) (*AmendResult, error) {
	return &AmendResult{
		Outcome:     AmendOutcomeUnknown,
		Transaction: existing,
	}, nil
}

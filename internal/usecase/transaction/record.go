package transaction

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	// maxTransactionAmount rejects amounts no personal transaction plausibly reaches (IDR 10 billion), usually a parsing slip.
	maxTransactionAmount int64 = 10_000_000_000
)

type Record struct {
	transactionRepo TransactionRepository
}

func NewRecord(
	transactionRepo TransactionRepository,
) *Record {
	return &Record{
		transactionRepo: transactionRepo,
	}
}

type (
	// TransactionDraft is a transaction as understood from a message, before it is validated and saved. For an amend, zero fields mean "unchanged".
	TransactionDraft struct {
		Type        domain.TransactionType
		Amount      int64
		Category    domain.Category
		Description string
		Date        *time.Time // nil: the day the message was received (record) or unchanged (amend)
	}

	// RecordRequest saves one transaction for an already validated user, and group for shared chats.
	RecordRequest struct {
		UserID     int64
		GroupID    *int64
		Draft      TransactionDraft
		ReceivedAt time.Time
	}
)

// Execute validates the draft and saves it. Errors are classified per request, so one bad line never affects another.
func (uc *Record) Execute(ctx context.Context, req RecordRequest) (*domain.Transaction, error) {
	newTransaction, err := constructTransaction(req)
	if err != nil {
		return nil, util.Wrap(err, "construct transaction failed")
	}

	if err := uc.transactionRepo.Create(ctx, newTransaction); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "create transaction failed", err)
	}

	return newTransaction, nil
}

func constructTransaction(req RecordRequest) (*domain.Transaction, error) {
	if req.UserID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	draft := req.Draft

	// validate transaction type
	if !draft.Type.Valid() {
		return nil, util.Wrap(constant.ErrInvalidTransactionType, "invalid transaction type")
	}

	// unknown category falls back to other
	category := draft.Category
	if !category.Valid() {
		category = domain.CategoryOther
	}

	// validate amount
	if draft.Amount < 0 || draft.Amount > maxTransactionAmount {
		return nil, util.Wrap(constant.ErrInvalidTransactionAmount, "amount out of range")
	}

	// validate transaction date against the day the line was received
	transactionDate := req.ReceivedAt
	if draft.Date != nil {
		transactionDate = *draft.Date
	}

	if isAfterDay(transactionDate, req.ReceivedAt) {
		return nil, util.Wrap(constant.ErrFutureTransactionDate, "transaction date after received date")
	}

	return &domain.Transaction{
		UserID:          req.UserID,
		Description:     draft.Description,
		Type:            draft.Type,
		Amount:          draft.Amount,
		Category:        category,
		IsShared:        req.GroupID != nil,
		GroupID:         req.GroupID,
		TransactionDate: transactionDate,
	}, nil
}

func (uc *Record) UpdateMessageID(ctx context.Context, transactionID int64, messageID string) error {
	if err := uc.transactionRepo.SetMessage(ctx, transactionID, messageID); err != nil {
		return util.Wrap(err, "update message id failed")
	}

	return nil
}

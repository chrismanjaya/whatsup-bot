package interpreter

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	transactionuc "whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

// ParseAmend reads a reply to target's confirmation: what to do with it, and for an update, which fields change (zero fields stay as they are).
func (i *Interpreter) ParseAmend(ctx context.Context, text string, target *domain.Transaction) (transactionuc.AmendAction, transactionuc.TransactionDraft, error) {
	message, err := i.parser.ParseAmendMessage(ctx, text, target)
	if err != nil {
		return transactionuc.AmendActionNone, transactionuc.TransactionDraft{}, util.Wrap(err, "parse message failed")
	}

	if !message.Valid || message.TransactionMessage == nil {
		return transactionuc.AmendActionNone, transactionuc.TransactionDraft{}, util.Wrap(constant.ErrInvalidRequest, "message is not a financial transaction")
	}

	parsed := message.TransactionMessage
	switch parsed.Action {
	case domain.TRANSACTION_ACTION_UPDATE:
		return transactionuc.AmendActionUpdate, toChange(parsed), nil
	case domain.TRANSACTION_ACTION_DELETE:
		return transactionuc.AmendActionDelete, transactionuc.TransactionDraft{}, nil
	default:
		return transactionuc.AmendActionNone, transactionuc.TransactionDraft{}, nil
	}
}

// toChange keeps only the fields the parser filled with valid values; the rest stay zero, meaning unchanged.
func toChange(parsed *domain.ParsedTransactionMessage) transactionuc.TransactionDraft {
	change := transactionuc.TransactionDraft{
		Amount:      parsed.Amount,
		Description: parsed.Description,
		Date:        parseDate(parsed.Date, parsed.DateLayout),
	}

	if transactionType, err := domain.ParseTransactionType(parsed.Type); err == nil {
		change.Type = transactionType
	}
	if category, err := domain.ParseCategory(parsed.Category); err == nil {
		change.Category = category
	}

	return change
}

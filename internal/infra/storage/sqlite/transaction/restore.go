package transaction

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const restoreQuery = `
	INSERT INTO transactions (
		id,
		user_id,
		description,
		type,
		amount,
		category,
		is_shared,
		group_id,
		message_id,
		transaction_date,
		created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
`

// Restore puts a transaction from FindDeleted back under its old ID, so a reply to its WhatsApp confirmation works again.
func (r *Repository) Restore(ctx context.Context, transaction *domain.Transaction) error {
	_, err := r.logChange(ctx, domain.EventActionRestore, transaction.ID, func(tx *sql.Tx) (int64, error) {
		if _, err := tx.ExecContext(ctx, restoreQuery,
			transaction.ID,
			transaction.UserID,
			transaction.Description,
			transaction.Type,
			transaction.Amount,
			transaction.Category,
			transaction.IsShared,
			transaction.GroupID,
			transaction.MessageID,
			transaction.TransactionDate,
			transaction.CreatedAt.UTC(),
		); err != nil {
			return 0, util.Wrap(err, "restore transaction failed")
		}
		return transaction.ID, nil
	})

	return err
}

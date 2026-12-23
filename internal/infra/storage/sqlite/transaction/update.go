package transaction

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const updateQuery = `
	UPDATE transactions SET 
		description = ?, 
		type = ?, 
		amount = ?, 
		category = ?, 
		transaction_date = ? 
	WHERE id = ?
`

func (r *Repository) Update(ctx context.Context, transaction *domain.Transaction) error {
	_, err := r.logChange(ctx, domain.EventActionUpdate, transaction.ID, func(tx *sql.Tx) (int64, error) {
		if _, err := tx.ExecContext(ctx, updateQuery,
			transaction.Description,
			transaction.Type,
			transaction.Amount,
			transaction.Category,
			transaction.TransactionDate,
			transaction.ID,
		); err != nil {
			return 0, util.Wrap(err, "update transaction failed")
		}
		return transaction.ID, nil
	})

	return err
}

package transaction

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const createQuery = `
		INSERT INTO transactions (
			user_id,
			description,
			type,
			amount,
			category,
			is_shared,
			group_id,
			transaction_date
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 
`

func (r *Repository) Create(ctx context.Context, transaction *domain.Transaction) error {
	id, err := r.logChange(ctx, domain.EventActionAdd, 0, func(tx *sql.Tx) (int64, error) {
		res, err := tx.ExecContext(ctx, createQuery,
			transaction.UserID,
			transaction.Description,
			transaction.Type,
			transaction.Amount,
			transaction.Category,
			transaction.IsShared,
			transaction.GroupID,
			transaction.TransactionDate,
		)
		if err != nil {
			return 0, util.Wrap(err, "insert transaction failed")
		}

		id, err := res.LastInsertId()
		if err != nil {
			return 0, util.Wrap(err, "get last insert id failed")
		}
		return id, nil
	})
	if err != nil {
		return err
	}

	transaction.ID = id
	return nil
}

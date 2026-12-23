package transaction

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const deleteQuery = `DELETE FROM transactions WHERE id = ?`

func (r *Repository) Delete(ctx context.Context, transactionID int64) error {
	_, err := r.logChange(ctx, domain.EventActionDelete, transactionID, func(tx *sql.Tx) (int64, error) {
		if _, err := tx.ExecContext(ctx, deleteQuery, transactionID); err != nil {
			return 0, util.Wrap(err, "delete transaction failed")
		}
		return transactionID, nil
	})

	return err
}

package settlement

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const deleteQuery = `DELETE FROM settlements WHERE id = ?`

func (r *Repository) Delete(ctx context.Context, settlementID int64) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		before, err := findExisting(ctx, tx, settlementID)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, deleteQuery, settlementID); err != nil {
			return util.Wrap(err, "delete settlement failed")
		}

		return r.insertEvent(ctx, tx, domain.EventActionDelete, before, nil)
	})
}

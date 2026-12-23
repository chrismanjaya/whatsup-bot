package settlement

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const updateAmountQuery = `UPDATE settlements SET amount = ? WHERE id = ?`

func (r *Repository) UpdateAmount(ctx context.Context, settlementID, amount int64) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		before, err := findExisting(ctx, tx, settlementID)
		if err != nil {
			return err
		}
		if before.Amount == amount {
			return nil
		}

		if _, err := tx.ExecContext(ctx, updateAmountQuery, amount, settlementID); err != nil {
			return util.Wrap(err, "update settlement failed")
		}

		after := *before
		after.Amount = amount
		return r.insertEvent(ctx, tx, domain.EventActionUpdate, before, &after)
	})
}

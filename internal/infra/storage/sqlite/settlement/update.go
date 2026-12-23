package settlement

import (
	"context"
	"database/sql"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const updateQuery = `UPDATE settlements SET amount = ?, settlement_date = ? WHERE id = ?`

// Update changes the amount and date. Nothing is logged when both stay the same.
func (r *Repository) Update(ctx context.Context, settlementID, amount int64, date time.Time) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		before, err := findExisting(ctx, tx, settlementID)
		if err != nil {
			return err
		}
		if before.Amount == amount && before.SettlementDate.Equal(date) {
			return nil
		}

		if _, err := tx.ExecContext(ctx, updateQuery, amount, date, settlementID); err != nil {
			return util.Wrap(err, "update settlement failed")
		}

		after := *before
		after.Amount, after.SettlementDate = amount, date
		return r.insertEvent(ctx, tx, domain.EventActionUpdate, before, &after)
	})
}

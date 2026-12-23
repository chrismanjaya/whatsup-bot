package settlement

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const createQuery = `
	INSERT INTO settlements (
		group_id,
		from_user_id,
		to_user_id,
		amount,
		settlement_date,
		recorded_by
	) VALUES (?, ?, ?, ?, ?, ?)
`

// Create saves every settlement or none, and sets their IDs.
func (r *Repository) Create(ctx context.Context, settlements []*domain.Settlement) error {
	ids := make([]int64, len(settlements))

	err := r.inTx(ctx, func(tx *sql.Tx) error {
		for i, settlement := range settlements {
			res, err := tx.ExecContext(ctx, createQuery,
				settlement.GroupID,
				settlement.FromUserID,
				settlement.ToUserID,
				settlement.Amount,
				settlement.SettlementDate,
				settlement.RecordedBy,
			)
			if err != nil {
				return util.Wrap(err, "insert settlement failed")
			}
			if ids[i], err = res.LastInsertId(); err != nil {
				return util.Wrap(err, "get last insert id failed")
			}

			after, err := findByID(ctx, tx, ids[i])
			if err != nil {
				return err
			}
			if err := r.insertEvent(ctx, tx, domain.EventActionAdd, nil, after); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	for i, settlement := range settlements {
		settlement.ID = ids[i]
	}
	return nil
}

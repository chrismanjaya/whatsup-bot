package settlement

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const restoreQuery = `
	INSERT INTO settlements (
		id,
		group_id,
		from_user_id,
		to_user_id,
		amount,
		settlement_date,
		recorded_by,
		message_id,
		created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
`

// Restore puts a settlement from FindDeleted back under its old ID, so a reply to its WhatsApp confirmation works again.
func (r *Repository) Restore(ctx context.Context, settlement *domain.Settlement) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, restoreQuery,
			settlement.ID,
			settlement.GroupID,
			settlement.FromUserID,
			settlement.ToUserID,
			settlement.Amount,
			settlement.SettlementDate,
			settlement.RecordedBy,
			settlement.MessageID,
			settlement.CreatedAt.UTC(),
		); err != nil {
			return util.Wrap(err, "restore settlement failed")
		}

		return r.insertEvent(ctx, tx, domain.EventActionRestore, nil, settlement)
	})
}

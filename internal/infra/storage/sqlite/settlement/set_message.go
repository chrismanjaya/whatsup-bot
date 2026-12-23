package settlement

import (
	"context"
	"whatsupbot/internal/util"
)

const setMessageQuery = `UPDATE settlements SET message_id = ? WHERE id = ?`

func (r *Repository) SetMessage(ctx context.Context, settlementID int64, messageID string) error {
	if _, err := r.db.ExecContext(ctx, setMessageQuery, messageID, settlementID); err != nil {
		return util.Wrap(err, "set settlement message id failed")
	}

	return nil
}

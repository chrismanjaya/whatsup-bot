package websession

import (
	"context"
	"whatsupbot/internal/util"
)

const deleteByUserQuery = `DELETE FROM web_sessions WHERE user_id = ?`

func (r *Repository) DeleteByUser(ctx context.Context, userID int64) error {
	if _, err := r.db.ExecContext(ctx, deleteByUserQuery, userID); err != nil {
		return util.Wrap(err, "delete web sessions failed")
	}
	return nil
}

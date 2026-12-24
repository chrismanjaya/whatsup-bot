package websession

import (
	"context"
	"whatsupbot/internal/util"
)

const deleteByIDQuery = `DELETE FROM web_sessions WHERE id = ? AND user_id = ?`

// DeleteByID ends one session of the user. Someone else's session is left alone.
func (r *Repository) DeleteByID(ctx context.Context, userID, id int64) error {
	if _, err := r.db.ExecContext(ctx, deleteByIDQuery, id, userID); err != nil {
		return util.Wrap(err, "delete web session failed")
	}
	return nil
}

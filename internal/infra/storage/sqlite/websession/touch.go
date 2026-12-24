package websession

import (
	"context"
	"time"
	"whatsupbot/internal/util"
)

const touchQuery = `UPDATE web_sessions SET last_used_at = ? WHERE id = ?`

// Touch saves when a session was last used.
func (r *Repository) Touch(ctx context.Context, id int64, now time.Time) error {
	if _, err := r.db.ExecContext(ctx, touchQuery, now.UTC(), id); err != nil {
		return util.Wrap(err, "touch web session failed")
	}
	return nil
}

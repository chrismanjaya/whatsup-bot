package websession

import (
	"context"
	"whatsupbot/internal/util"
)

const deleteByHashQuery = `DELETE FROM web_sessions WHERE token_hash = ?`

func (r *Repository) DeleteByHash(ctx context.Context, tokenHash string) error {
	if _, err := r.db.ExecContext(ctx, deleteByHashQuery, tokenHash); err != nil {
		return util.Wrap(err, "delete web session failed")
	}
	return nil
}

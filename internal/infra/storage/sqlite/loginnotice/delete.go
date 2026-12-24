package loginnotice

import (
	"context"
	"whatsupbot/internal/util"
)

const deleteQuery = `DELETE FROM login_notices WHERE id = ?`

func (r *Repository) Delete(ctx context.Context, id int64) error {
	if _, err := r.db.ExecContext(ctx, deleteQuery, id); err != nil {
		return util.Wrap(err, "delete login notice failed")
	}
	return nil
}

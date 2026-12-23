package group

import (
	"context"
	"whatsupbot/internal/util"
)

const updateNameQuery = `UPDATE groups SET name = ? WHERE id = ?`

func (r *Repository) UpdateName(ctx context.Context, groupID int64, name string) error {
	if _, err := r.db.ExecContext(ctx, updateNameQuery, name, groupID); err != nil {
		return util.Wrap(err, "update group name failed")
	}

	return nil
}

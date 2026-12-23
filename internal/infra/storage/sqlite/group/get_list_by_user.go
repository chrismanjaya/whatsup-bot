package group

import (
	"context"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListByUserQuery = `
	SELECT ` + groupColumns + ` FROM groups 
	WHERE 
		id IN (SELECT group_id FROM group_members WHERE user_id = ?)
	ORDER BY name ASC, id ASC
`

// GetListByUser returns the groups the user is a member of, by name.
func (r *Repository) GetListByUser(ctx context.Context, userID int64) ([]*domain.Group, error) {
	rows, err := r.db.QueryContext(ctx, getListByUserQuery, userID)
	if err != nil {
		return nil, util.Wrap(err, "query groups failed")
	}
	defer rows.Close()

	return scanRows(rows)
}

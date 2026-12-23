package group

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListMembershipQuery = `
	SELECT 
		u.id, 
		u.jid, 
		u.name, 
		gm.split_from
	FROM group_members gm
	JOIN users u 
	ON 
		u.id = gm.user_id
	WHERE 
		gm.group_id = ?
	ORDER BY u.id ASC
`

// GetListMembership returns the group's members with the day they started sharing expenses.
func (r *Repository) GetListMembership(ctx context.Context, groupID int64) ([]*domain.GroupMember, error) {
	rows, err := r.db.QueryContext(ctx, getListMembershipQuery, groupID)
	if err != nil {
		return nil, util.Wrap(err, "query group members failed")
	}
	defer rows.Close()

	var members []*domain.GroupMember
	for rows.Next() {
		var (
			user      domain.User
			splitFrom sql.NullString
		)
		if err := rows.Scan(&user.ID, &user.JID, &user.Name, &splitFrom); err != nil {
			return nil, util.Wrap(err, "scan group member failed")
		}

		day, err := parseDay(splitFrom)
		if err != nil {
			return nil, err
		}
		members = append(members, &domain.GroupMember{User: &user, SplitFrom: day})
	}

	return members, rows.Err()
}

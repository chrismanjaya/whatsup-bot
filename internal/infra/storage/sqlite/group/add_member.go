package group

import (
	"context"
	"time"
	"whatsupbot/internal/util"
)

const addMemberQuery = `
		INSERT OR IGNORE INTO group_members (
			group_id, 
			user_id,
			split_from
		) VALUES (?, ?, ?)
	`

// AddMember adds the user to the group, sharing its expenses from today (Jakarta) on. An existing member is left as is.
func (r *Repository) AddMember(ctx context.Context, groupID, userID int64) error {
	if _, err := r.db.ExecContext(ctx, addMemberQuery,
		groupID,
		userID,
		util.GetTodayLocalTimeString(time.DateOnly),
	); err != nil {
		return util.Wrap(err, "insert group member")
	}

	return nil
}

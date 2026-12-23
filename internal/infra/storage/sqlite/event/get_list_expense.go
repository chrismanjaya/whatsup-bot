package event

import (
	"context"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListExpenseQuery = `
	SELECT
		id,
		group_id,
		entity_type,
		entity_id,
		actor_id,
		source,
		action,
		before,
		after,
		created_at
	FROM events
	WHERE
		-- no group: only what the user did outside any group
		((? IS NULL AND group_id IS NULL AND actor_id = ?) OR group_id = ?)
		AND (? = 0 OR id < ?)
		AND (entity_type = ? OR json_extract(before, '$.type') = ? OR json_extract(after, '$.type') = ?)
	ORDER BY id DESC
	LIMIT ?
`

// GetListExpense returns the changes to expenses and settlements, newest first, leaving out income. A nil groupID returns the user's private ones; beforeID 0 starts at the newest.
func (r *Repository) GetListExpense(ctx context.Context, userID int64, groupID *int64, beforeID int64, limit int) ([]*domain.Event, error) {
	rows, err := r.db.QueryContext(ctx, getListExpenseQuery,
		groupID,
		userID,
		groupID,
		beforeID,
		beforeID,
		domain.EventEntitySettlement,
		domain.Expense,
		domain.Expense,
		limit,
	)
	if err != nil {
		return nil, util.Wrap(err, "query events failed")
	}
	defer rows.Close()

	var results []*domain.Event
	for rows.Next() {
		var e domain.Event
		if err := rows.Scan(
			&e.ID,
			&e.GroupID,
			&e.EntityType,
			&e.EntityID,
			&e.ActorID,
			&e.Source,
			&e.Action,
			&e.Before,
			&e.After,
			&e.CreatedAt,
		); err != nil {
			return nil, util.Wrap(err, "scan event failed")
		}
		results = append(results, &e)
	}
	return results, rows.Err()
}

package settlement

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListByGroupQuery = `
	SELECT ` + settlementColumns + ` FROM settlements 
	WHERE 
		group_id = ? 
		AND substr(settlement_date, 1, 10) >= ?
	ORDER BY settlement_date ASC, id ASC
`

// GetListByGroup returns the group's settlements dated since or later; nil: all of them.
func (r *Repository) GetListByGroup(ctx context.Context, groupID int64, since *time.Time) ([]*domain.Settlement, error) {
	sinceStr := ""
	if since != nil {
		sinceStr = since.Format(time.DateOnly)
	}

	rows, err := r.db.QueryContext(ctx, getListByGroupQuery, groupID, sinceStr)
	if err != nil {
		return nil, util.Wrap(err, "query settlements failed")
	}
	defer rows.Close()

	var results []*domain.Settlement
	for rows.Next() {
		settlement, err := scanRowFrom(rows.Scan)
		if err != nil {
			return nil, err
		}
		results = append(results, settlement)
	}
	return results, rows.Err()
}

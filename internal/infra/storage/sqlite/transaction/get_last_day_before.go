package transaction

import (
	"context"
	"database/sql"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getLastDayBeforeQuery = `
	SELECT MAX(substr(transaction_date, 1, 10)) FROM transactions
	WHERE
		-- no group: only what the user recorded outside any group
		((? IS NULL AND group_id IS NULL AND user_id = ?) OR group_id = ?)
		AND substr(transaction_date, 1, 10) < ?
		AND (? = '' OR type = ?)
`

// GetLastDayBefore returns the newest day before day with a transaction in the group, or in the user's private chat when groupID is nil; nil when there is none. An empty transactionType counts every type.
func (r *Repository) GetLastDayBefore(ctx context.Context, userID int64, groupID *int64, day time.Time, transactionType domain.TransactionType) (*time.Time, error) {
	var last sql.NullString
	if err := r.db.QueryRowContext(ctx, getLastDayBeforeQuery,
		groupID,
		userID,
		groupID,
		day.Format(dateFormat),
		transactionType.String(),
		transactionType.String(),
	).Scan(&last); err != nil {
		return nil, util.Wrap(err, "query last transaction day failed")
	}
	if !last.Valid {
		return nil, nil
	}

	result, err := time.ParseInLocation(dateFormat, last.String, util.Jakarta)
	if err != nil {
		return nil, util.Wrap(err, "parse last transaction day failed")
	}
	return &result, nil
}

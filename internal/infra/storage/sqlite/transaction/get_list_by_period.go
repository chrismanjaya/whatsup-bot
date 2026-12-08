package transaction

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

var dateFormat = time.DateOnly

const (
	listTransactionQuery = `
		SELECT ` + transactionColumns + ` FROM transactions 
		WHERE 
			-- no group: the user's own transactions; group: every member's transactions in that group
			((? IS NULL AND user_id = ?) OR group_id = ?)
			AND substr(transaction_date, 1, 10) >= ?
			AND substr(transaction_date, 1, 10) <= ?
			AND (? = '' OR type = ?)
		ORDER BY transaction_date ASC, id ASC 
		LIMIT ? 
		OFFSET ?
	`
)

func (r *Repository) GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error) {
	fromStr, toStr := from.Format(dateFormat), to.Format(dateFormat)

	rows, err := r.db.QueryContext(ctx, listTransactionQuery,
		groupID,
		userID,
		groupID,
		fromStr,
		toStr,
		transactionType.String(),
		transactionType.String(),
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, util.Wrap(err, "query transactions failed")
	}

	defer rows.Close()
	results, totalCount, err := scanRows(rows)
	if err != nil {
		return nil, 0, util.Wrap(err, "query transactions failed")
	}

	return results, totalCount, rows.Err()
}

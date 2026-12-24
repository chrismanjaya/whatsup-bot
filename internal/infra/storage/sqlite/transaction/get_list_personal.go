package transaction

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListPersonalQuery = `
	SELECT ` + transactionColumns + ` FROM transactions 
	WHERE 
		user_id = ? 
		AND group_id IS NULL
		AND substr(transaction_date, 1, 10) >= ?
		AND substr(transaction_date, 1, 10) <= ?
		AND (? = '' OR type = ?)
	ORDER BY transaction_date ASC, id ASC
`

// GetListPersonal returns what the user recorded outside any group; an empty transactionType returns every type. GetListByPeriod without a group also returns what the user recorded in groups.
func (r *Repository) GetListPersonal(ctx context.Context, userID int64, from, to time.Time, transactionType domain.TransactionType) ([]*domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, getListPersonalQuery,
		userID,
		from.Format(dateFormat),
		to.Format(dateFormat),
		transactionType.String(),
		transactionType.String(),
	)
	if err != nil {
		return nil, util.Wrap(err, "query personal transactions failed")
	}
	defer rows.Close()

	results, _, err := scanRows(rows)
	return results, err
}

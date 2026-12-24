package transaction

import (
	"context"
	"database/sql"
	"errors"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findLastCategoryQuery = `
	SELECT category
	FROM transactions
	WHERE
		user_id = ?
		AND type = ?
		AND LOWER(description) = LOWER(?)
		AND category <> ?
	ORDER BY id DESC
	LIMIT 1
`

// FindLastCategory returns the category the user last gave a transaction of this type with this description; empty when there is none. "other" doesn't count, because it is also what a failed guess leaves behind.
func (r *Repository) FindLastCategory(ctx context.Context, userID int64, transactionType domain.TransactionType, description string) (domain.Category, error) {
	var category domain.Category
	err := r.db.QueryRowContext(ctx, findLastCategoryQuery, userID, transactionType, description, domain.CategoryOther).Scan(&category)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", util.Wrap(err, "query last category failed")
	}
	return category, nil
}

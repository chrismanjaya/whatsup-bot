package transaction

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByIDQuery = `
	SELECT ` + transactionColumns + ` 
	FROM transactions 
	WHERE 
		id = ?
`

// rowQuerier is a *sql.DB, or a *sql.Tx to read inside a transaction.
type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// FindByID returns nil, nil when the transaction does not exist.
func (r *Repository) FindByID(ctx context.Context, transactionID int64) (*domain.Transaction, error) {
	return findByID(ctx, r.db, transactionID)
}

func findByID(ctx context.Context, db rowQuerier, transactionID int64) (*domain.Transaction, error) {
	result, _, err := scanRow(db.QueryRowContext(ctx, findByIDQuery, transactionID))
	if err != nil {
		return nil, util.Wrap(err, "query transaction failed")
	}

	return result, nil
}

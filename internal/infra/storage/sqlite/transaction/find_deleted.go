package transaction

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findDeletedQuery = `
	SELECT action, before
	FROM events
	WHERE
		entity_type = ?
		AND entity_id = ?
	ORDER BY id DESC
	LIMIT 1
`

// FindDeleted returns a deleted transaction as it last was; nil, nil when it is not deleted or never existed.
func (r *Repository) FindDeleted(ctx context.Context, transactionID int64) (*domain.Transaction, error) {
	var (
		action domain.EventAction
		before *string
	)
	err := r.db.QueryRowContext(ctx, findDeletedQuery, domain.EventEntityTransaction, transactionID).Scan(&action, &before)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, util.Wrap(err, "query last event failed")
	}
	if action != domain.EventActionDelete || before == nil {
		return nil, nil
	}

	var data snapshot
	if err := json.Unmarshal([]byte(*before), &data); err != nil {
		return nil, util.Wrap(err, "decode transaction snapshot failed")
	}
	return &domain.Transaction{
		ID:              transactionID,
		UserID:          data.UserID,
		Description:     data.Description,
		Type:            domain.TransactionType(data.Type),
		Amount:          data.Amount,
		Category:        domain.Category(data.Category),
		IsShared:        data.IsShared,
		GroupID:         data.GroupID,
		MessageID:       data.MessageID,
		TransactionDate: data.TransactionDate,
		CreatedAt:       data.CreatedAt,
	}, nil
}

package settlement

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

// FindDeleted returns a deleted settlement as it last was; nil, nil when it is not deleted or never existed.
func (r *Repository) FindDeleted(ctx context.Context, settlementID int64) (*domain.Settlement, error) {
	var (
		action domain.EventAction
		before *string
	)
	err := r.db.QueryRowContext(ctx, findDeletedQuery, domain.EventEntitySettlement, settlementID).Scan(&action, &before)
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
		return nil, util.Wrap(err, "decode settlement snapshot failed")
	}
	return &domain.Settlement{
		ID:             settlementID,
		GroupID:        data.GroupID,
		FromUserID:     data.FromUserID,
		ToUserID:       data.ToUserID,
		Amount:         data.Amount,
		SettlementDate: data.SettlementDate,
		RecordedBy:     data.RecordedBy,
		MessageID:      data.MessageID,
		CreatedAt:      data.CreatedAt,
	}, nil
}

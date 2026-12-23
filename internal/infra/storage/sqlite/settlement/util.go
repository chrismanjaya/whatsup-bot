package settlement

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite/event"
	"whatsupbot/internal/util"
)

const settlementColumns = `
	id,
	group_id,
	from_user_id,
	to_user_id,
	amount,
	settlement_date,
	recorded_by,
	message_id,
	created_at
`

const findByIDQuery = `
	SELECT ` + settlementColumns + ` FROM settlements 
	WHERE 
		id = ?
`

// snapshot is the JSON stored in events. Its keys are stored data: add to them, never rename them.
type snapshot struct {
	GroupID        int64     `json:"group_id"`
	FromUserID     int64     `json:"from_user_id"`
	ToUserID       int64     `json:"to_user_id"`
	Amount         int64     `json:"amount"`
	SettlementDate time.Time `json:"settlement_date"`
	RecordedBy     int64     `json:"recorded_by"`
	MessageID      *string   `json:"message_id"`
	CreatedAt      time.Time `json:"created_at"`
}

// inTx commits when fn succeeds, and undoes everything when it fails.
func (r *Repository) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return util.Wrap(err, "begin transaction failed")
	}
	defer tx.Rollback() // no effect after commit

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return util.Wrap(err, "commit transaction failed")
	}
	return nil
}

func findByID(ctx context.Context, tx *sql.Tx, settlementID int64) (*domain.Settlement, error) {
	return scanRowFrom(tx.QueryRowContext(ctx, findByIDQuery, settlementID).Scan)
}

// findExisting fails with ErrSettlementNotFound when the settlement does not exist.
func findExisting(ctx context.Context, tx *sql.Tx, settlementID int64) (*domain.Settlement, error) {
	settlement, err := findByID(ctx, tx, settlementID)
	if err != nil {
		return nil, err
	}
	if settlement == nil {
		return nil, util.Wrap(constant.ErrSettlementNotFound, "settlement not found")
	}
	return settlement, nil
}

// insertEvent logs a change made by the member who recorded the settlement, the only one who can change it.
func (r *Repository) insertEvent(ctx context.Context, tx *sql.Tx, action domain.EventAction, before, after *domain.Settlement) error {
	beforeJSON, err := toSnapshot(before)
	if err != nil {
		return err
	}
	afterJSON, err := toSnapshot(after)
	if err != nil {
		return err
	}

	current := after
	if current == nil {
		current = before
	}

	return event.Insert(ctx, tx, domain.Event{
		GroupID:    &current.GroupID,
		EntityType: domain.EventEntitySettlement,
		EntityID:   current.ID,
		ActorID:    current.RecordedBy,
		Source:     r.source,
		Action:     action,
		Before:     beforeJSON,
		After:      afterJSON,
	})
}

func toSnapshot(settlement *domain.Settlement) (*string, error) {
	if settlement == nil {
		return nil, nil
	}

	data, err := json.Marshal(snapshot{
		GroupID:        settlement.GroupID,
		FromUserID:     settlement.FromUserID,
		ToUserID:       settlement.ToUserID,
		Amount:         settlement.Amount,
		SettlementDate: settlement.SettlementDate,
		RecordedBy:     settlement.RecordedBy,
		MessageID:      settlement.MessageID,
		CreatedAt:      settlement.CreatedAt,
	})
	if err != nil {
		return nil, util.Wrap(err, "encode settlement snapshot failed")
	}

	result := string(data)
	return &result, nil
}

func scanRowFrom(scan func(dest ...any) error) (*domain.Settlement, error) {
	var settlement domain.Settlement

	err := scan(
		&settlement.ID,
		&settlement.GroupID,
		&settlement.FromUserID,
		&settlement.ToUserID,
		&settlement.Amount,
		&settlement.SettlementDate,
		&settlement.RecordedBy,
		&settlement.MessageID,
		&settlement.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, util.Wrap(err, "scan settlement failed")
	}

	return &settlement, nil
}

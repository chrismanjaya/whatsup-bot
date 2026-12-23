package transaction

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/infra/storage/sqlite/event"
	"whatsupbot/internal/util"
)

// snapshot is the JSON stored in events. It holds every column, so a deleted transaction can be put back. Its keys are stored data: add to them, never rename them.
type snapshot struct {
	UserID          int64     `json:"user_id"`
	Description     string    `json:"description"`
	Type            string    `json:"type"`
	Amount          int64     `json:"amount"`
	Category        string    `json:"category"`
	IsShared        bool      `json:"is_shared"`
	GroupID         *int64    `json:"group_id"`
	MessageID       *string   `json:"message_id"`
	TransactionDate time.Time `json:"transaction_date"`
	CreatedAt       time.Time `json:"created_at"`
}

// logChange runs change on one transaction and saves the matching event in the same database transaction. change returns the ID it touched; transactionID is ignored for an add, which has no ID yet. A restore needs the row to be gone; every other change needs it to exist. Nothing is logged when the row ends up unchanged.
func (r *Repository) logChange(ctx context.Context, action domain.EventAction, transactionID int64, change func(tx *sql.Tx) (int64, error)) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, util.Wrap(err, "begin transaction failed")
	}
	defer tx.Rollback() // no effect after commit

	// read before
	var before *domain.Transaction
	if action != domain.EventActionAdd {
		if before, err = findByID(ctx, tx, transactionID); err != nil {
			return 0, err
		}
		if (before == nil) != (action == domain.EventActionRestore) {
			return 0, util.Wrap(constant.ErrTransactionNotFound, "transaction not found")
		}
	}

	// apply change
	id, err := change(tx)
	if err != nil {
		return 0, err
	}

	// read after
	after, err := findByID(ctx, tx, id)
	if err != nil {
		return 0, err
	}

	// save event
	if err := r.insertEvent(ctx, tx, action, id, before, after); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, util.Wrap(err, "commit transaction failed")
	}

	return id, nil
}

func (r *Repository) insertEvent(ctx context.Context, tx *sql.Tx, action domain.EventAction, id int64, before, after *domain.Transaction) error {
	beforeJSON, err := toSnapshot(before)
	if err != nil {
		return err
	}
	afterJSON, err := toSnapshot(after)
	if err != nil {
		return err
	}

	if beforeJSON != nil && afterJSON != nil && *beforeJSON == *afterJSON {
		return nil
	}

	// a transaction never changes owner or group, so either side describes it
	current := after
	if current == nil {
		current = before
	}

	return event.Insert(ctx, tx, domain.Event{
		GroupID:    current.GroupID,
		EntityType: domain.EventEntityTransaction,
		EntityID:   id,
		ActorID:    current.UserID, // only the owner can change a transaction
		Source:     r.source,
		Action:     action,
		Before:     beforeJSON,
		After:      afterJSON,
	})
}

func toSnapshot(transaction *domain.Transaction) (*string, error) {
	if transaction == nil {
		return nil, nil
	}

	data, err := json.Marshal(snapshot{
		UserID:          transaction.UserID,
		Description:     transaction.Description,
		Type:            transaction.Type.String(),
		Amount:          transaction.Amount,
		Category:        string(transaction.Category),
		IsShared:        transaction.IsShared,
		GroupID:         transaction.GroupID,
		MessageID:       transaction.MessageID,
		TransactionDate: transaction.TransactionDate,
		CreatedAt:       transaction.CreatedAt,
	})
	if err != nil {
		return nil, util.Wrap(err, "encode transaction snapshot failed")
	}

	result := string(data)
	return &result, nil
}

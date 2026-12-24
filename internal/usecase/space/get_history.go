package space

import (
	"context"
	"encoding/json"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const historyLimit = 50

type (
	// GetHistory lists the changes to a space, one page at a time.
	GetHistory struct {
		eventRepo EventRepository
		groupRepo GroupRepository
	}

	HistoryResult struct {
		Members []*domain.GroupMember
		Changes []Change // newest first
		NextID  int64    // pass it to get older changes; 0 when there are none
	}

	Change struct {
		*domain.Event
		Before *Snapshot // nil for an add
		After  *Snapshot // nil for a delete
	}

	// Snapshot is a transaction or settlement as it was. Fields of the other entity stay empty. The keys are written by the transaction and settlement repositories.
	Snapshot struct {
		Amount int64 `json:"amount"`

		Type            domain.TransactionType `json:"type"`
		Description     string                 `json:"description"`
		Category        domain.Category        `json:"category"`
		TransactionDate time.Time              `json:"transaction_date"`

		FromUserID     int64     `json:"from_user_id"`
		ToUserID       int64     `json:"to_user_id"`
		SettlementDate time.Time `json:"settlement_date"`
	}
)

func NewGetHistory(eventRepo EventRepository, groupRepo GroupRepository) *GetHistory {
	return &GetHistory{eventRepo: eventRepo, groupRepo: groupRepo}
}

// Execute returns the changes older than beforeID, or the newest ones when it is 0.
func (uc *GetHistory) Execute(ctx context.Context, user *domain.User, group *domain.Group, beforeID int64) (*HistoryResult, error) {
	// validate access
	members, err := getMembers(ctx, uc.groupRepo, user, group)
	if err != nil {
		return nil, err
	}

	// get events, one extra to know whether there are more
	getList := uc.eventRepo.GetListExpense
	if group == nil {
		getList = uc.eventRepo.GetListAll
	}
	events, err := getList(ctx, user.ID, groupIDOf(group), beforeID, historyLimit+1)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get history failed", err)
	}

	result := &HistoryResult{Members: members}
	if len(events) > historyLimit {
		events = events[:historyLimit]
		result.NextID = events[historyLimit-1].ID
	}

	// read snapshots
	for _, event := range events {
		change := Change{Event: event}
		if change.Before, err = parseSnapshot(event.Before); err != nil {
			return nil, err
		}
		if change.After, err = parseSnapshot(event.After); err != nil {
			return nil, err
		}
		if change.Current() != nil {
			result.Changes = append(result.Changes, change)
		}
	}
	return result, nil
}

// Current is the entity after the change, or as it last was when the change deleted it.
func (c Change) Current() *Snapshot {
	if c.After != nil {
		return c.After
	}
	return c.Before
}

// Date is the day the money was spent or paid.
func (s Snapshot) Date() time.Time {
	if s.SettlementDate.IsZero() {
		return s.TransactionDate
	}
	return s.SettlementDate
}

func parseSnapshot(data *string) (*Snapshot, error) {
	if data == nil {
		return nil, nil
	}
	var snapshot Snapshot
	if err := json.Unmarshal([]byte(*data), &snapshot); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "read history snapshot failed", err)
	}
	return &snapshot, nil
}

package settlement

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
)

type (
	TransactionRepository interface {
		GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error)
	}

	GroupRepository interface {
		GetListMembership(ctx context.Context, groupID int64) ([]*domain.GroupMember, error)
	}

	SettlementRepository interface {
		// Create saves every settlement or none, and sets their IDs.
		Create(ctx context.Context, settlements []*domain.Settlement) error
		Update(ctx context.Context, settlementID, amount int64, date time.Time) error
		Delete(ctx context.Context, settlementID int64) error

		FindByMessage(ctx context.Context, messageID string) (*domain.Settlement, error)
		// GetListByGroup returns the group's settlements dated since or later; nil: all of them.
		GetListByGroup(ctx context.Context, groupID int64, since *time.Time) ([]*domain.Settlement, error)

		SetMessage(ctx context.Context, settlementID int64, messageID string) error
	}
)

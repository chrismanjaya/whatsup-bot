package space

import (
	"context"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
)

type (
	EventRepository interface {
		// GetListExpense returns the changes to expenses and settlements, newest first. A nil groupID returns the user's private ones; beforeID 0 starts at the newest.
		GetListExpense(ctx context.Context, userID int64, groupID *int64, beforeID int64, limit int) ([]*domain.Event, error)
	}

	GroupRepository interface {
		GetListMembership(ctx context.Context, groupID int64) ([]*domain.GroupMember, error)
	}

	SettlementRepository interface {
		// GetListByGroup returns the group's settlements dated since or later; nil: all of them.
		GetListByGroup(ctx context.Context, groupID int64, since *time.Time) ([]*domain.Settlement, error)
	}

	TransactionRepository interface {
		GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error)
		// GetListPersonal returns what the user recorded outside any group.
		GetListPersonal(ctx context.Context, userID int64, from, to time.Time, transactionType domain.TransactionType) ([]*domain.Transaction, error)
		// GetLastDayBefore returns the newest day before day with a transaction; nil when there is none.
		GetLastDayBefore(ctx context.Context, userID int64, groupID *int64, day time.Time, transactionType domain.TransactionType) (*time.Time, error)
	}

	// GroupBalance is the running balance that settle shows in WhatsApp.
	GroupBalance interface {
		Execute(ctx context.Context, group *domain.Group) (*settlement.Balance, error)
	}
)

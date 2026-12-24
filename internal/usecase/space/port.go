package space

import (
	"context"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/usecase/transaction"
)

type (
	EventRepository interface {
		// GetListExpense returns the changes to expenses and settlements, newest first. A nil groupID returns the user's private ones; beforeID 0 starts at the newest.
		GetListExpense(ctx context.Context, userID int64, groupID *int64, beforeID int64, limit int) ([]*domain.Event, error)
		// GetListAll is GetListExpense with income.
		GetListAll(ctx context.Context, userID int64, groupID *int64, beforeID int64, limit int) ([]*domain.Event, error)
	}

	GroupRepository interface {
		GetListMembership(ctx context.Context, groupID int64) ([]*domain.GroupMember, error)
	}

	SettlementRepository interface {
		// GetListByGroup returns the group's settlements dated since or later; nil: all of them.
		GetListByGroup(ctx context.Context, groupID int64, since *time.Time) ([]*domain.Settlement, error)

		// FindByID returns nil, nil when the settlement does not exist.
		FindByID(ctx context.Context, settlementID int64) (*domain.Settlement, error)
		// FindDeleted returns a deleted settlement as it last was; nil, nil when it is not deleted.
		FindDeleted(ctx context.Context, settlementID int64) (*domain.Settlement, error)
		// Restore puts a settlement from FindDeleted back.
		Restore(ctx context.Context, settlement *domain.Settlement) error
	}

	TransactionRepository interface {
		// FindByID returns nil, nil when the transaction does not exist.
		FindByID(ctx context.Context, transactionID int64) (*domain.Transaction, error)
		// FindDeleted returns a deleted transaction as it last was; nil, nil when it is not deleted.
		FindDeleted(ctx context.Context, transactionID int64) (*domain.Transaction, error)
		// Restore puts a transaction from FindDeleted back.
		Restore(ctx context.Context, transaction *domain.Transaction) error

		GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error)
		// GetListPersonal returns what the user recorded outside any group. An empty transactionType returns every type, here and below.
		GetListPersonal(ctx context.Context, userID int64, from, to time.Time, transactionType domain.TransactionType) ([]*domain.Transaction, error)
		// GetLastDayBefore returns the newest day before day with a transaction; nil when there is none.
		GetLastDayBefore(ctx context.Context, userID int64, groupID *int64, day time.Time, transactionType domain.TransactionType) (*time.Time, error)
	}

	// GroupBalance is the running balance that settle shows in WhatsApp.
	GroupBalance interface {
		Execute(ctx context.Context, group *domain.Group) (*settlement.Balance, error)
	}

	// Recorder saves an expense with the same rules as WhatsApp.
	Recorder interface {
		Execute(ctx context.Context, req transaction.RecordRequest) (*domain.Transaction, error)
	}

	// Amender changes or deletes an expense with the same rules as WhatsApp.
	Amender interface {
		Execute(ctx context.Context, req transaction.AmendRequest) (*transaction.AmendResult, error)
	}

	// SettlementRecorder saves a payment with the same rules as WhatsApp.
	SettlementRecorder interface {
		Execute(ctx context.Context, req settlement.RecordRequest) (*settlement.RecordResult, error)
	}

	// SettlementAmender changes or deletes a payment with the same rules as WhatsApp.
	SettlementAmender interface {
		Execute(ctx context.Context, req settlement.AmendRequest) (*settlement.RecordResult, error)
	}

	// CategorySuggester picks a category; it always returns a valid one.
	CategorySuggester interface {
		Execute(ctx context.Context, user *domain.User, transactionType domain.TransactionType, description string, amount int64) domain.Category
	}
)

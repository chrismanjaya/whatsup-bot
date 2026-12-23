package transaction

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
)

type (
	TransactionRepository interface {
		Create(ctx context.Context, transaction *domain.Transaction) error
		Update(ctx context.Context, transaction *domain.Transaction) error
		Delete(ctx context.Context, transactionID int64) error

		FindByMessage(ctx context.Context, messageID string) (*domain.Transaction, error)
		FindByUser(ctx context.Context, userID int64, since time.Time) ([]*domain.Transaction, error)

		GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error)
		GetLastTransactionTime(ctx context.Context, userID int64) (*time.Time, error)

		SetMessage(ctx context.Context, transactionID int64, messageID string) error
	}
)

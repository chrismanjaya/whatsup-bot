package category

import (
	"context"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/interpreter"
)

type (
	TransactionRepository interface {
		// FindLastCategory returns the category the user last gave a transaction of this type with this description; empty when there is none.
		FindLastCategory(ctx context.Context, userID int64, transactionType domain.TransactionType, description string) (domain.Category, error)
	}

	Interpreter interface {
		ParseRecords(ctx context.Context, lines []interpreter.RecordLine) ([]interpreter.RecordParse, error)
	}
)

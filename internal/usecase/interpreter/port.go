package interpreter

import (
	"context"
	"whatsupbot/internal/domain"
)

// Parser is the AI model that reads free text. Only the interpreter talks to it; usecases receive typed requests.
type Parser interface {
	ParseRecordBatch(ctx context.Context, items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error)
	ParseAmendMessage(ctx context.Context, rawMessage string, transaction *domain.Transaction) (*domain.ParsedMessage, error)
	ParseReportSummaryMessage(ctx context.Context, rawMessage string) (*domain.ParsedMessage, error)
	ParseReportDetailMessage(ctx context.Context, rawMessage string) (*domain.ParsedMessage, error)
}

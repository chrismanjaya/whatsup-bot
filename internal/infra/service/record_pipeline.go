package service

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	interpreteruc "whatsupbot/internal/usecase/interpreter"
	transactionuc "whatsupbot/internal/usecase/transaction"
)

type (
	// RecordInput is one record line from an already validated user (and group, for shared chats).
	RecordInput struct {
		UserID     int64
		GroupID    *int64
		Text       string
		ReceivedAt time.Time
		QuipVoice  *domain.QuipVoice // the sender's persona voice; nil: no quip
	}

	// RecordOutcome is the result for the input at the same position: Transaction (saved) or Err (a classified per-line failure).
	RecordOutcome struct {
		Transaction *domain.Transaction
		Quip        string
		Err         error
		Redirect    domain.MessageIntent // set when the line is not a record but asks for a summary, a list or help
	}

	recordInterpreter interface {
		ParseRecords(ctx context.Context, lines []interpreteruc.RecordLine) ([]interpreteruc.RecordParse, error)
	}

	recordSaver interface {
		Execute(ctx context.Context, req transactionuc.RecordRequest) (*domain.Transaction, error)
	}

	// RecordPipeline interprets a batch of record lines in one parser call, then saves each line through the record usecase.
	RecordPipeline struct {
		interpreter recordInterpreter
		record      recordSaver
	}
)

func NewRecordPipeline(interpreter recordInterpreter, record recordSaver) *RecordPipeline {
	return &RecordPipeline{
		interpreter: interpreter,
		record:      record,
	}
}

// Execute returns one outcome per input, in order. A non-nil error means the whole batch failed before anything was saved (e.g. constant.ErrTooManyRequests), so the caller may retry every input later.
func (p *RecordPipeline) Execute(ctx context.Context, inputs []RecordInput) ([]RecordOutcome, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	lines := make([]interpreteruc.RecordLine, 0, len(inputs))
	for _, input := range inputs {
		lines = append(lines, interpreteruc.RecordLine{
			UserID:     input.UserID,
			Text:       input.Text,
			ReceivedAt: input.ReceivedAt,
			QuipVoice:  input.QuipVoice,
		})
	}

	parses, err := p.interpreter.ParseRecords(ctx, lines)
	if err != nil {
		return nil, err
	}

	outcomes := make([]RecordOutcome, len(inputs))
	for i, input := range inputs {
		parse := parses[i]
		if parse.Err != nil {
			outcomes[i] = RecordOutcome{Err: parse.Err, Redirect: parse.Redirect}
			continue
		}

		transaction, err := p.record.Execute(ctx, transactionuc.RecordRequest{
			UserID:     input.UserID,
			GroupID:    input.GroupID,
			Draft:      *parse.Draft,
			ReceivedAt: input.ReceivedAt,
		})
		if err != nil {
			outcomes[i] = RecordOutcome{Err: err}
			continue
		}

		outcomes[i] = RecordOutcome{Transaction: transaction, Quip: parse.Quip}
	}

	return outcomes, nil
}

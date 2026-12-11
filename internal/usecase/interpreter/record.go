package interpreter

import (
	"context"
	"log/slog"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	transactionuc "whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

type (
	// RecordLine is one record line to interpret. UserID only groups lines for quip selection; it is never sent to the parser.
	RecordLine struct {
		UserID     int64
		Text       string
		ReceivedAt time.Time
		QuipVoice  *domain.QuipVoice // the sender's persona voice; nil: never a quip
	}

	// RecordParse is the outcome for the line at the same position: a Draft to save, or Err (a classified per-line failure). A line that is not a transaction but asks for a summary, a list or help also carries that Redirect.
	RecordParse struct {
		Draft    *transactionuc.TransactionDraft
		Quip     string
		Err      error
		Redirect domain.MessageIntent
	}
)

// ParseRecords interprets every line in one parser call. It returns one result per line, in order; one bad line never fails the others. A non-nil error means the whole call failed (e.g. constant.ErrTooManyRequests), so the caller may retry every line later.
func (i *Interpreter) ParseRecords(ctx context.Context, lines []RecordLine) ([]RecordParse, error) {
	if len(lines) == 0 {
		return nil, nil
	}

	// build parse items, at most one quip per user, in that user's persona voice
	quipPositions := i.selectQuipPositions(lines)
	items := make([]domain.ParseBatchItem, 0, len(lines))
	for position, line := range lines {
		item := domain.ParseBatchItem{
			Index:      position + 1,
			Text:       line.Text,
			ReceivedAt: line.ReceivedAt,
		}
		if _, needQuip := quipPositions[position]; needQuip {
			item.QuipVoice = line.QuipVoice
		}
		items = append(items, item)
	}

	// parse batch
	messages, err := i.parser.ParseRecordBatch(ctx, items)
	if err != nil {
		return nil, util.Wrap(err, "parse record batch failed")
	}

	// map parsed messages back to lines
	parsed := mapParsedByIndex(messages, len(lines))

	results := make([]RecordParse, len(lines))
	for position := range lines {
		_, needQuip := quipPositions[position]
		results[position] = toRecordParse(parsed[position], needQuip)
	}

	return results, nil
}

// selectQuipPositions picks one random line per user whose persona has a quip voice; only those items ask the parser for a quip.
func (i *Interpreter) selectQuipPositions(lines []RecordLine) map[int]struct{} {
	positionsByUser := make(map[int64][]int)
	for position, line := range lines {
		if line.QuipVoice == nil {
			continue
		}
		positionsByUser[line.UserID] = append(positionsByUser[line.UserID], position)
	}

	selected := make(map[int]struct{}, len(positionsByUser))
	for _, positions := range positionsByUser {
		selected[positions[i.pickIndex(len(positions))]] = struct{}{}
	}

	return selected
}

// parsedItem is the parser output for one line: message is nil when its index was missing or returned more than once.
type parsedItem struct {
	message *domain.ParsedMessage
	err     error
}

// mapParsedByIndex places each parsed message at position Index-1. Missing and duplicated indexes become per-line failures; out-of-range indexes are dropped.
func mapParsedByIndex(messages []*domain.ParsedMessage, size int) []parsedItem {
	counts := make([]int, size)
	items := make([]parsedItem, size)

	for _, message := range messages {
		if message == nil || message.Index < 1 || message.Index > size {
			util.LogWarn("parser returned unknown index", nil, "index", indexOf(message))
			continue
		}

		position := message.Index - 1
		counts[position]++
		items[position].message = message
	}

	for position, count := range counts {
		switch {
		case count == 0:
			items[position] = parsedItem{err: util.Wrap(constant.ErrTransactionUnparsed, "index missing from parse result")}
		case count > 1:
			items[position] = parsedItem{err: util.Wrap(constant.ErrTransactionUnparsed, "index duplicated in parse result")}
		}
	}

	return items
}

func indexOf(message *domain.ParsedMessage) int {
	if message == nil {
		return 0
	}
	return message.Index
}

func toRecordParse(item parsedItem, needQuip bool) RecordParse {
	if item.err != nil {
		return RecordParse{Err: item.err}
	}

	message := item.message
	if !message.Valid || message.TransactionMessage == nil {
		return RecordParse{
			Err:      util.Wrap(constant.ErrInvalidRequest, "message is not a financial transaction"),
			Redirect: redirectOf(message.Intent),
		}
	}

	draft, err := toDraft(message.TransactionMessage)
	if err != nil {
		return RecordParse{Err: err}
	}

	// a quip the model wrote for a line that didn't ask for one is dropped, keeping it to one per user
	quip := ""
	if needQuip {
		quip = message.Quip
	}

	return RecordParse{Draft: draft, Quip: quip}
}

// redirectOf keeps the intents another action can answer; a record or other intent has no redirect.
func redirectOf(intent domain.MessageIntent) domain.MessageIntent {
	switch intent {
	case domain.IntentSummary, domain.IntentList, domain.IntentHelp:
		return intent
	default:
		return ""
	}
}

// toDraft converts the parser's strings into a typed draft. An unknown type fails the line; an unknown category becomes other.
func toDraft(message *domain.ParsedTransactionMessage) (*transactionuc.TransactionDraft, error) {
	transactionType, err := domain.ParseTransactionType(message.Type)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInvalidTransactionType, "invalid type from parser", err)
	}

	category, err := domain.ParseCategory(message.Category)
	if err != nil {
		slog.Warn("invalid category from parser, defaulting to other", "category", message.Category, "error", err)
		category = domain.CategoryOther
	}

	return &transactionuc.TransactionDraft{
		Type:        transactionType,
		Amount:      message.Amount,
		Category:    category,
		Description: message.Description,
		Date:        parseDate(message.Date, message.DateLayout),
	}, nil
}

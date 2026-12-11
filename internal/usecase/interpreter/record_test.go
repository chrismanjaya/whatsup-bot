package interpreter

import (
	"context"
	"errors"
	"testing"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// fakeParser answers record batches with respond; the other methods answer with their own fields.
type fakeParser struct {
	received []domain.ParseBatchItem
	respond  func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error)

	amend   *domain.ParsedMessage
	summary *domain.ParsedMessage
	detail  *domain.ParsedMessage
	err     error
}

func (f *fakeParser) ParseRecordBatch(ctx context.Context, items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
	f.received = items
	return f.respond(items)
}

func (f *fakeParser) ParseAmendMessage(ctx context.Context, rawMessage string, transaction *domain.Transaction) (*domain.ParsedMessage, error) {
	return f.amend, f.err
}

func (f *fakeParser) ParseReportSummaryMessage(ctx context.Context, rawMessage string) (*domain.ParsedMessage, error) {
	return f.summary, f.err
}

func (f *fakeParser) ParseReportDetailMessage(ctx context.Context, rawMessage string) (*domain.ParsedMessage, error) {
	return f.detail, f.err
}

var (
	testVoice  = &domain.QuipVoice{Key: "frankie", Description: "test voice"}
	receivedAt = time.Date(2026, 10, 28, 9, 0, 0, 0, util.Jakarta)
)

// validParsed echoes a valid expense for index, described by desc.
func validParsed(index int, desc string) *domain.ParsedMessage {
	return &domain.ParsedMessage{
		Index: index,
		Valid: true,
		Quip:  "quip " + desc,
		TransactionMessage: &domain.ParsedTransactionMessage{
			Type:        "DB",
			Amount:      25000,
			Category:    "food",
			Description: desc,
			Date:        "2026-10-28",
			DateLayout:  "2006-01-02",
		},
	}
}

func echoAll(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
	messages := make([]*domain.ParsedMessage, 0, len(items))
	for _, item := range items {
		messages = append(messages, validParsed(item.Index, item.Text))
	}
	return messages, nil
}

func newTestInterpreter(parser *fakeParser) *Interpreter {
	i := New(parser)
	i.pickIndex = func(n int) int { return n - 1 } // deterministic: last line of each user
	return i
}

func linesFor(userIDs ...int64) []RecordLine {
	lines := make([]RecordLine, 0, len(userIDs))
	for i, userID := range userIDs {
		lines = append(lines, RecordLine{
			UserID:     userID,
			Text:       string(rune('a' + i)),
			ReceivedAt: receivedAt,
			QuipVoice:  testVoice,
		})
	}
	return lines
}

func TestParseRecordsMapsIndexesBackToLines(t *testing.T) {
	// parser answers out of order; results must still line up with lines
	parser := &fakeParser{respond: func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
		return []*domain.ParsedMessage{validParsed(3, "c"), validParsed(1, "a"), validParsed(2, "b")}, nil
	}}

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), linesFor(10, 20, 30))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for i := range results {
		got := results[i].Draft
		if got == nil || got.Description != string(rune('a'+i)) {
			t.Fatalf("result %d = %+v, want description %q", i, got, string(rune('a'+i)))
		}
	}

	for i, item := range parser.received {
		if item.Index != i+1 {
			t.Fatalf("item %d sent with index %d, want %d", i, item.Index, i+1)
		}
	}
}

func TestParseRecordsMissingAndDuplicateIndexes(t *testing.T) {
	parser := &fakeParser{respond: func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
		// 1 ok, 2 duplicated, 3 missing, 99 out of range
		return []*domain.ParsedMessage{
			validParsed(1, "a"),
			validParsed(2, "b"),
			validParsed(2, "b-again"),
			validParsed(99, "ghost"),
		}, nil
	}}

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), linesFor(1, 1, 2))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if results[0].Err != nil || results[0].Draft == nil {
		t.Fatalf("index 1 should succeed, got %+v", results[0])
	}
	for _, i := range []int{1, 2} {
		if !errors.Is(results[i].Err, constant.ErrTransactionUnparsed) {
			t.Fatalf("result %d err = %v, want ErrTransactionUnparsed", i, results[i].Err)
		}
	}
}

func TestParseRecordsConvertsEachLine(t *testing.T) {
	parser := &fakeParser{respond: func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
		notTransaction := validParsed(2, "hello")
		notTransaction.Valid = false

		badType := validParsed(3, "bad type")
		badType.TransactionMessage.Type = "XX"

		badCategory := validParsed(4, "bad category")
		badCategory.TransactionMessage.Category = "spaceships"

		noDate := validParsed(5, "no date")
		noDate.TransactionMessage.Date = ""

		return []*domain.ParsedMessage{validParsed(1, "ok"), notTransaction, badType, badCategory, noDate}, nil
	}}

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), linesFor(1, 1, 1, 1, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ok := results[0].Draft
	wantDate := time.Date(2026, 10, 28, 0, 0, 0, 0, util.Jakarta)
	if ok == nil || ok.Type != domain.Expense || ok.Amount != 25000 || ok.Category != domain.CategoryFood || ok.Date == nil || !ok.Date.Equal(wantDate) {
		t.Fatalf("valid line draft = %+v", ok)
	}
	if !errors.Is(results[1].Err, constant.ErrInvalidRequest) {
		t.Fatalf("non transaction err = %v, want ErrInvalidRequest", results[1].Err)
	}
	if !errors.Is(results[2].Err, constant.ErrInvalidTransactionType) {
		t.Fatalf("unknown type err = %v, want ErrInvalidTransactionType", results[2].Err)
	}
	if draft := results[3].Draft; draft == nil || draft.Category != domain.CategoryOther {
		t.Fatalf("unknown category draft = %+v, want category other", draft)
	}
	if draft := results[4].Draft; draft == nil || draft.Date != nil {
		t.Fatalf("no date draft = %+v, want nil date", draft)
	}
}

func TestParseRecordsWholeBatchError(t *testing.T) {
	parser := &fakeParser{respond: func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
		return nil, util.WrapStd(constant.ErrTooManyRequests, "quota", errors.New("429"))
	}}

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), linesFor(1, 2))
	if !errors.Is(err, constant.ErrTooManyRequests) || results != nil {
		t.Fatalf("got results %v err %v, want ErrTooManyRequests and no results", results, err)
	}
}

func TestParseRecordsQuipSelection(t *testing.T) {
	parser := &fakeParser{respond: echoAll}
	interpreter := New(parser) // real random picker

	userIDs := []int64{1, 2, 1, 3, 1, 2}
	for run := 0; run < 50; run++ {
		results, err := interpreter.ParseRecords(context.Background(), linesFor(userIDs...))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		askedPerUser := map[int64]int{}
		quipsPerUser := map[int64]int{}
		for i, item := range parser.received {
			if item.QuipVoice != nil {
				askedPerUser[userIDs[i]]++
			}
			// the fake parser writes a quip for every item; only the asked one may survive
			if results[i].Quip != "" {
				quipsPerUser[userIDs[i]]++
				if item.QuipVoice == nil {
					t.Fatalf("item %d kept a quip it did not ask for", i)
				}
			}
		}

		for _, userID := range []int64{1, 2, 3} {
			if askedPerUser[userID] != 1 || quipsPerUser[userID] != 1 {
				t.Fatalf("user %d asked %d quips, got %d; want exactly 1", userID, askedPerUser[userID], quipsPerUser[userID])
			}
		}
	}
}

func TestParseRecordsNoQuipWithoutVoice(t *testing.T) {
	parser := &fakeParser{respond: echoAll}

	// user 1's persona has no quips, user 2's has
	lines := linesFor(1, 1, 2)
	lines[0].QuipVoice = nil
	lines[1].QuipVoice = nil

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), lines)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for i, item := range parser.received {
		wantQuip := i == 2
		if (item.QuipVoice != nil) != wantQuip {
			t.Fatalf("item %d QuipVoice = %+v, want quip %v", i, item.QuipVoice, wantQuip)
		}
		if (results[i].Quip != "") != wantQuip {
			t.Fatalf("result %d quip = %q, want quip only for the user with a voice", i, results[i].Quip)
		}
	}
}

func TestParseRecordsRedirectsRequests(t *testing.T) {
	parser := &fakeParser{respond: func(items []domain.ParseBatchItem) ([]*domain.ParsedMessage, error) {
		notTransaction := func(index int, intent domain.MessageIntent) *domain.ParsedMessage {
			return &domain.ParsedMessage{Index: index, Intent: intent, Valid: false}
		}
		return []*domain.ParsedMessage{
			notTransaction(1, domain.IntentSummary),
			notTransaction(2, domain.IntentList),
			notTransaction(3, domain.IntentHelp),
			notTransaction(4, domain.IntentOther),
			validParsed(5, "kopi"),
		}, nil
	}}

	results, err := newTestInterpreter(parser).ParseRecords(context.Background(), linesFor(1, 1, 1, 1, 1))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []domain.MessageIntent{domain.IntentSummary, domain.IntentList, domain.IntentHelp, "", ""}
	for i, result := range results {
		if result.Redirect != want[i] {
			t.Fatalf("result %d redirect = %q, want %q", i, result.Redirect, want[i])
		}
		if i < 4 && !errors.Is(result.Err, constant.ErrInvalidRequest) {
			t.Fatalf("result %d err = %v, want ErrInvalidRequest", i, result.Err)
		}
	}
	if results[4].Draft == nil {
		t.Fatalf("record line should still parse: %+v", results[4])
	}
}

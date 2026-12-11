package service

import (
	"context"
	"errors"
	"testing"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	interpreteruc "whatsupbot/internal/usecase/interpreter"
	transactionuc "whatsupbot/internal/usecase/transaction"
	"whatsupbot/internal/util"
)

type fakeRecordInterpreter struct {
	parses []interpreteruc.RecordParse
	err    error
	got    []interpreteruc.RecordLine
}

func (f *fakeRecordInterpreter) ParseRecords(ctx context.Context, lines []interpreteruc.RecordLine) ([]interpreteruc.RecordParse, error) {
	f.got = lines
	return f.parses, f.err
}

type fakeRecordSaver struct {
	got []transactionuc.RecordRequest
}

func (f *fakeRecordSaver) Execute(ctx context.Context, req transactionuc.RecordRequest) (*domain.Transaction, error) {
	f.got = append(f.got, req)
	if req.Draft.Description == "db down" {
		return nil, util.Wrap(constant.ErrInternal, "disk full")
	}
	return &domain.Transaction{ID: int64(len(f.got)), UserID: req.UserID, Description: req.Draft.Description}, nil
}

func TestRecordPipeline(t *testing.T) {
	groupID := int64(9)
	voice := &domain.QuipVoice{Key: "frankie"}
	interpreter := &fakeRecordInterpreter{parses: []interpreteruc.RecordParse{
		{Draft: &transactionuc.TransactionDraft{Description: "kopi"}, Quip: "nice"},
		{Err: util.Wrap(constant.ErrInvalidRequest, "not a transaction")},
		{Draft: &transactionuc.TransactionDraft{Description: "db down"}},
	}}
	saver := &fakeRecordSaver{}

	inputs := []RecordInput{
		{UserID: 1, GroupID: &groupID, Text: "kopi 25k", QuipVoice: voice},
		{UserID: 2, Text: "halo"},
		{UserID: 3, Text: "x 1k"},
	}

	outcomes, err := NewRecordPipeline(interpreter, saver).Execute(context.Background(), inputs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(interpreter.got) != 3 || interpreter.got[0].QuipVoice != voice || interpreter.got[1].Text != "halo" {
		t.Fatalf("interpreter got %+v", interpreter.got)
	}
	if len(saver.got) != 2 || saver.got[0].GroupID != &groupID || saver.got[0].UserID != 1 {
		t.Fatalf("saver got %+v, want only the parsed lines, with their user and group", saver.got)
	}

	if outcomes[0].Transaction == nil || outcomes[0].Quip != "nice" {
		t.Fatalf("outcome 0 = %+v, want saved with quip", outcomes[0])
	}
	if !errors.Is(outcomes[1].Err, constant.ErrInvalidRequest) {
		t.Fatalf("outcome 1 err = %v, want the parse error", outcomes[1].Err)
	}
	if !errors.Is(outcomes[2].Err, constant.ErrInternal) {
		t.Fatalf("outcome 2 err = %v, want the save error", outcomes[2].Err)
	}
}

func TestRecordPipelinePassesWholeBatchError(t *testing.T) {
	interpreter := &fakeRecordInterpreter{err: util.Wrap(constant.ErrTooManyRequests, "quota")}
	saver := &fakeRecordSaver{}

	outcomes, err := NewRecordPipeline(interpreter, saver).Execute(context.Background(), []RecordInput{{UserID: 1, Text: "kopi 25k"}})
	if !errors.Is(err, constant.ErrTooManyRequests) || outcomes != nil || len(saver.got) != 0 {
		t.Fatalf("got %v, err %v, saved %d; want the batch error and nothing saved", outcomes, err, len(saver.got))
	}
}

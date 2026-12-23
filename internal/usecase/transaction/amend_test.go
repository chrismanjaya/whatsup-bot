package transaction

import (
	"context"
	"errors"
	"testing"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
)

func amendTarget() *domain.Transaction {
	return &domain.Transaction{
		ID:              7,
		UserID:          1,
		Description:     "kopi",
		Type:            domain.Expense,
		Amount:          25000,
		Category:        domain.CategoryFood,
		TransactionDate: *day(28),
	}
}

type fakeConfirmationRepo struct {
	fakeTransactionRepo
	byMessage map[string]*domain.Transaction
}

func (f *fakeConfirmationRepo) FindByMessage(ctx context.Context, messageID string) (*domain.Transaction, error) {
	return f.byMessage[messageID], nil
}

func TestAmendIsConfirmation(t *testing.T) {
	repo := &fakeConfirmationRepo{byMessage: map[string]*domain.Transaction{"bot-msg-1": amendTarget()}}
	uc := NewAmend(repo)

	for _, tt := range []struct {
		messageID string
		want      bool
	}{
		{messageID: "bot-msg-1", want: true},
		{messageID: "friend-msg", want: false},
		{messageID: "", want: false},
	} {
		got, err := uc.IsConfirmation(context.Background(), tt.messageID)
		if err != nil || got != tt.want {
			t.Fatalf("IsConfirmation(%q) = %v, %v; want %v", tt.messageID, got, err, tt.want)
		}
	}
}

func TestAmendUpdateKeepsUnsetFields(t *testing.T) {
	repo := &fakeTransactionRepo{}

	uc := NewAmend(repo)
	uc.now = func() time.Time { return receivedAt }

	result, err := uc.Execute(context.Background(), AmendRequest{
		User:   &domain.User{ID: 1},
		Target: amendTarget(),
		Action: AmendActionUpdate,
		Change: TransactionDraft{Amount: 30000, Date: day(27)},
	})
	if err != nil || result.Outcome != AmendOutcomeUpdated {
		t.Fatalf("got %+v, err %v; want updated", result, err)
	}

	got := result.Transaction
	if got.Amount != 30000 || !got.TransactionDate.Equal(*day(27)) {
		t.Fatalf("changed fields not applied: %+v", got)
	}
	if got.ID != 7 || got.Description != "kopi" || got.Type != domain.Expense || got.Category != domain.CategoryFood {
		t.Fatalf("unset fields changed: %+v", got)
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated %d transactions, want 1", len(repo.updated))
	}
}

func TestAmendDeleteAndNone(t *testing.T) {
	repo := &fakeTransactionRepo{}
	uc := NewAmend(repo)

	deleted, err := uc.Execute(context.Background(), AmendRequest{User: &domain.User{ID: 1}, Target: amendTarget(), Action: AmendActionDelete})
	if err != nil || deleted.Outcome != AmendOutcomeDeleted || len(repo.deleted) != 1 || repo.deleted[0] != 7 {
		t.Fatalf("delete: got %+v, err %v, deleted %v", deleted, err, repo.deleted)
	}

	none, err := uc.Execute(context.Background(), AmendRequest{User: &domain.User{ID: 1}, Target: amendTarget(), Action: AmendActionNone})
	if err != nil || none.Outcome != AmendOutcomeUnknown || len(repo.updated) != 0 {
		t.Fatalf("none: got %+v, err %v, updated %d", none, err, len(repo.updated))
	}
}

func TestAmendRejectsOtherUsersTransaction(t *testing.T) {
	repo := &fakeTransactionRepo{}

	_, err := NewAmend(repo).Execute(context.Background(), AmendRequest{
		User:   &domain.User{ID: 2},
		Target: amendTarget(),
		Action: AmendActionDelete,
	})
	if !errors.Is(err, constant.ErrNotTransactionOwner) || len(repo.deleted) != 0 {
		t.Fatalf("err = %v, deleted %v; want ErrNotTransactionOwner and nothing deleted", err, repo.deleted)
	}
}

func TestAmendUpdateValidatesChange(t *testing.T) {
	tests := []struct {
		name    string
		change  TransactionDraft
		wantErr error
	}{
		{name: "accepts today", change: TransactionDraft{Date: day(28)}},
		{name: "rejects a future date", change: TransactionDraft{Date: day(29)}, wantErr: constant.ErrFutureTransactionDate},
		{name: "accepts the maximum amount", change: TransactionDraft{Amount: maxTransactionAmount}},
		{name: "rejects an amount above the maximum", change: TransactionDraft{Amount: maxTransactionAmount + 1}, wantErr: constant.ErrInvalidTransactionAmount},
		{name: "rejects a negative amount", change: TransactionDraft{Amount: -1}, wantErr: constant.ErrInvalidTransactionAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTransactionRepo{}
			uc := NewAmend(repo)
			uc.now = func() time.Time { return receivedAt }

			_, err := uc.Execute(context.Background(), AmendRequest{
				User:   &domain.User{ID: 1},
				Target: amendTarget(),
				Action: AmendActionUpdate,
				Change: tt.change,
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if isSaved := len(repo.updated) == 1; isSaved != (tt.wantErr == nil) {
				t.Fatalf("saved = %v with err %v", isSaved, err)
			}
		})
	}
}

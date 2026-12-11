package transaction

import (
	"context"
	"errors"
	"testing"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type fakeTransactionRepo struct {
	TransactionRepository // unused methods panic if called

	created []*domain.Transaction
	updated []*domain.Transaction
	deleted []int64
	failOn  string // Create fails for this description
}

func (f *fakeTransactionRepo) Create(ctx context.Context, transaction *domain.Transaction) error {
	if transaction.Description == f.failOn {
		return errors.New("disk full")
	}
	transaction.ID = int64(len(f.created) + 1)
	f.created = append(f.created, transaction)
	return nil
}

func (f *fakeTransactionRepo) Update(ctx context.Context, transaction *domain.Transaction) error {
	f.updated = append(f.updated, transaction)
	return nil
}

func (f *fakeTransactionRepo) Delete(ctx context.Context, transactionID int64) error {
	f.deleted = append(f.deleted, transactionID)
	return nil
}

var receivedAt = time.Date(2026, 10, 28, 9, 0, 0, 0, util.Jakarta)

func day(d int) *time.Time {
	date := time.Date(2026, 10, d, 0, 0, 0, 0, util.Jakarta)
	return &date
}

func recordRequest(desc string) RecordRequest {
	return RecordRequest{
		UserID: 1,
		Draft: TransactionDraft{
			Type:        domain.Expense,
			Amount:      25000,
			Category:    domain.CategoryFood,
			Description: desc,
			Date:        day(28),
		},
		ReceivedAt: receivedAt,
	}
}

func TestRecordExecute(t *testing.T) {
	groupID := int64(9)

	tests := []struct {
		name    string
		modify  func(req *RecordRequest)
		wantErr error
		check   func(t *testing.T, got *domain.Transaction)
	}{
		{name: "saves valid draft"},
		{name: "rejects missing user", modify: func(req *RecordRequest) { req.UserID = 0 }, wantErr: constant.ErrInvalidUser},
		{name: "rejects unknown type", modify: func(req *RecordRequest) { req.Draft.Type = "XX" }, wantErr: constant.ErrInvalidTransactionType},
		{name: "rejects implausible amount", modify: func(req *RecordRequest) { req.Draft.Amount = maxTransactionAmount + 1 }, wantErr: constant.ErrInvalidTransactionAmount},
		{name: "rejects future date", modify: func(req *RecordRequest) { req.Draft.Date = day(29) }, wantErr: constant.ErrFutureTransactionDate},
		{name: "reports save failure", modify: func(req *RecordRequest) { req.Draft.Description = "db down" }, wantErr: constant.ErrInternal},
		{
			name:   "saves backdated draft",
			modify: func(req *RecordRequest) { req.Draft.Date = day(27) },
			check: func(t *testing.T, got *domain.Transaction) {
				if !got.TransactionDate.Equal(*day(27)) {
					t.Fatalf("date = %v, want 27 Oct", got.TransactionDate)
				}
			},
		},
		{
			name:   "no date uses received day",
			modify: func(req *RecordRequest) { req.Draft.Date = nil },
			check: func(t *testing.T, got *domain.Transaction) {
				if !got.TransactionDate.Equal(receivedAt) {
					t.Fatalf("date = %v, want received time", got.TransactionDate)
				}
			},
		},
		{
			name:   "unknown category becomes other",
			modify: func(req *RecordRequest) { req.Draft.Category = "spaceships" },
			check: func(t *testing.T, got *domain.Transaction) {
				if got.Category != domain.CategoryOther {
					t.Fatalf("category = %q, want other", got.Category)
				}
			},
		},
		{
			name:   "group record is shared",
			modify: func(req *RecordRequest) { req.GroupID = &groupID },
			check: func(t *testing.T, got *domain.Transaction) {
				if !got.IsShared || got.GroupID == nil || *got.GroupID != groupID {
					t.Fatalf("got shared=%v group=%v, want shared in group %d", got.IsShared, got.GroupID, groupID)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTransactionRepo{failOn: "db down"}
			req := recordRequest("kopi")
			if tt.modify != nil {
				tt.modify(&req)
			}

			got, err := NewRecord(repo).Execute(context.Background(), req)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || got != nil {
					t.Fatalf("got %+v, err %v; want %v", got, err, tt.wantErr)
				}
				return
			}

			if err != nil || got == nil || len(repo.created) != 1 {
				t.Fatalf("got %+v, err %v; want one saved transaction", got, err)
			}
			if tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}

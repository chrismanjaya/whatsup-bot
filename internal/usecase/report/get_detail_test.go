package report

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

	total      int
	gotLimit   int
	gotOffset  int
	gotGroupID *int64
}

func (f *fakeTransactionRepo) GetListByPeriod(ctx context.Context, userID int64, groupID *int64, from, to time.Time, transactionType domain.TransactionType, limit, offset int) ([]*domain.Transaction, int, error) {
	f.gotLimit, f.gotOffset, f.gotGroupID = limit, offset, groupID

	var transactions []*domain.Transaction
	for i := offset; i < f.total && (limit < 0 || i < offset+limit); i++ {
		transactions = append(transactions, &domain.Transaction{ID: int64(i + 1), UserID: userID, Type: domain.Expense, Amount: 1000})
	}
	return transactions, f.total, nil
}

func october() domain.TransactionPeriod {
	return domain.TransactionPeriod{
		Start: time.Date(2026, 10, 1, 0, 0, 0, 0, util.Jakarta),
		End:   time.Date(2026, 10, 28, 0, 0, 0, 0, util.Jakarta),
	}
}

func TestGetDetailPages(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		wantOffset int
		wantPage   int
		wantStart  int
		wantEnd    int
	}{
		{name: "first page", page: 1, wantOffset: 0, wantPage: 1, wantStart: 1, wantEnd: 10},
		{name: "last partial page", page: 3, wantOffset: 20, wantPage: 3, wantStart: 21, wantEnd: 25},
		{name: "page below one is the first page", page: 0, wantOffset: 0, wantPage: 1, wantStart: 1, wantEnd: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTransactionRepo{total: 25}
			got, err := NewGetDetail(repo, nil).Execute(context.Background(), DetailRequest{
				User:   &domain.User{ID: 1},
				Period: october(),
				Page:   tt.page,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.gotOffset != tt.wantOffset || repo.gotLimit != DetailPageSize {
				t.Fatalf("queried offset %d limit %d, want offset %d limit %d", repo.gotOffset, repo.gotLimit, tt.wantOffset, DetailPageSize)
			}
			if got.Page.CurrentPage != tt.wantPage || got.Page.TotalPage != 3 || got.Page.Start != tt.wantStart || got.Page.End != tt.wantEnd {
				t.Fatalf("page = %+v", got.Page)
			}
		})
	}
}

func TestGetDetailValidatesRequest(t *testing.T) {
	tooLong := october()
	tooLong.End = tooLong.Start.AddDate(0, 4, 0)

	tests := []struct {
		name    string
		req     DetailRequest
		total   int
		wantErr error
	}{
		{name: "no user", req: DetailRequest{Period: october()}, wantErr: constant.ErrInvalidUser},
		{name: "no period", req: DetailRequest{User: &domain.User{ID: 1}}, wantErr: constant.ErrUnclearReportPeriod},
		{name: "period too long", req: DetailRequest{User: &domain.User{ID: 1}, Period: tooLong}, wantErr: constant.ErrInvalidReportPeriodRange},
		{name: "nothing found", req: DetailRequest{User: &domain.User{ID: 1}, Period: october()}, wantErr: constant.ErrReportNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewGetDetail(&fakeTransactionRepo{total: tt.total}, nil).Execute(context.Background(), tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetSummaryScopesToGroupAndType(t *testing.T) {
	repo := &fakeTransactionRepo{total: 3}
	group := &domain.Group{ID: 9}

	got, err := NewGetSummary(repo, nil).Execute(context.Background(), SummaryRequest{
		User:   &domain.User{ID: 1},
		Group:  group,
		Period: october(),
		Type:   domain.Expense,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.gotGroupID == nil || *repo.gotGroupID != 9 {
		t.Fatalf("queried group %v, want 9", repo.gotGroupID)
	}
	if got.ExpenseInfo.Total != 3000 || got.ExpenseInfo.Count != 3 {
		t.Fatalf("expense info = %+v", got.ExpenseInfo)
	}
}

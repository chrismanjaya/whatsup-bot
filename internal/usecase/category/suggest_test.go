package category

import (
	"context"
	"errors"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/interpreter"
	"whatsupbot/internal/usecase/transaction"
)

type fakeRepo struct {
	last domain.Category
	err  error
}

func (f fakeRepo) FindLastCategory(context.Context, int64, domain.TransactionType, string) (domain.Category, error) {
	return f.last, f.err
}

type fakeInterpreter struct {
	category domain.Category
	err      error
	delay    time.Duration
	calls    int
}

func (f *fakeInterpreter) ParseRecords(ctx context.Context, lines []interpreter.RecordLine) ([]interpreter.RecordParse, error) {
	f.calls++
	if deadline, ok := ctx.Deadline(); !ok || time.Until(deadline) < 10*time.Second {
		return nil, errors.New("gemini refuses short deadlines")
	}
	time.Sleep(f.delay)
	if f.err != nil {
		return nil, f.err
	}
	return []interpreter.RecordParse{{Draft: &transaction.TransactionDraft{Category: f.category}}}, nil
}

func TestSuggest(t *testing.T) {
	tests := []struct {
		name  string
		repo  fakeRepo
		ai    *fakeInterpreter
		want  domain.Category
		calls int
	}{
		{"used before", fakeRepo{last: domain.CategoryHobby}, &fakeInterpreter{category: domain.CategoryFood}, domain.CategoryHobby, 0},
		{"new", fakeRepo{}, &fakeInterpreter{category: domain.CategoryFood}, domain.CategoryFood, 1},
		{"lookup fails", fakeRepo{err: errors.New("db")}, &fakeInterpreter{category: domain.CategoryFood}, domain.CategoryFood, 1},
		{"ai fails", fakeRepo{}, &fakeInterpreter{err: errors.New("quota")}, domain.CategoryOther, 1},
		{"ai invents one", fakeRepo{}, &fakeInterpreter{category: "bribes"}, domain.CategoryOther, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewSuggest(tt.repo, tt.ai).Execute(context.Background(), &domain.User{ID: 1}, domain.Expense, "kopi", 25000)
			if got != tt.want || tt.ai.calls != tt.calls {
				t.Fatalf("got %s after %d calls, want %s after %d", got, tt.ai.calls, tt.want, tt.calls)
			}
		})
	}

	if got := NewSuggest(fakeRepo{}, nil).Execute(context.Background(), &domain.User{ID: 1}, domain.Expense, "kopi", 1); got != domain.CategoryOther {
		t.Fatalf("without ai: %s", got)
	}
}

func TestSuggestDoesNotWaitForASlowAI(t *testing.T) {
	uc := NewSuggest(fakeRepo{}, &fakeInterpreter{category: domain.CategoryFood, delay: time.Second})
	uc.maxWait = 10 * time.Millisecond

	started := time.Now()
	got := uc.Execute(context.Background(), &domain.User{ID: 1}, domain.Expense, "kopi", 1)
	if got != domain.CategoryOther || time.Since(started) > 500*time.Millisecond {
		t.Fatalf("got %s after %s", got, time.Since(started))
	}
}

func TestSuggestLimitsCalls(t *testing.T) {
	ai := &fakeInterpreter{category: domain.CategoryFood}
	uc := NewSuggest(fakeRepo{}, ai)
	now := time.Now()
	uc.now = func() time.Time { return now }
	ask := func() domain.Category {
		return uc.Execute(context.Background(), &domain.User{ID: 1}, domain.Expense, "kopi", 1)
	}

	for range callLimit {
		ask()
	}
	if got := ask(); got != domain.CategoryOther || ai.calls != callLimit {
		t.Fatalf("over the limit: %s after %d calls", got, ai.calls)
	}
	now = now.Add(callWindow)
	if got := ask(); got != domain.CategoryFood {
		t.Fatalf("a minute later: %s", got)
	}
}

package category

import (
	"context"
	"fmt"
	"sync"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/interpreter"
	"whatsupbot/internal/util"
)

const (
	// maxWait is how long saving an expense may wait for the AI
	maxWait = 5 * time.Second
	// callTimeout ends the call itself. Gemini refuses requests with a deadline under 10 seconds, so it can't be maxWait
	callTimeout = 15 * time.Second

	// the bot and the website share one free quota, so the website keeps to a small part of it
	callLimit  = 4
	callWindow = time.Minute
)

// Suggest picks a category: the one the user last used for the same description, else the AI's, else other.
type Suggest struct {
	transactionRepo TransactionRepository
	interpreter     Interpreter // nil: no AI
	maxWait         time.Duration
	now             func() time.Time

	mu    sync.Mutex
	calls []time.Time // AI calls in the last callWindow
}

func NewSuggest(transactionRepo TransactionRepository, interpreter Interpreter) *Suggest {
	return &Suggest{
		transactionRepo: transactionRepo,
		interpreter:     interpreter,
		maxWait:         maxWait,
		now:             time.Now,
	}
}

// Execute never fails: an expense is worth saving without a good category.
func (uc *Suggest) Execute(ctx context.Context, user *domain.User, transactionType domain.TransactionType, description string, amount int64) domain.Category {
	// reuse the last category
	last, err := uc.transactionRepo.FindLastCategory(ctx, user.ID, transactionType, description)
	if err != nil {
		util.LogWarn("find last category failed", err)
	}
	if last.Valid() {
		return last
	}

	// ask the AI
	if uc.interpreter == nil || !uc.takeCall() {
		return domain.CategoryOther
	}
	return uc.ask(ctx, description, amount)
}

func (uc *Suggest) ask(ctx context.Context, description string, amount int64) domain.Category {
	answer := make(chan domain.Category, 1) // buffered, so a late answer has somewhere to go
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), callTimeout)
		defer cancel()

		results, err := uc.interpreter.ParseRecords(ctx, []interpreter.RecordLine{{
			Text:       fmt.Sprintf("%s %d", description, amount),
			ReceivedAt: uc.now(),
		}})
		if err != nil || len(results) != 1 || results[0].Draft == nil || !results[0].Draft.Category.Valid() {
			answer <- domain.CategoryOther
			return
		}
		answer <- results[0].Draft.Category
	}()

	select {
	case category := <-answer:
		return category
	case <-time.After(uc.maxWait):
	case <-ctx.Done():
	}
	return domain.CategoryOther
}

// takeCall reports whether another AI call fits the limit, and counts it.
func (uc *Suggest) takeCall() bool {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	now := uc.now()
	for len(uc.calls) > 0 && now.Sub(uc.calls[0]) >= callWindow {
		uc.calls = uc.calls[1:]
	}
	if len(uc.calls) >= callLimit {
		return false
	}
	uc.calls = append(uc.calls, now)
	return true
}

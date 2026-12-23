package settlement

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// Split shows what each member spent this month, next to the running balance.
type Split struct {
	balance         *GetBalance
	transactionRepo TransactionRepository
	now             func() time.Time
}

func NewSplit(balance *GetBalance, transactionRepo TransactionRepository) *Split {
	return &Split{
		balance:         balance,
		transactionRepo: transactionRepo,
		now:             time.Now,
	}
}

type (
	SplitResult struct {
		MonthExpenses []MemberExpense
		MonthTotal    int64
		Balance       *Balance
	}

	MemberExpense struct {
		User   *domain.User
		Amount int64
	}
)

func (uc *Split) Execute(ctx context.Context, group *domain.Group) (*SplitResult, error) {
	// get balance
	balance, err := uc.balance.Execute(ctx, group)
	if err != nil {
		return nil, util.Wrap(err, "get balance failed")
	}

	// get this month's expenses
	today := uc.now().In(util.Jakarta)
	startOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, util.Jakarta)
	expenses, _, err := uc.transactionRepo.GetListByPeriod(ctx, 0, &group.ID, startOfMonth, today, domain.Expense, noLimit, 0)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get month expenses failed", err)
	}

	spent := make(map[int64]int64, len(balance.Members))
	for _, expense := range expenses {
		spent[expense.UserID] += expense.Amount
	}

	result := &SplitResult{Balance: balance}
	for _, member := range balance.Members {
		amount := spent[member.User.ID]
		result.MonthExpenses = append(result.MonthExpenses, MemberExpense{User: member.User, Amount: amount})
		result.MonthTotal += amount
	}
	return result, nil
}

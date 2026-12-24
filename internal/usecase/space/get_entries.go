package space

import (
	"context"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// noLimit asks the repository for every row.
const noLimit = -1

type (
	// GetEntries lists the expenses and settlements of a space in a period, and the income of the private space.
	GetEntries struct {
		groupRepo       GroupRepository
		settlementRepo  SettlementRepository
		transactionRepo TransactionRepository
	}

	EntriesResult struct {
		Members     []*domain.GroupMember
		Expenses    []Expense            // oldest first; with income in the private space
		Settlements []*domain.Settlement // oldest first
		PreviousDay *time.Time           // the newest day before the period with an expense or settlement; nil when there is none
	}
)

func NewGetEntries(
	groupRepo GroupRepository,
	settlementRepo SettlementRepository,
	transactionRepo TransactionRepository,
) *GetEntries {
	return &GetEntries{
		groupRepo:       groupRepo,
		settlementRepo:  settlementRepo,
		transactionRepo: transactionRepo,
	}
}

func (uc *GetEntries) Execute(ctx context.Context, user *domain.User, group *domain.Group, period domain.TransactionPeriod) (*EntriesResult, error) {
	// validate access
	members, err := getMembers(ctx, uc.groupRepo, user, group)
	if err != nil {
		return nil, err
	}

	// get expenses
	transactions, err := uc.getTransactions(ctx, user, group, period)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get expenses failed", err)
	}
	result := &EntriesResult{Members: members, Expenses: make([]Expense, 0, len(transactions))}
	for _, transaction := range transactions {
		result.Expenses = append(result.Expenses, newExpense(transaction, members, user, group))
	}

	// find older expenses
	result.PreviousDay, err = uc.transactionRepo.GetLastDayBefore(ctx, user.ID, groupIDOf(group), period.Start, typeIn(group))
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find older expenses failed", err)
	}
	if group == nil {
		return result, nil
	}

	// get settlements
	settlements, err := uc.settlementRepo.GetListByGroup(ctx, group.ID, nil)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get settlements failed", err)
	}
	for _, s := range settlements {
		day := dayOf(s.SettlementDate)
		switch {
		case day > dayOf(period.End):
		case day >= dayOf(period.Start):
			result.Settlements = append(result.Settlements, s)
		case result.PreviousDay == nil || day > dayOf(*result.PreviousDay):
			result.PreviousDay = &s.SettlementDate
		}
	}
	return result, nil
}

func (uc *GetEntries) getTransactions(ctx context.Context, user *domain.User, group *domain.Group, period domain.TransactionPeriod) ([]*domain.Transaction, error) {
	if group == nil {
		return uc.transactionRepo.GetListPersonal(ctx, user.ID, period.Start, period.End, typeIn(group))
	}
	transactions, _, err := uc.transactionRepo.GetListByPeriod(ctx, user.ID, &group.ID, period.Start, period.End, typeIn(group), noLimit, 0)
	return transactions, err
}

package transaction

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type Split struct {
	groupRepo       GroupRepository
	transactionRepo TransactionRepository
	userRepo        UserRepository

	geminiClient GeminiClient
}

func NewSplit(
	groupRepo GroupRepository,
	transactionRepo TransactionRepository,
	userRepo UserRepository,
	geminiClient GeminiClient,
) *Split {
	return &Split{
		groupRepo:       groupRepo,
		transactionRepo: transactionRepo,
		userRepo:        userRepo,
		geminiClient:    geminiClient,
	}
}

type (
	SplitResult struct {
		MemberShares []MemberShare
		Settlements  []Settlement // who pays whom, with the fewest transfers
		Total        int64        // total amount
		Share        int64        // total amount per member
	}

	MemberShare struct {
		Name  string
		Spent int64
		// Balance is Spent minus the member's fair share: negative means the
		// member still has to pay, positive means they get money back.
		Balance int64
	}

	Settlement struct {
		From   string
		To     string
		Amount int64
	}
)

func (uc *Split) Execute(ctx context.Context, group *domain.Group) (*SplitResult, error) {
	// validate group
	isValidGroup, groupID := ValidateGroup(group)
	if !isValidGroup {
		return nil, util.Wrap(constant.ErrInvalidGroup, "invalid group")
	}

	// get members
	members, err := uc.groupRepo.GetListMember(ctx, groupID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get list members failed", err)
	}

	if len(members) == 0 {
		return nil, util.Wrap(constant.ErrInvalidGroup, "invalid members")
	}

	// find transactions
	groupTransactions, err := uc.transactionRepo.FindByGroup(ctx, groupID, util.GetStartOfMonth())
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "fetch transactions failed", err)
	}

	if len(groupTransactions) == 0 {
		return nil, util.Wrap(constant.ErrTransactionNotFound, "transaction not found")
	}

	return doSplitTransaction(groupTransactions, members)
}

func doSplitTransaction(groupTransactions []*domain.Transaction, members []*domain.User) (*SplitResult, error) {
	memberExpenses := make(map[int64]int64, len(members))
	isMember := make(map[int64]bool, len(members))
	for _, member := range members {
		isMember[member.ID] = true
	}

	var totalExpenses int64
	for _, transaction := range groupTransactions {
		if transaction == nil || transaction.Type != domain.Expense || !isMember[transaction.UserID] {
			continue
		}

		memberExpenses[transaction.UserID] += transaction.Amount
		totalExpenses += transaction.Amount
	}

	// fair share per member; the remainder of an uneven split is spread one
	// rupiah at a time so balances always sum to exactly zero
	var (
		totalMember = int64(len(members))
		share       = totalExpenses / totalMember
		remainder   = totalExpenses % totalMember
	)

	memberShares := make([]MemberShare, 0, len(members))
	balances := make([]int64, 0, len(members))
	for i, member := range members {
		fairShare := share
		if int64(i) < remainder {
			fairShare++
		}

		balance := memberExpenses[member.ID] - fairShare
		balances = append(balances, balance)
		memberShares = append(memberShares, MemberShare{
			Name:    member.Name,
			Spent:   memberExpenses[member.ID],
			Balance: balance,
		})
	}

	transfers := settle(balances)
	settlements := make([]Settlement, 0, len(transfers))
	for _, t := range transfers {
		settlements = append(settlements, Settlement{
			From:   members[t.from].Name,
			To:     members[t.to].Name,
			Amount: t.amount,
		})
	}

	return &SplitResult{
		MemberShares: memberShares,
		Settlements:  settlements,
		Total:        totalExpenses,
		Share:        share,
	}, nil
}

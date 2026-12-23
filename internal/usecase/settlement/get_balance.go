package settlement

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// noLimit asks the repository for every row.
const noLimit = -1

var (
	// open ends of a period, for a group whose balance counts everything
	firstDay = time.Date(1, 1, 1, 0, 0, 0, 0, util.Jakarta)
	lastDay  = time.Date(9999, 12, 31, 0, 0, 0, 0, util.Jakarta)
)

type GetBalance struct {
	groupRepo       GroupRepository
	settlementRepo  SettlementRepository
	transactionRepo TransactionRepository
}

func NewGetBalance(
	groupRepo GroupRepository,
	settlementRepo SettlementRepository,
	transactionRepo TransactionRepository,
) *GetBalance {
	return &GetBalance{
		groupRepo:       groupRepo,
		settlementRepo:  settlementRepo,
		transactionRepo: transactionRepo,
	}
}

type (
	// Balance is what every member of a group owes or is owed, counting expenses and settlements dated Since or later.
	Balance struct {
		Since     *time.Time // nil: counts everything
		Members   []MemberBalance
		Transfers []Transfer // who pays whom to settle everyone, with the fewest payments
	}

	MemberBalance struct {
		User *domain.User
		// Amount is negative when the member still has to pay, positive when they get money back.
		Amount int64
	}

	Transfer struct {
		From   *domain.User
		To     *domain.User
		Amount int64
	}
)

func (uc *GetBalance) Execute(ctx context.Context, group *domain.Group) (*Balance, error) {
	// validate group
	if group == nil || group.ID <= 0 {
		return nil, util.Wrap(constant.ErrGroupChatOnly, "no group")
	}

	// get members
	members, err := uc.groupRepo.GetListMembership(ctx, group.ID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get group members failed", err)
	}
	if len(members) == 0 {
		return nil, util.Wrap(constant.ErrInvalidGroup, "group has no members")
	}

	// get expenses
	from := firstDay
	if group.BalanceSince != nil {
		from = *group.BalanceSince
	}
	expenses, _, err := uc.transactionRepo.GetListByPeriod(ctx, 0, &group.ID, from, lastDay, domain.Expense, noLimit, 0)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get group expenses failed", err)
	}

	// get settlements
	settlements, err := uc.settlementRepo.GetListByGroup(ctx, group.ID, group.BalanceSince)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get group settlements failed", err)
	}

	balance := calculate(members, expenses, settlements)
	balance.Since = group.BalanceSince
	return balance, nil
}

// calculate divides each expense equally between the members who share it, then applies the settlements. The amounts always sum to exactly zero.
func calculate(members []*domain.GroupMember, expenses []*domain.Transaction, settlements []*domain.Settlement) *Balance {
	amounts := make([]int64, len(members))
	position := make(map[int64]int, len(members))
	for i, member := range members {
		position[member.User.ID] = i
	}

	for _, expense := range expenses {
		payer, isMember := position[expense.UserID]
		if !isMember {
			continue
		}

		// everyone who was in the split by then shares it; the payer always does
		var sharers []int
		for i, member := range members {
			if i != payer && isSharing(member, expense.TransactionDate) {
				sharers = append(sharers, i)
			}
		}

		// the payer absorbs the remainder of an uneven split
		share := expense.Amount / int64(len(sharers)+1)
		for _, i := range sharers {
			amounts[i] -= share
			amounts[payer] += share
		}
	}

	for _, settlement := range settlements {
		from, isFromMember := position[settlement.FromUserID]
		to, isToMember := position[settlement.ToUserID]
		if !isFromMember || !isToMember {
			continue
		}
		amounts[from] += settlement.Amount
		amounts[to] -= settlement.Amount
	}

	balance := &Balance{Members: make([]MemberBalance, 0, len(members))}
	for i, member := range members {
		balance.Members = append(balance.Members, MemberBalance{User: member.User, Amount: amounts[i]})
	}
	for _, t := range settle(amounts) {
		balance.Transfers = append(balance.Transfers, Transfer{
			From:   members[t.from].User,
			To:     members[t.to].User,
			Amount: t.amount,
		})
	}
	return balance
}

// isSharing reports whether member shares an expense made on date: from the calendar day they joined the split on.
func isSharing(member *domain.GroupMember, date time.Time) bool {
	return member.SplitFrom == nil || dayOf(date) >= dayOf(*member.SplitFrom)
}

// dayOf is the calendar day in Jakarta, in a form that sorts by date.
func dayOf(date time.Time) string {
	return date.In(util.Jakarta).Format(time.DateOnly)
}

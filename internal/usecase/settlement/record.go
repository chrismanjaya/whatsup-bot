package settlement

import (
	"context"
	"strings"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// maxSettlementAmount rejects amounts no payment plausibly reaches (IDR 10 billion), like transactions do.
const maxSettlementAmount int64 = 10_000_000_000

type Record struct {
	balance        *GetBalance
	settlementRepo SettlementRepository
}

func NewRecord(balance *GetBalance, settlementRepo SettlementRepository) *Record {
	return &Record{
		balance:        balance,
		settlementRepo: settlementRepo,
	}
}

type (
	// RecordRequest saves a payment between User and another member of Group.
	RecordRequest struct {
		User       *domain.User
		Group      *domain.Group
		Amount     int64 // ignored when IsAll
		IsAll      bool  // the full amount owed, to everyone User owes unless Member names one person
		IsReceived bool  // Member paid User, instead of User paying Member
		Member     MemberRef
		ReceivedAt time.Time
	}

	// MemberRef names the other member. Empty: whoever the balance says it is.
	MemberRef struct {
		UserID int64    // picked on the website
		JIDs   []string // the mentioned member; every ID WhatsApp knows them by
		Name   string   // as typed, when nobody was mentioned
	}

	RecordResult struct {
		Settlements []SettlementDetail
		Balance     *Balance // after the settlements
	}

	SettlementDetail struct {
		Settlement *domain.Settlement
		From       *domain.User
		To         *domain.User
	}
)

func (r MemberRef) isEmpty() bool {
	return r.UserID == 0 && len(r.JIDs) == 0 && r.Name == ""
}

func (uc *Record) Execute(ctx context.Context, req RecordRequest) (*RecordResult, error) {
	// validate request
	if req.User == nil || req.User.ID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}
	if !req.IsAll && !isValidAmount(req.Amount) {
		return nil, util.Wrap(constant.ErrInvalidTransactionAmount, "amount out of range")
	}

	// get balance
	balance, err := uc.balance.Execute(ctx, req.Group)
	if err != nil {
		return nil, util.Wrap(err, "get balance failed")
	}

	// decide who pays whom
	transfers, err := toTransfers(req, balance)
	if err != nil {
		return nil, err
	}

	// save settlements
	result := &RecordResult{}
	settlements := make([]*domain.Settlement, 0, len(transfers))
	for _, transfer := range transfers {
		settlement := &domain.Settlement{
			GroupID:        req.Group.ID,
			FromUserID:     transfer.From.ID,
			ToUserID:       transfer.To.ID,
			Amount:         transfer.Amount,
			SettlementDate: req.ReceivedAt,
			RecordedBy:     req.User.ID,
		}
		settlements = append(settlements, settlement)
		result.Settlements = append(result.Settlements, SettlementDetail{
			Settlement: settlement,
			From:       transfer.From,
			To:         transfer.To,
		})
	}
	if err := uc.settlementRepo.Create(ctx, settlements); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "create settlements failed", err)
	}

	// get the balance left
	if result.Balance, err = uc.balance.Execute(ctx, req.Group); err != nil {
		return nil, util.Wrap(err, "get balance left failed")
	}

	return result, nil
}

// UpdateMessageID links the settlement to its confirmation message, so a reply to it can change the settlement.
func (uc *Record) UpdateMessageID(ctx context.Context, settlementID int64, messageID string) error {
	if err := uc.settlementRepo.SetMessage(ctx, settlementID, messageID); err != nil {
		return util.Wrap(err, "update settlement message id failed")
	}

	return nil
}

// toTransfers turns the request into payments, using the balance for whatever it leaves out.
func toTransfers(req RecordRequest, balance *Balance) ([]Transfer, error) {
	user, err := findUser(balance, req.User.ID)
	if err != nil {
		return nil, err
	}

	var member *domain.User
	if !req.Member.isEmpty() {
		if member, err = findMember(balance, req.Member); err != nil {
			return nil, err
		}
		if member.ID == user.ID {
			return nil, util.Wrap(constant.ErrMemberNotFound, "settlement with oneself")
		}
	}

	// a named member and amount is recorded as told, even when it is more than what is owed
	if member != nil && !req.IsAll {
		from, to := user, member
		if req.IsReceived {
			from, to = member, user
		}
		return []Transfer{{From: from, To: to, Amount: req.Amount}}, nil
	}

	// take what the balance says is owed
	var owed []Transfer
	for _, transfer := range balance.Transfers {
		mine, other := transfer.From, transfer.To
		if req.IsReceived {
			mine, other = transfer.To, transfer.From
		}
		if mine.ID == user.ID && (member == nil || other.ID == member.ID) {
			owed = append(owed, transfer)
		}
	}

	switch {
	case len(owed) == 0:
		return nil, util.Wrap(constant.ErrNothingToSettle, "nothing owed")
	case req.IsAll:
		return owed, nil
	case len(owed) > 1:
		return nil, util.Wrap(constant.ErrUnclearSettlementMember, "more than one member to pay")
	default:
		owed[0].Amount = req.Amount
		return owed, nil
	}
}

func findUser(balance *Balance, userID int64) (*domain.User, error) {
	for _, member := range balance.Members {
		if member.User.ID == userID {
			return member.User, nil
		}
	}
	return nil, util.Wrap(constant.ErrMemberNotFound, "user is not a member")
}

// findMember looks the member up by ID or mention, else by full name, else by first name. A name that fits two members is unclear.
func findMember(balance *Balance, ref MemberRef) (*domain.User, error) {
	if ref.UserID != 0 {
		return findUser(balance, ref.UserID)
	}

	if len(ref.JIDs) > 0 {
		for _, member := range balance.Members {
			for _, jid := range ref.JIDs {
				if member.User.JID == jid {
					return member.User, nil
				}
			}
		}
		return nil, util.Wrap(constant.ErrMemberNotFound, "mentioned user is not a member")
	}

	for _, matches := range []func(name string) bool{
		func(name string) bool { return strings.EqualFold(name, ref.Name) },
		func(name string) bool {
			words := strings.Fields(name)
			return len(words) > 0 && strings.EqualFold(words[0], ref.Name)
		},
	} {
		var found []*domain.User
		for _, member := range balance.Members {
			if matches(member.User.Name) {
				found = append(found, member.User)
			}
		}
		switch len(found) {
		case 0:
			continue
		case 1:
			return found[0], nil
		default:
			return nil, util.Wrap(constant.ErrUnclearSettlementMember, "name fits more than one member")
		}
	}

	return nil, util.Wrap(constant.ErrMemberNotFound, "no member with that name")
}

func isValidAmount(amount int64) bool {
	return amount > 0 && amount <= maxSettlementAmount
}

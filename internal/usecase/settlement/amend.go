package settlement

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// Amend changes the amount of a settlement, or deletes it.
type Amend struct {
	balance        *GetBalance
	settlementRepo SettlementRepository
}

func NewAmend(balance *GetBalance, settlementRepo SettlementRepository) *Amend {
	return &Amend{
		balance:        balance,
		settlementRepo: settlementRepo,
	}
}

// AmendRequest changes the settlement whose confirmation is MessageID. User must have recorded it, in Group.
type AmendRequest struct {
	User      *domain.User
	Group     *domain.Group
	MessageID string
	Amount    int64 // ignored when IsDelete
	IsDelete  bool
}

// IsConfirmation reports whether messageID is the bot's confirmation of a settlement.
func (uc *Amend) IsConfirmation(ctx context.Context, messageID string) (bool, error) {
	if messageID == "" {
		return false, nil
	}

	settlement, err := uc.settlementRepo.FindByMessage(ctx, messageID)
	if err != nil {
		return false, util.WrapStd(constant.ErrInternal, "lookup settlement failed", err)
	}

	return settlement != nil, nil
}

// Execute returns the settlement as it is now (none after a delete), and the balance left.
func (uc *Amend) Execute(ctx context.Context, req AmendRequest) (*RecordResult, error) {
	target, err := uc.apply(ctx, req)
	if err != nil {
		return nil, err
	}

	balance, err := uc.balance.Execute(ctx, req.Group)
	if err != nil {
		return nil, util.Wrap(err, "get balance left failed")
	}

	result := &RecordResult{Balance: balance}
	if req.IsDelete {
		return result, nil
	}

	from, err := findUser(balance, target.FromUserID)
	if err != nil {
		return nil, err
	}
	to, err := findUser(balance, target.ToUserID)
	if err != nil {
		return nil, err
	}
	result.Settlements = []SettlementDetail{{Settlement: target, From: from, To: to}}

	return result, nil
}

func (uc *Amend) apply(ctx context.Context, req AmendRequest) (*domain.Settlement, error) {
	// find settlement
	target, err := uc.settlementRepo.FindByMessage(ctx, req.MessageID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "lookup settlement failed", err)
	}
	if target == nil {
		return nil, util.Wrap(constant.ErrSettlementNotFound, "settlement not found")
	}

	// validate access
	if req.Group == nil || req.Group.ID != target.GroupID {
		return nil, util.Wrap(constant.ErrInvalidGroup, "settlement belongs to another group")
	}
	if req.User == nil || req.User.ID != target.RecordedBy {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the recorder can change a settlement")
	}

	// apply change
	if req.IsDelete {
		if err := uc.settlementRepo.Delete(ctx, target.ID); err != nil {
			return nil, util.WrapStd(constant.ErrInternal, "delete settlement failed", err)
		}
		return target, nil
	}

	if !isValidAmount(req.Amount) {
		return nil, util.Wrap(constant.ErrInvalidTransactionAmount, "amount out of range")
	}
	if err := uc.settlementRepo.UpdateAmount(ctx, target.ID, req.Amount); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "update settlement failed", err)
	}
	target.Amount = req.Amount

	return target, nil
}

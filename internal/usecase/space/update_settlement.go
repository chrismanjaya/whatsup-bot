package space

import (
	"context"
	"time"

	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

// UpdateSettlement changes a payment the user recorded. Who paid whom stays: a payment between others is a new one.
type UpdateSettlement struct {
	groupRepo      GroupRepository
	settlementRepo SettlementRepository
	amender        SettlementAmender
}

func NewUpdateSettlement(groupRepo GroupRepository, settlementRepo SettlementRepository, amender SettlementAmender) *UpdateSettlement {
	return &UpdateSettlement{groupRepo: groupRepo, settlementRepo: settlementRepo, amender: amender}
}

func (uc *UpdateSettlement) Execute(ctx context.Context, user *domain.User, group *domain.Group, id, amount int64, date, now time.Time) error {
	// validate access
	target, err := getOwnSettlement(ctx, uc.groupRepo, uc.settlementRepo, user, group, id)
	if err != nil {
		return err
	}

	// validate date: the same day keeps its time, and history shows no change
	req := settlement.AmendRequest{User: user, Group: group, Target: target, Amount: amount}
	if dayOf(date) != dayOf(target.SettlementDate) {
		if err := validateSettlementDate(date, now, group); err != nil {
			return err
		}
		req.Date = &date
	}

	if _, err := uc.amender.Execute(ctx, req); err != nil {
		return util.Wrap(err, "change settlement failed")
	}
	return nil
}

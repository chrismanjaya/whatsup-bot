package space

import (
	"context"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// getGroupMembers is getMembers for what only a group has.
func getGroupMembers(ctx context.Context, groupRepo GroupRepository, user *domain.User, group *domain.Group) ([]*domain.GroupMember, error) {
	if group == nil {
		return nil, util.Wrap(constant.ErrGroupNotFound, "no group")
	}
	return getMembers(ctx, groupRepo, user, group)
}

// getSettlement returns a settlement of the group. One from another group is reported as not found, so its ID tells nothing.
func getSettlement(ctx context.Context, settlementRepo SettlementRepository, group *domain.Group, id int64) (*domain.Settlement, error) {
	settlement, err := settlementRepo.FindByID(ctx, id)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find settlement failed", err)
	}
	if settlement == nil || settlement.GroupID != group.ID {
		return nil, util.Wrap(constant.ErrSettlementNotFound, "settlement not in this group")
	}
	return settlement, nil
}

// getOwnSettlement returns a settlement of the group that the user may change.
func getOwnSettlement(ctx context.Context, groupRepo GroupRepository, settlementRepo SettlementRepository, user *domain.User, group *domain.Group, id int64) (*domain.Settlement, error) {
	if _, err := getGroupMembers(ctx, groupRepo, user, group); err != nil {
		return nil, err
	}
	settlement, err := getSettlement(ctx, settlementRepo, group, id)
	if err != nil {
		return nil, err
	}
	if settlement.RecordedBy != user.ID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the recorder can change a settlement")
	}
	return settlement, nil
}

// validateSettlementDate also refuses a day before the balance starts: the payment would change nothing.
func validateSettlementDate(date, now time.Time, group *domain.Group) error {
	if err := validateDate(date, now); err != nil {
		return err
	}
	if group.BalanceSince != nil && dayOf(date) < dayOf(*group.BalanceSince) {
		return util.Wrap(constant.ErrUnclearTransactionDate, "date is before the balance starts")
	}
	return nil
}

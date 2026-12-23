package space

import (
	"context"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

// DeleteSettlement deletes a payment the user recorded, and puts it back.
type DeleteSettlement struct {
	groupRepo      GroupRepository
	settlementRepo SettlementRepository
	amender        SettlementAmender
}

func NewDeleteSettlement(groupRepo GroupRepository, settlementRepo SettlementRepository, amender SettlementAmender) *DeleteSettlement {
	return &DeleteSettlement{groupRepo: groupRepo, settlementRepo: settlementRepo, amender: amender}
}

func (uc *DeleteSettlement) Execute(ctx context.Context, user *domain.User, group *domain.Group, id int64) error {
	// validate access
	target, err := getOwnSettlement(ctx, uc.groupRepo, uc.settlementRepo, user, group, id)
	if err != nil {
		return err
	}

	if _, err := uc.amender.Execute(ctx, settlement.AmendRequest{User: user, Group: group, Target: target, IsDelete: true}); err != nil {
		return util.Wrap(err, "delete settlement failed")
	}
	return nil
}

// Undo puts a deleted settlement back as it was, and returns it.
func (uc *DeleteSettlement) Undo(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*domain.Settlement, error) {
	// validate access
	if _, err := getGroupMembers(ctx, uc.groupRepo, user, group); err != nil {
		return nil, err
	}
	deleted, err := uc.settlementRepo.FindDeleted(ctx, id)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find deleted settlement failed", err)
	}
	if deleted == nil || deleted.GroupID != group.ID {
		return nil, util.Wrap(constant.ErrSettlementNotFound, "no deleted settlement in this group")
	}
	if deleted.RecordedBy != user.ID {
		return nil, util.Wrap(constant.ErrNotTransactionOwner, "only the recorder can restore a settlement")
	}

	// restore
	if err := uc.settlementRepo.Restore(ctx, deleted); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "restore settlement failed", err)
	}
	return deleted, nil
}

package space

import (
	"context"

	"whatsupbot/internal/domain"
)

type (
	// FindSettlement shows one settlement to the members of its group.
	FindSettlement struct {
		groupRepo      GroupRepository
		settlementRepo SettlementRepository
	}

	SettlementResult struct {
		Members    []*domain.GroupMember
		Settlement *domain.Settlement
		IsOwner    bool // the user may change it
	}
)

func NewFindSettlement(groupRepo GroupRepository, settlementRepo SettlementRepository) *FindSettlement {
	return &FindSettlement{groupRepo: groupRepo, settlementRepo: settlementRepo}
}

func (uc *FindSettlement) Execute(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*SettlementResult, error) {
	// validate access
	members, err := getGroupMembers(ctx, uc.groupRepo, user, group)
	if err != nil {
		return nil, err
	}

	// find settlement
	settlement, err := getSettlement(ctx, uc.settlementRepo, group, id)
	if err != nil {
		return nil, err
	}
	return &SettlementResult{Members: members, Settlement: settlement, IsOwner: settlement.RecordedBy == user.ID}, nil
}

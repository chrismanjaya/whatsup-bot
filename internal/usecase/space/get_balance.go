package space

import (
	"context"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

// GetBalance shows a group's running balance to its members.
type GetBalance struct {
	groupRepo    GroupRepository
	groupBalance GroupBalance
}

func NewGetBalance(groupRepo GroupRepository, groupBalance GroupBalance) *GetBalance {
	return &GetBalance{groupRepo: groupRepo, groupBalance: groupBalance}
}

func (uc *GetBalance) Execute(ctx context.Context, user *domain.User, group *domain.Group) (*settlement.Balance, error) {
	// validate group: private expenses have no balance
	if group == nil {
		return nil, util.Wrap(constant.ErrGroupNotFound, "no group")
	}

	// validate access
	if _, err := getMembers(ctx, uc.groupRepo, user, group); err != nil {
		return nil, err
	}

	// get balance
	balance, err := uc.groupBalance.Execute(ctx, group)
	if err != nil {
		return nil, util.Wrap(err, "get group balance failed")
	}
	return balance, nil
}

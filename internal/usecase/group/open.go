package group

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type (
	Open struct {
		groupRepo GroupRepository
	}

	OpenResult struct {
		Group  *domain.Group   // nil when the user is in no group
		Groups []*domain.Group // every group of the user, by name
	}
)

func NewOpen(groupRepo GroupRepository) *Open {
	return &Open{groupRepo: groupRepo}
}

// Execute opens one of the user's groups; groupID 0 opens the first. A group the user is not in is reported as not found, like one that does not exist.
func (uc *Open) Execute(ctx context.Context, user *domain.User, groupID int64) (*OpenResult, error) {
	if user == nil || user.ID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	groups, err := uc.groupRepo.GetListByUser(ctx, user.ID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get user groups failed", err)
	}

	result := &OpenResult{Groups: groups}
	if groupID == 0 {
		if len(groups) > 0 {
			result.Group = groups[0]
		}
		return result, nil
	}

	for _, group := range groups {
		if group.ID == groupID {
			result.Group = group
			return result, nil
		}
	}
	return nil, util.Wrap(constant.ErrGroupNotFound, "group not found for user")
}

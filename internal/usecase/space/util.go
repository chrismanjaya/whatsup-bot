package space

import (
	"context"
	"slices"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// getMembers returns who shares the space: the group's members, or only the user when group is nil. A group the user is not in is reported as not found.
func getMembers(ctx context.Context, groupRepo GroupRepository, user *domain.User, group *domain.Group) ([]*domain.GroupMember, error) {
	if user == nil || user.ID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}
	if group == nil {
		return []*domain.GroupMember{{User: user}}, nil
	}

	members, err := groupRepo.GetListMembership(ctx, group.ID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "get group members failed", err)
	}
	if !slices.ContainsFunc(members, func(member *domain.GroupMember) bool { return member.User.ID == user.ID }) {
		return nil, util.Wrap(constant.ErrGroupNotFound, "group not found for user")
	}
	return members, nil
}

// groupIDOf returns nil for the private space.
func groupIDOf(group *domain.Group) *int64 {
	if group == nil {
		return nil
	}
	return &group.ID
}

// typeIn is the type of transaction a space shows: groups only have expenses, the private space has every type (empty).
func typeIn(group *domain.Group) domain.TransactionType {
	if group == nil {
		return ""
	}
	return domain.Expense
}

// dayOf is the calendar day in Jakarta, in a form that sorts by date.
func dayOf(date time.Time) string {
	return date.In(util.Jakarta).Format(time.DateOnly)
}

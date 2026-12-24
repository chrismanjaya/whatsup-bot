package websession

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type (
	ListDevices struct {
		webSessionRepo WebSessionRepository
		now            func() time.Time
	}

	Device struct {
		Session   *domain.WebSession
		IsCurrent bool // the one asking
	}
)

func NewListDevices(webSessionRepo WebSessionRepository) *ListDevices {
	return &ListDevices{
		webSessionRepo: webSessionRepo,
		now:            time.Now,
	}
}

// Execute lists where user is signed in: the device holding token first, then the latest sign-in.
func (uc *ListDevices) Execute(ctx context.Context, user *domain.User, token string) ([]Device, error) {
	if user == nil || user.ID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	sessions, err := uc.webSessionRepo.FindByUser(ctx, user.ID, uc.now())
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find web sessions failed", err)
	}

	var (
		tokenHash       = hashToken(token)
		current, others []Device
	)
	for _, session := range sessions {
		if session.TokenHash == tokenHash {
			current = append(current, Device{Session: session, IsCurrent: true})
			continue
		}
		others = append(others, Device{Session: session})
	}
	return append(current, others...), nil
}

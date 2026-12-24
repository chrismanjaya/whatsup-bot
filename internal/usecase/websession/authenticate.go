package websession

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// touchInterval keeps browsing from writing to the database on every page.
const touchInterval = 5 * time.Minute

type Authenticate struct {
	webSessionRepo WebSessionRepository
	userRepo       UserRepository
	now            func() time.Time
}

func NewAuthenticate(webSessionRepo WebSessionRepository, userRepo UserRepository) *Authenticate {
	return &Authenticate{
		webSessionRepo: webSessionRepo,
		userRepo:       userRepo,
		now:            time.Now,
	}
}

// Execute returns the user signed in with the session token.
func (uc *Authenticate) Execute(ctx context.Context, token string) (*domain.User, error) {
	if token == "" {
		return nil, util.Wrap(constant.ErrInvalidSession, "empty session token")
	}

	session, err := uc.webSessionRepo.FindByHash(ctx, hashToken(token))
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find web session failed", err)
	}

	now := uc.now()
	if session == nil || !now.Before(session.ExpiresAt) {
		return nil, util.Wrap(constant.ErrInvalidSession, "web session unknown or expired")
	}

	user, err := uc.userRepo.FindByID(ctx, session.UserID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find user failed", err)
	}

	if user == nil {
		return nil, util.Wrap(constant.ErrInvalidSession, "web session user not found")
	}

	// only shown in the device list, so failing to save it must not lock the user out
	if now.Sub(session.LastUsedAt) >= touchInterval {
		if err := uc.webSessionRepo.Touch(ctx, session.ID, now); err != nil {
			util.LogError("touch web session failed", err)
		}
	}

	return user, nil
}

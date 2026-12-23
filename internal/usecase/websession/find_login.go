package websession

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type FindLogin struct {
	loginTokenRepo LoginTokenRepository
	userRepo       UserRepository
	now            func() time.Time
}

func NewFindLogin(loginTokenRepo LoginTokenRepository, userRepo UserRepository) *FindLogin {
	return &FindLogin{
		loginTokenRepo: loginTokenRepo,
		userRepo:       userRepo,
		now:            time.Now,
	}
}

// Execute returns the user a sign-in link belongs to, without spending it. An unknown, used or expired link is ErrInvalidLogin.
func (uc *FindLogin) Execute(ctx context.Context, token string) (*domain.User, error) {
	if token == "" {
		return nil, util.Wrap(constant.ErrInvalidLogin, "empty login token")
	}

	loginToken, err := uc.loginTokenRepo.FindByHash(ctx, hashToken(token))
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find login token failed", err)
	}

	if loginToken == nil || loginToken.UsedAt != nil || !uc.now().Before(loginToken.ExpiresAt) {
		return nil, util.Wrap(constant.ErrInvalidLogin, "login token unknown, used or expired")
	}

	user, err := uc.userRepo.FindByID(ctx, loginToken.UserID)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "find user failed", err)
	}

	if user == nil {
		return nil, util.Wrap(constant.ErrInvalidLogin, "login token user not found")
	}

	return user, nil
}

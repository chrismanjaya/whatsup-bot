package websession

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	sessionLifetime = 30 * 24 * time.Hour

	// SessionLimit is how many devices a user can be signed in on at once.
	SessionLimit = 3
)

type (
	Login struct {
		findLogin      *FindLogin
		loginTokenRepo LoginTokenRepository
		webSessionRepo WebSessionRepository
		now            func() time.Time
	}

	LoginInput struct {
		LoginToken    string
		Device        string // like "Chrome on Mac"
		ReplacedToken string // the session the browser already had, if any: signing in again must not use up a second place
	}

	LoginResult struct {
		Token     string // the session token, for the browser's cookie
		ExpiresAt time.Time
	}
)

func NewLogin(findLogin *FindLogin, loginTokenRepo LoginTokenRepository, webSessionRepo WebSessionRepository) *Login {
	return &Login{
		findLogin:      findLogin,
		loginTokenRepo: loginTokenRepo,
		webSessionRepo: webSessionRepo,
		now:            time.Now,
	}
}

// Execute spends a sign-in link and starts a session for its user. Past SessionLimit, the user's oldest sign-in ends.
func (uc *Login) Execute(ctx context.Context, input LoginInput) (*LoginResult, error) {
	user, err := uc.findLogin.Execute(ctx, input.LoginToken)
	if err != nil {
		return nil, err
	}

	// spend the link
	now := uc.now()
	ok, err := uc.loginTokenRepo.Use(ctx, hashToken(input.LoginToken), now)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "use login token failed", err)
	}
	if !ok {
		return nil, util.Wrap(constant.ErrInvalidLogin, "login token was just used")
	}

	// start the session
	token, err := newToken()
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "generate session token failed", err)
	}

	expiresAt := now.Add(sessionLifetime)
	if err := uc.webSessionRepo.Start(ctx, &domain.WebSession{
		UserID:     user.ID,
		TokenHash:  hashToken(token),
		ExpiresAt:  expiresAt,
		Device:     input.Device,
		LastUsedAt: now,
	}, hashToken(input.ReplacedToken), SessionLimit); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "save web session failed", err)
	}

	return &LoginResult{Token: token, ExpiresAt: expiresAt}, nil
}

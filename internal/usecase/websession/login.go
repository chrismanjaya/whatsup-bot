package websession

import (
	"context"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const sessionLifetime = 30 * 24 * time.Hour

type (
	Login struct {
		findLogin      *FindLogin
		loginTokenRepo LoginTokenRepository
		webSessionRepo WebSessionRepository
		now            func() time.Time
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

// Execute spends a sign-in link and starts a session for its user.
func (uc *Login) Execute(ctx context.Context, loginToken string) (*LoginResult, error) {
	user, err := uc.findLogin.Execute(ctx, loginToken)
	if err != nil {
		return nil, err
	}

	// spend the link
	now := uc.now()
	ok, err := uc.loginTokenRepo.Use(ctx, hashToken(loginToken), now)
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
	if err := uc.webSessionRepo.Create(ctx, &domain.WebSession{
		UserID:    user.ID,
		TokenHash: hashToken(token),
		ExpiresAt: expiresAt,
	}); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "save web session failed", err)
	}

	return &LoginResult{Token: token, ExpiresAt: expiresAt}, nil
}

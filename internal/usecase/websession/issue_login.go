package websession

import (
	"context"
	"fmt"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const loginTokenLifetime = 10 * time.Minute

type (
	IssueLogin struct {
		loginTokenRepo LoginTokenRepository
		webURL         string // empty until the website is set up
		now            func() time.Time
	}

	IssueLoginResult struct {
		LoginURL string // signs in whoever opens it: only ever send it to the user in private
		GroupURL string // safe to share; empty without a group
	}
)

func NewIssueLogin(loginTokenRepo LoginTokenRepository, webURL string) *IssueLogin {
	return &IssueLogin{
		loginTokenRepo: loginTokenRepo,
		webURL:         webURL,
		now:            time.Now,
	}
}

// Execute makes a one-time sign-in link for user. With a group, the link opens that group.
func (uc *IssueLogin) Execute(ctx context.Context, user *domain.User, group *domain.Group) (*IssueLoginResult, error) {
	if user == nil || user.ID <= 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	if uc.webURL == "" {
		return nil, util.Wrap(constant.ErrWebNotReady, "web url is not set")
	}

	token, err := newToken()
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "generate login token failed", err)
	}

	if err := uc.loginTokenRepo.Create(ctx, &domain.LoginToken{
		UserID:    user.ID,
		TokenHash: hashToken(token),
		ExpiresAt: uc.now().Add(loginTokenLifetime),
	}); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "save login token failed", err)
	}

	result := &IssueLoginResult{LoginURL: uc.webURL + "/login/" + token}
	if group != nil {
		result.LoginURL += fmt.Sprintf("?group=%d", group.ID)
		result.GroupURL = fmt.Sprintf("%s/groups/%d", uc.webURL, group.ID)
	}

	return result, nil
}

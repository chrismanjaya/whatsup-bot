package service

import (
	"context"
	"whatsupbot/internal/domain"
	groupuc "whatsupbot/internal/usecase/group"
	websessionuc "whatsupbot/internal/usecase/websession"
)

type Web struct {
	// web session usecase
	findLogin    *websessionuc.FindLogin
	login        *websessionuc.Login
	authenticate *websessionuc.Authenticate
	logout       *websessionuc.Logout

	// group usecase
	openGroup *groupuc.Open
}

func NewWeb(
	findLogin *websessionuc.FindLogin,
	login *websessionuc.Login,
	authenticate *websessionuc.Authenticate,
	logout *websessionuc.Logout,
	openGroup *groupuc.Open,
) *Web {
	return &Web{
		findLogin:    findLogin,
		login:        login,
		authenticate: authenticate,
		logout:       logout,
		openGroup:    openGroup,
	}
}

// FindLogin returns the user a sign-in link belongs to, without spending it.
func (s *Web) FindLogin(ctx context.Context, loginToken string) (*domain.User, error) {
	return s.findLogin.Execute(ctx, loginToken)
}

// Login spends a sign-in link and starts a session.
func (s *Web) Login(ctx context.Context, loginToken string) (*websessionuc.LoginResult, error) {
	return s.login.Execute(ctx, loginToken)
}

// Authenticate returns the user signed in with the session token.
func (s *Web) Authenticate(ctx context.Context, sessionToken string) (*domain.User, error) {
	return s.authenticate.Execute(ctx, sessionToken)
}

func (s *Web) Logout(ctx context.Context, sessionToken string) error {
	return s.logout.Execute(ctx, sessionToken)
}

func (s *Web) OpenGroup(ctx context.Context, user *domain.User, groupID int64) (*groupuc.OpenResult, error) {
	return s.openGroup.Execute(ctx, user, groupID)
}

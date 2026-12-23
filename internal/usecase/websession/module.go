package websession

type Module struct {
	issueLogin   *IssueLogin
	findLogin    *FindLogin
	login        *Login
	authenticate *Authenticate
	logout       *Logout
	logoutAll    *LogoutAll
}

func NewModule(
	loginTokenRepo LoginTokenRepository,
	webSessionRepo WebSessionRepository,
	userRepo UserRepository,
	webURL string,
) *Module {
	findLogin := NewFindLogin(loginTokenRepo, userRepo)

	return &Module{
		issueLogin:   NewIssueLogin(loginTokenRepo, webURL),
		findLogin:    findLogin,
		login:        NewLogin(findLogin, loginTokenRepo, webSessionRepo),
		authenticate: NewAuthenticate(webSessionRepo, userRepo),
		logout:       NewLogout(webSessionRepo),
		logoutAll:    NewLogoutAll(loginTokenRepo, webSessionRepo),
	}
}

func (m *Module) IssueLoginUsecase() *IssueLogin {
	return m.issueLogin
}

func (m *Module) FindLoginUsecase() *FindLogin {
	return m.findLogin
}

func (m *Module) LoginUsecase() *Login {
	return m.login
}

func (m *Module) AuthenticateUsecase() *Authenticate {
	return m.authenticate
}

func (m *Module) LogoutUsecase() *Logout {
	return m.logout
}

func (m *Module) LogoutAllUsecase() *LogoutAll {
	return m.logoutAll
}

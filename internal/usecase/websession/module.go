package websession

type Module struct {
	issueLogin   *IssueLogin
	findLogin    *FindLogin
	login        *Login
	authenticate *Authenticate
	logout       *Logout
	logoutAll    *LogoutAll

	listDevices    *ListDevices
	logoutDevice   *LogoutDevice
	announceLogins *AnnounceLogins
}

func NewModule(
	loginTokenRepo LoginTokenRepository,
	webSessionRepo WebSessionRepository,
	loginNoticeRepo LoginNoticeRepository,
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

		listDevices:    NewListDevices(webSessionRepo),
		logoutDevice:   NewLogoutDevice(webSessionRepo),
		announceLogins: NewAnnounceLogins(loginNoticeRepo, userRepo),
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

func (m *Module) ListDevicesUsecase() *ListDevices {
	return m.listDevices
}

func (m *Module) LogoutDeviceUsecase() *LogoutDevice {
	return m.logoutDevice
}

func (m *Module) AnnounceLoginsUsecase() *AnnounceLogins {
	return m.announceLogins
}

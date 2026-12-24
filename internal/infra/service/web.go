package service

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	groupuc "whatsupbot/internal/usecase/group"
	settlementuc "whatsupbot/internal/usecase/settlement"
	spaceuc "whatsupbot/internal/usecase/space"
	websessionuc "whatsupbot/internal/usecase/websession"
)

type Web struct {
	// web session usecase
	findLogin    *websessionuc.FindLogin
	login        *websessionuc.Login
	authenticate *websessionuc.Authenticate
	logout       *websessionuc.Logout
	listDevices  *websessionuc.ListDevices
	logoutDevice *websessionuc.LogoutDevice

	// group usecase
	openGroup *groupuc.Open

	// space usecase
	getEntries *spaceuc.GetEntries
	getBalance *spaceuc.GetBalance
	getHistory *spaceuc.GetHistory

	// expense usecase
	findExpense   *spaceuc.FindExpense
	addExpense    *spaceuc.AddExpense
	updateExpense *spaceuc.UpdateExpense
	deleteExpense *spaceuc.DeleteExpense

	// settlement usecase
	findSettlement   *spaceuc.FindSettlement
	addSettlement    *spaceuc.AddSettlement
	updateSettlement *spaceuc.UpdateSettlement
	deleteSettlement *spaceuc.DeleteSettlement
}

func NewWeb(
	findLogin *websessionuc.FindLogin,
	login *websessionuc.Login,
	authenticate *websessionuc.Authenticate,
	logout *websessionuc.Logout,
	listDevices *websessionuc.ListDevices,
	logoutDevice *websessionuc.LogoutDevice,
	openGroup *groupuc.Open,
	getEntries *spaceuc.GetEntries,
	getBalance *spaceuc.GetBalance,
	getHistory *spaceuc.GetHistory,
	findExpense *spaceuc.FindExpense,
	addExpense *spaceuc.AddExpense,
	updateExpense *spaceuc.UpdateExpense,
	deleteExpense *spaceuc.DeleteExpense,
	findSettlement *spaceuc.FindSettlement,
	addSettlement *spaceuc.AddSettlement,
	updateSettlement *spaceuc.UpdateSettlement,
	deleteSettlement *spaceuc.DeleteSettlement,
) *Web {
	return &Web{
		findLogin:    findLogin,
		login:        login,
		authenticate: authenticate,
		logout:       logout,
		listDevices:  listDevices,
		logoutDevice: logoutDevice,
		openGroup:    openGroup,
		getEntries:   getEntries,
		getBalance:   getBalance,
		getHistory:   getHistory,

		findExpense:   findExpense,
		addExpense:    addExpense,
		updateExpense: updateExpense,
		deleteExpense: deleteExpense,

		findSettlement:   findSettlement,
		addSettlement:    addSettlement,
		updateSettlement: updateSettlement,
		deleteSettlement: deleteSettlement,
	}
}

// FindLogin returns the user a sign-in link belongs to, without spending it.
func (s *Web) FindLogin(ctx context.Context, loginToken string) (*domain.User, error) {
	return s.findLogin.Execute(ctx, loginToken)
}

// Login spends a sign-in link and starts a session.
func (s *Web) Login(ctx context.Context, input websessionuc.LoginInput) (*websessionuc.LoginResult, error) {
	return s.login.Execute(ctx, input)
}

// Authenticate returns the user signed in with the session token.
func (s *Web) Authenticate(ctx context.Context, sessionToken string) (*domain.User, error) {
	return s.authenticate.Execute(ctx, sessionToken)
}

func (s *Web) Logout(ctx context.Context, sessionToken string) error {
	return s.logout.Execute(ctx, sessionToken)
}

// ListDevices lists where the user is signed in; sessionToken marks the device asking.
func (s *Web) ListDevices(ctx context.Context, user *domain.User, sessionToken string) ([]websessionuc.Device, error) {
	return s.listDevices.Execute(ctx, user, sessionToken)
}

func (s *Web) LogoutDevice(ctx context.Context, user *domain.User, sessionID int64) error {
	return s.logoutDevice.Execute(ctx, user, sessionID)
}

func (s *Web) OpenGroup(ctx context.Context, user *domain.User, groupID int64) (*groupuc.OpenResult, error) {
	return s.openGroup.Execute(ctx, user, groupID)
}

// GetEntries lists expenses and settlements in the group, or the user's private expenses when group is nil.
func (s *Web) GetEntries(ctx context.Context, user *domain.User, group *domain.Group, period domain.TransactionPeriod) (*spaceuc.EntriesResult, error) {
	return s.getEntries.Execute(ctx, user, group, period)
}

func (s *Web) GetBalance(ctx context.Context, user *domain.User, group *domain.Group) (*settlementuc.Balance, error) {
	return s.getBalance.Execute(ctx, user, group)
}

// GetHistory lists the changes older than beforeID in the group, or the user's private ones when group is nil.
func (s *Web) GetHistory(ctx context.Context, user *domain.User, group *domain.Group, beforeID int64) (*spaceuc.HistoryResult, error) {
	return s.getHistory.Execute(ctx, user, group, beforeID)
}

// The methods below act on one expense of the group, or of the user's private ones when group is nil.

func (s *Web) FindExpense(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*spaceuc.ExpenseResult, error) {
	return s.findExpense.Execute(ctx, user, group, id)
}

func (s *Web) AddExpense(ctx context.Context, user *domain.User, group *domain.Group, input spaceuc.ExpenseInput, now time.Time) (*domain.Transaction, error) {
	return s.addExpense.Execute(ctx, user, group, input, now)
}

func (s *Web) UpdateExpense(ctx context.Context, user *domain.User, group *domain.Group, id int64, input spaceuc.ExpenseInput, now time.Time) error {
	return s.updateExpense.Execute(ctx, user, group, id, input, now)
}

// MoveExpense changes only the day, and returns the day it was on.
func (s *Web) MoveExpense(ctx context.Context, user *domain.User, group *domain.Group, id int64, date, now time.Time) (time.Time, error) {
	return s.updateExpense.Move(ctx, user, group, id, date, now)
}

func (s *Web) DeleteExpense(ctx context.Context, user *domain.User, group *domain.Group, id int64) error {
	return s.deleteExpense.Execute(ctx, user, group, id)
}

// UndoDeleteExpense puts a deleted expense back, and returns it.
func (s *Web) UndoDeleteExpense(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*domain.Transaction, error) {
	return s.deleteExpense.Undo(ctx, user, group, id)
}

// The methods below act on one settlement of the group.

func (s *Web) FindSettlement(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*spaceuc.SettlementResult, error) {
	return s.findSettlement.Execute(ctx, user, group, id)
}

func (s *Web) AddSettlement(ctx context.Context, user *domain.User, group *domain.Group, input spaceuc.SettlementInput, now time.Time) (*domain.Settlement, error) {
	return s.addSettlement.Execute(ctx, user, group, input, now)
}

func (s *Web) UpdateSettlement(ctx context.Context, user *domain.User, group *domain.Group, id, amount int64, date, now time.Time) error {
	return s.updateSettlement.Execute(ctx, user, group, id, amount, date, now)
}

func (s *Web) DeleteSettlement(ctx context.Context, user *domain.User, group *domain.Group, id int64) error {
	return s.deleteSettlement.Execute(ctx, user, group, id)
}

// UndoDeleteSettlement puts a deleted settlement back, and returns it.
func (s *Web) UndoDeleteSettlement(ctx context.Context, user *domain.User, group *domain.Group, id int64) (*domain.Settlement, error) {
	return s.deleteSettlement.Undo(ctx, user, group, id)
}

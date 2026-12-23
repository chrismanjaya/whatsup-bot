// Package space reads what the website shows of one space: a group, or the user's private expenses. A nil group always means the private expenses of the user who asks, and a group is only opened for its members.
package space

type Module struct {
	getEntries *GetEntries
	getBalance *GetBalance
	getHistory *GetHistory
}

func NewModule(
	eventRepo EventRepository,
	groupRepo GroupRepository,
	settlementRepo SettlementRepository,
	transactionRepo TransactionRepository,
	groupBalance GroupBalance,
) *Module {
	return &Module{
		getEntries: NewGetEntries(groupRepo, settlementRepo, transactionRepo),
		getBalance: NewGetBalance(groupRepo, groupBalance),
		getHistory: NewGetHistory(eventRepo, groupRepo),
	}
}

func (m *Module) GetEntriesUsecase() *GetEntries {
	return m.getEntries
}

func (m *Module) GetBalanceUsecase() *GetBalance {
	return m.getBalance
}

func (m *Module) GetHistoryUsecase() *GetHistory {
	return m.getHistory
}

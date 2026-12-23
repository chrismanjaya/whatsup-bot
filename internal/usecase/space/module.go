// Package space reads and changes what the website shows of one space: a group, or the user's private expenses. A nil group always means the private expenses of the user who asks, and a group is only opened for its members. An expense is only changed by the user who recorded it.
package space

type Module struct {
	getEntries *GetEntries
	getBalance *GetBalance
	getHistory *GetHistory

	findExpense   *FindExpense
	addExpense    *AddExpense
	updateExpense *UpdateExpense
	deleteExpense *DeleteExpense
}

func NewModule(
	eventRepo EventRepository,
	groupRepo GroupRepository,
	settlementRepo SettlementRepository,
	transactionRepo TransactionRepository,
	groupBalance GroupBalance,
	suggester CategorySuggester,
	recorder Recorder,
	amender Amender,
) *Module {
	return &Module{
		getEntries: NewGetEntries(groupRepo, settlementRepo, transactionRepo),
		getBalance: NewGetBalance(groupRepo, groupBalance),
		getHistory: NewGetHistory(eventRepo, groupRepo),

		findExpense:   NewFindExpense(groupRepo, transactionRepo),
		addExpense:    NewAddExpense(groupRepo, suggester, recorder),
		updateExpense: NewUpdateExpense(groupRepo, transactionRepo, amender),
		deleteExpense: NewDeleteExpense(groupRepo, transactionRepo, amender),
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

func (m *Module) FindExpenseUsecase() *FindExpense {
	return m.findExpense
}

func (m *Module) AddExpenseUsecase() *AddExpense {
	return m.addExpense
}

func (m *Module) UpdateExpenseUsecase() *UpdateExpense {
	return m.updateExpense
}

func (m *Module) DeleteExpenseUsecase() *DeleteExpense {
	return m.deleteExpense
}

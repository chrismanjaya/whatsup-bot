// Package settlement answers who owes whom in a group, and records the payments that settle it.
package settlement

type Module struct {
	balance *GetBalance
	split   *Split
	record  *Record
	amend   *Amend
}

func NewModule(
	groupRepo GroupRepository,
	settlementRepo SettlementRepository,
	transactionRepo TransactionRepository,
) *Module {
	balance := NewGetBalance(groupRepo, settlementRepo, transactionRepo)

	return &Module{
		balance: balance,
		split:   NewSplit(balance, transactionRepo),
		record:  NewRecord(balance, settlementRepo),
		amend:   NewAmend(balance, settlementRepo),
	}
}

func (m *Module) GetBalanceUsecase() *GetBalance {
	return m.balance
}

func (m *Module) SplitUsecase() *Split {
	return m.split
}

func (m *Module) RecordUsecase() *Record {
	return m.record
}

func (m *Module) AmendUsecase() *Amend {
	return m.amend
}

package transaction

type Module struct {
	record *Record
	amend  *Amend
	split  *Split
}

func NewModule(
	groupRepo GroupRepository,
	transactionRepo TransactionRepository,
	userRepo UserRepository,
) Module {
	return Module{
		record: NewRecord(transactionRepo),
		amend:  NewAmend(transactionRepo),
		split:  NewSplit(groupRepo, transactionRepo, userRepo),
	}
}

func (m *Module) RecordUsecase() *Record {
	return m.record
}

func (m *Module) AmendUsecase() *Amend {
	return m.amend
}

func (m *Module) SplitUsecase() *Split {
	return m.split
}

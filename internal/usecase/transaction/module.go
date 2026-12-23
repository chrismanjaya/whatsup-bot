package transaction

type Module struct {
	record *Record
	amend  *Amend
}

func NewModule(transactionRepo TransactionRepository) Module {
	return Module{
		record: NewRecord(transactionRepo),
		amend:  NewAmend(transactionRepo),
	}
}

func (m *Module) RecordUsecase() *Record {
	return m.record
}

func (m *Module) AmendUsecase() *Amend {
	return m.amend
}

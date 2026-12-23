// Package category picks a category for an expense that was saved without one.
package category

type Module struct {
	suggest *Suggest
}

// NewModule takes a nil interpreter when AI is not set up.
func NewModule(transactionRepo TransactionRepository, interpreter Interpreter) *Module {
	return &Module{
		suggest: NewSuggest(transactionRepo, interpreter),
	}
}

func (m *Module) SuggestUsecase() *Suggest {
	return m.suggest
}

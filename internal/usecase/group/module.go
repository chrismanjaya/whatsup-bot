package group

type Module struct {
	validate *Validate
	open     *Open
}

func NewModule(groupRepo GroupRepository, userRepo UserRepository) *Module {
	return &Module{
		validate: NewValidate(groupRepo, userRepo),
		open:     NewOpen(groupRepo),
	}
}

func (m *Module) ValidateUsecase() *Validate {
	return m.validate
}

func (m *Module) OpenUsecase() *Open {
	return m.open
}

package user

type Module struct {
	register *Register
	validate *Validate
	persona  *SetPersona
}

func NewModule(userRepo UserRepository) *Module {
	return &Module{
		register: NewRegister(userRepo),
		validate: NewValidate(userRepo),
		persona:  NewSetPersona(userRepo),
	}
}

func (m *Module) RegisterUsecase() *Register {
	return m.register
}

func (m *Module) ValidateUsecase() *Validate {
	return m.validate
}

func (m *Module) SetPersonaUsecase() *SetPersona {
	return m.persona
}

package user

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type Validate struct {
	userRepo UserRepository
}

func NewValidate(userRepo UserRepository) *Validate {
	return &Validate{userRepo: userRepo}
}

// Execute returns the registered user known by the first jid that matches. WhatsApp knows a person by phone number and by a hidden ID, and may use a different one in each chat; empty jids are skipped.
func (uc *Validate) Execute(ctx context.Context, jids ...string) (*domain.User, error) {
	for _, jid := range jids {
		if jid == "" {
			continue
		}

		user, err := uc.userRepo.FindByJID(ctx, jid)
		if err != nil {
			return nil, util.WrapStd(constant.ErrInvalidUser, "lookup user failed", err)
		}
		if user != nil {
			return user, nil
		}
	}

	return nil, util.Wrap(constant.ErrUserNotRegister, "user not register")
}

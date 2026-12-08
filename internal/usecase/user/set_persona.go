package user

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type SetPersona struct {
	userRepo UserRepository
}

func NewSetPersona(userRepo UserRepository) *SetPersona {
	return &SetPersona{userRepo: userRepo}
}

// Execute saves personaID (already resolved by the caller from the persona registry) as user's persona and returns the updated user. The setting is per user, so it applies in every chat, groups included.
func (uc *SetPersona) Execute(ctx context.Context, user *domain.User, personaID string) (*domain.User, error) {
	if user == nil || user.ID == 0 {
		return nil, util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	if err := uc.userRepo.UpdatePersona(ctx, user.ID, personaID); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "update persona failed", err)
	}

	updated := *user
	updated.Persona = personaID

	return &updated, nil
}

package user

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/persona"
	"whatsupbot/internal/util"
)

const maxNameLength = 50

type Register struct {
	userRepo UserRepository
}

func NewRegister(userRepo UserRepository) *Register {
	return &Register{userRepo: userRepo}
}

func (uc *Register) Execute(ctx context.Context, jid, rawText string) (*domain.User, error) {
	// find existing user
	existing, err := uc.userRepo.FindByJID(ctx, jid)
	if err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "lookup user failed", err)
	}

	if existing != nil {
		return existing, nil
	}

	// register new user
	newUser := constructUser(jid, rawText)
	if newUser == nil {
		// the reply for this code shows how to register
		return nil, util.Wrap(constant.ErrUserNotRegister, "invalid register message")
	}

	if err = uc.userRepo.Create(ctx, newUser); err != nil {
		return nil, util.WrapStd(constant.ErrInternal, "failed to create user", err)
	}

	return newUser, nil
}

// constructUser reads "register <name> [email]". The name may be several words; the email is optional because everyone in a group can see it. It returns nil when the name is missing or too long, or the email is malformed.
func constructUser(jid, rawText string) *domain.User {
	words := strings.Fields(rawText)
	if len(words) < 2 {
		return nil
	}
	words = words[1:] // drop the command

	// take the email, if any
	email := ""
	if last := words[len(words)-1]; strings.Contains(last, "@") {
		if _, err := mail.ParseAddress(last); err != nil {
			return nil
		}
		email = last
		words = words[:len(words)-1]
	}

	name := strings.Join(words, " ")
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return nil
	}

	return &domain.User{
		JID:     jid,
		Name:    name,
		Email:   email,
		Persona: string(persona.DefaultID),
	}
}

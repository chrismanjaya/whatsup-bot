package user

import (
	"context"
	"errors"
	"strings"
	"testing"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
)

type fakeUserRepo struct {
	UserRepository // unused methods panic if called

	existing *domain.User
	created  []*domain.User
}

func (f *fakeUserRepo) FindByJID(ctx context.Context, jid string) (*domain.User, error) {
	return f.existing, nil
}

func (f *fakeUserRepo) Create(ctx context.Context, u *domain.User) error {
	f.created = append(f.created, u)
	return nil
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		wantName  string
		wantEmail string
		wantErr   error
	}{
		{name: "name only", text: "register Budi", wantName: "Budi"},
		{name: "name and email", text: "/register Budi budi@mail.com", wantName: "Budi", wantEmail: "budi@mail.com"},
		{name: "several words", text: "register Budi  Santoso budi@mail.com", wantName: "Budi Santoso", wantEmail: "budi@mail.com"},
		{name: "no name", text: "register", wantErr: constant.ErrUserNotRegister},
		{name: "email without a name", text: "register budi@mail.com", wantErr: constant.ErrUserNotRegister},
		{name: "malformed email", text: "register Budi budi@", wantErr: constant.ErrUserNotRegister},
		{name: "name too long", text: "register " + strings.Repeat("a", maxNameLength+1), wantErr: constant.ErrUserNotRegister},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepo{}
			got, err := NewRegister(repo).Execute(context.Background(), "budi@lid", tt.text)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) || len(repo.created) != 0 {
					t.Fatalf("err = %v, created %d; want %v and none", err, len(repo.created), tt.wantErr)
				}
				return
			}
			if err != nil || got.Name != tt.wantName || got.Email != tt.wantEmail || got.JID != "budi@lid" {
				t.Fatalf("got %+v, %v; want %q %q", got, err, tt.wantName, tt.wantEmail)
			}
		})
	}
}

func TestRegisterKeepsExistingUser(t *testing.T) {
	repo := &fakeUserRepo{existing: &domain.User{ID: 1, Name: "Budi"}}

	got, err := NewRegister(repo).Execute(context.Background(), "budi@lid", "register Someone")
	if err != nil || got.Name != "Budi" || len(repo.created) != 0 {
		t.Fatalf("got %+v, %v, created %d; want the existing user", got, err, len(repo.created))
	}
}

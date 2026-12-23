package service

import (
	"context"
	"path/filepath"
	"testing"

	"whatsupbot/internal/infra/storage/sqlite"
	grouprepo "whatsupbot/internal/infra/storage/sqlite/group"
	userrepo "whatsupbot/internal/infra/storage/sqlite/user"
	groupuc "whatsupbot/internal/usecase/group"
	useruc "whatsupbot/internal/usecase/user"
)

func TestRegisterInGroupJoinsIt(t *testing.T) {
	ctx := context.Background()
	client, err := sqlite.NewClient(ctx, sqlite.Config{DBPath: filepath.Join(t.TempDir(), "test.db")})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	t.Cleanup(func() { client.Client().Close() })

	groupRepo, userRepo := grouprepo.NewRepo(client.Client()), userrepo.NewRepo(client.Client())
	bot := &Chatbot{
		registerUser:  useruc.NewRegister(userRepo),
		validateUser:  useruc.NewValidate(userRepo),
		validateGroup: groupuc.NewValidate(groupRepo, userRepo),
	}

	// the first message comes before the group's name is known
	for _, message := range []*IncomingMessage{
		{ChatJID: "g1@g.us", SenderJID: "alice@lid", Text: "register Alice", IsGroup: true},
		{ChatJID: "g1@g.us", SenderJID: "bob@lid", Text: "register Bob", IsGroup: true, GroupName: "Rumah"},
		{ChatJID: "g1@g.us", SenderJID: "bob@lid", Text: "register Bob", IsGroup: true},
	} {
		if replies := bot.ProcessIncomingMessage(ctx, message); len(replies) != 1 {
			t.Fatalf("%s: got %d replies, want the welcome", message.Text, len(replies))
		}
	}

	group, err := groupRepo.FindByJID(ctx, "g1@g.us")
	if err != nil || group == nil || group.Name != "Rumah" {
		t.Fatalf("group = %+v, %v; want Rumah", group, err)
	}
	members, err := groupRepo.GetListMember(ctx, group.ID)
	if err != nil || len(members) != 2 {
		t.Fatalf("members = %+v, %v; want Alice and Bob", members, err)
	}
}

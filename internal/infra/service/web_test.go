package service

import (
	"context"
	"strings"
	"testing"

	loginnoticerepo "whatsupbot/internal/infra/storage/sqlite/loginnotice"
	logintokenrepo "whatsupbot/internal/infra/storage/sqlite/logintoken"
	userrepo "whatsupbot/internal/infra/storage/sqlite/user"
	websessionrepo "whatsupbot/internal/infra/storage/sqlite/websession"
	websessionuc "whatsupbot/internal/usecase/websession"
)

func (c *chat) openWebsite(webURL string) {
	sessions := websessionuc.NewModule(logintokenrepo.NewRepo(c.db), websessionrepo.NewRepo(c.db), loginnoticerepo.NewRepo(c.db), userrepo.NewRepo(c.db), webURL)
	c.bot.issueWebLogin, c.bot.logoutAllWeb = sessions.IssueLoginUsecase(), sessions.LogoutAllUsecase()
}

func TestWebCommand(t *testing.T) {
	c := newChat(t, "alice")
	ctx := context.Background()

	c.openWebsite("")
	got, _ := c.say("alice", "web")
	expectText(t, got, "isn't set up yet")

	// the group must never see the link
	c.openWebsite("https://app.example.com")
	replies := c.bot.ProcessIncomingMessage(ctx, &IncomingMessage{ChatJID: "g1@g.us", SenderJID: "alice@lid", Text: "Web", IsGroup: true})
	if len(replies) != 1 {
		t.Fatalf("got %d replies", len(replies))
	}
	expectText(t, replies[0].Private, "https://app.example.com/login/", "?group=1")
	expectText(t, replies[0].Text, "https://app.example.com/groups/1", "alice, I sent")
	expectText(t, replies[0].PrivateFailed, "https://app.example.com/groups/1", "couldn't send")
	if strings.Contains(replies[0].Text+replies[0].PrivateFailed, "/login/") {
		t.Fatal("the sign-in link was shown to the group")
	}

	// in a private chat the link is the reply
	replies = c.bot.ProcessIncomingMessage(ctx, &IncomingMessage{ChatJID: "alice@lid", SenderJID: "alice@lid", Text: "web"})
	if len(replies) != 1 || replies[0].Private != "" {
		t.Fatalf("got %+v", replies)
	}
	expectText(t, replies[0].Text, "https://app.example.com/login/")

	got, _ = c.say("alice", "web logout")
	expectText(t, got, "signed out")
	if got := c.count(`SELECT COUNT(*) FROM login_tokens`); got != 0 {
		t.Fatalf("%d links still work after web logout", got)
	}
}

// WhatsApp may identify a person by their hidden ID in a group and by phone number in private: they stay one user.
func TestSamePersonWithTwoIDs(t *testing.T) {
	c := newChat(t, "alice")
	c.openWebsite("https://app.example.com")
	ctx := context.Background()
	send := func(chatJID, text string) string {
		replies := c.bot.ProcessIncomingMessage(ctx, &IncomingMessage{
			ChatJID: chatJID, IsGroup: strings.HasSuffix(chatJID, "@g.us"),
			SenderJID: "628111@s.whatsapp.net", SenderAltJID: "alice@lid", Text: text,
		})
		if len(replies) != 1 {
			t.Fatalf("%s: got %d replies", text, len(replies))
		}
		return replies[0].Text
	}

	expectText(t, send("628111@s.whatsapp.net", "web"), "/login/")
	send("628111@s.whatsapp.net", "register alice again")
	send("g2@g.us", "web") // joins a new group under the same user

	if got := c.count(`SELECT COUNT(*) FROM users`); got != 1 {
		t.Fatalf("got %d users, want 1", got)
	}
	if got := c.count(`SELECT COUNT(*) FROM group_members WHERE user_id = 1`); got != 2 {
		t.Fatalf("in %d groups, want 2", got)
	}
}

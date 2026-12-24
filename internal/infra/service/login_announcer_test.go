package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"whatsupbot/internal/domain"
	loginnoticerepo "whatsupbot/internal/infra/storage/sqlite/loginnotice"
	userrepo "whatsupbot/internal/infra/storage/sqlite/user"
	websessionrepo "whatsupbot/internal/infra/storage/sqlite/websession"
	websessionuc "whatsupbot/internal/usecase/websession"
)

func TestAnnounceLogin(t *testing.T) {
	c := newChat(t, "alice")
	ctx := context.Background()
	sessions := websessionrepo.NewRepo(c.db)

	// 03:04 UTC is 10:04 in Jakarta
	signedInAt := time.Now().UTC().Truncate(24 * time.Hour).Add(3*time.Hour + 4*time.Minute)
	for i, device := range []string{"Safari on iPhone", "Chrome on Mac"} {
		if err := sessions.Start(ctx, &domain.WebSession{
			UserID: 1, TokenHash: device, ExpiresAt: time.Now().Add(time.Hour), Device: device, LastUsedAt: signedInAt,
		}, "", 1); err != nil {
			t.Fatalf("start %d: %v", i, err)
		}
	}

	announcer := NewLoginAnnouncer(websessionuc.NewAnnounceLogins(loginnoticerepo.NewRepo(c.db), userrepo.NewRepo(c.db)))
	if announcer.announce(ctx, func(context.Context, string, string) error { return errors.New("offline") }) {
		t.Fatal("a failure must slow down the next try")
	}

	var texts []string
	if !announcer.announce(ctx, func(_ context.Context, jid, text string) error {
		if jid != "alice@lid" {
			t.Fatalf("sent to %s", jid)
		}
		texts = append(texts, text)
		return nil
	}) {
		t.Fatal("announce failed")
	}
	if len(texts) != 2 {
		t.Fatalf("sent %d messages, want 2", len(texts))
	}
	expectText(t, texts[0], "New sign-in", "Device: Safari on iPhone\n", ", 10:04 WIB", "web logout")
	expectText(t, texts[1], "Device: Chrome on Mac\n", "signed out the oldest: Safari on iPhone.")
	t.Log("\n" + texts[0] + "\n---\n" + texts[1])
}

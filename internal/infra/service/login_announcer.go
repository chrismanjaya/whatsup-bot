package service

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/render"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

const (
	announceInterval = 5 * time.Second
	// after a failure, so an outage doesn't fill the log
	announceRetryAfter = time.Minute
)

// LoginAnnouncer tells users on WhatsApp about sign-ins to the website. The website is another process without access to WhatsApp, so it leaves notices in the database and this picks them up.
type LoginAnnouncer struct {
	announceLogins *websessionuc.AnnounceLogins
}

func NewLoginAnnouncer(announceLogins *websessionuc.AnnounceLogins) *LoginAnnouncer {
	return &LoginAnnouncer{announceLogins: announceLogins}
}

// Run looks for notices until ctx is done. send delivers one text to a user in private.
func (a *LoginAnnouncer) Run(ctx context.Context, send func(ctx context.Context, jid, text string) error) {
	timer := time.NewTimer(announceInterval)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			wait := announceInterval
			if !a.announce(ctx, send) {
				wait = announceRetryAfter
			}
			timer.Reset(wait)
		}
	}
}

func (a *LoginAnnouncer) announce(ctx context.Context, send func(ctx context.Context, jid, text string) error) (ok bool) {
	// a panic must not stop later notices
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic", "where", "login announcer", "panic", r, "stack", string(debug.Stack()))
		}
	}()

	err := a.announceLogins.Execute(ctx, func(ctx context.Context, user *domain.User, notice *domain.LoginNotice) error {
		text, err := render.RenderWebNewLogin(notice)
		if err != nil {
			return util.Wrap(err, "render login notice failed")
		}
		return send(ctx, user.JID, text)
	})
	if err != nil {
		util.LogError("announce logins failed", err)
		return false
	}
	return true
}

package websession

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
)

type (
	LoginTokenRepository interface {
		Create(ctx context.Context, token *domain.LoginToken) error
		FindByHash(ctx context.Context, tokenHash string) (*domain.LoginToken, error)
		// Use spends a token. ok is false when it is unknown, expired or already spent; of two calls at once, only one gets true.
		Use(ctx context.Context, tokenHash string, now time.Time) (ok bool, err error)
		DeleteByUser(ctx context.Context, userID int64) error
	}

	WebSessionRepository interface {
		Create(ctx context.Context, session *domain.WebSession) error
		FindByHash(ctx context.Context, tokenHash string) (*domain.WebSession, error)
		DeleteByHash(ctx context.Context, tokenHash string) error
		DeleteByUser(ctx context.Context, userID int64) error
	}

	UserRepository interface {
		FindByID(ctx context.Context, userID int64) (*domain.User, error)
	}
)

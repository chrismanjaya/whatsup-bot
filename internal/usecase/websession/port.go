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
		// Start saves a session and the notice about it. It ends the session replacedHash belongs to, and the user's oldest ones until at most limit are left, the new one included.
		Start(ctx context.Context, session *domain.WebSession, replacedHash string, limit int) error
		FindByHash(ctx context.Context, tokenHash string) (*domain.WebSession, error)
		FindByUser(ctx context.Context, userID int64, now time.Time) ([]*domain.WebSession, error)
		Touch(ctx context.Context, id int64, now time.Time) error
		DeleteByID(ctx context.Context, userID, id int64) error
		DeleteByHash(ctx context.Context, tokenHash string) error
		DeleteByUser(ctx context.Context, userID int64) error
	}

	LoginNoticeRepository interface {
		GetList(ctx context.Context) ([]*domain.LoginNotice, error)
		Delete(ctx context.Context, id int64) error
	}

	UserRepository interface {
		FindByID(ctx context.Context, userID int64) (*domain.User, error)
	}
)

package domain

import "time"

type (
	// LoginToken is a one-time web sign-in link sent over WhatsApp. Only the hash of the token is stored.
	LoginToken struct {
		ID        int64
		UserID    int64
		TokenHash string
		ExpiresAt time.Time
		UsedAt    *time.Time
		CreatedAt time.Time
	}

	// WebSession keeps one browser signed in. Only the hash of the token is stored; the browser holds the plain token in a cookie.
	WebSession struct {
		ID        int64
		UserID    int64
		TokenHash string
		ExpiresAt time.Time
		CreatedAt time.Time
	}
)

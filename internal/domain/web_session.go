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

		Device     string    // the browser and system, like "Chrome on Mac"
		LastUsedAt time.Time // a few minutes behind; see usecase/websession
	}

	// LoginNotice is a website sign-in the user has not been told about on WhatsApp yet.
	LoginNotice struct {
		ID           int64
		UserID       int64
		Device       string
		EndedDevices string // signed out to make room; empty when none
		SignedInAt   time.Time
	}
)

// UnknownDevice names a browser that doesn't say what it is, and sessions from before devices were kept.
const UnknownDevice = "Unknown device"

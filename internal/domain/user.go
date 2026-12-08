package domain

import "time"

type (
	User struct {
		ID         int64
		JID        string
		Name       string
		Email      string
		RegisterAt time.Time

		// Persona is the ID of the voice replies to this user use (e.g. "frankie", "direct"); empty or unknown means the default persona.
		Persona string
	}
)

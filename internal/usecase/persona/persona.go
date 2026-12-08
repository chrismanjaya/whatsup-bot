package persona

import (
	"strconv"
	"strings"
	"whatsupbot/internal/domain"
)

// ID names a persona; it is what users.persona stores.
type ID string

const (
	DirectID  ID = "direct"
	FrankieID ID = "frankie"

	// DefaultID is the persona of new users, unregistered senders, and users whose stored persona no longer exists.
	DefaultID = FrankieID
)

type (
	// MessagePool is the variants of one reply; Emoji stands in for the error code and is shared by every persona.
	MessagePool struct {
		Messages []string
		Emoji    string
	}

	// Persona is one voice the bot can talk in. Adding a persona means writing one of these and listing it in registry.
	Persona struct {
		ID          ID
		Name        string   // shown in the persona menu and help
		Description string   // one line for the persona menu
		Aliases     []string // other words that pick it in "persona <word>"

		Errors  map[int]MessagePool // error code -> variants; must cover every code the default persona does
		Acks    []string            // sent while a record waits for its batch; empty means no ack
		Deleted []string            // sent once a transaction is deleted

		HelpIntro string // first line of the help message
		Selected  string // confirmation sent when the user switches to this persona

		// QuipVoice describes how this persona writes the AI quip after a record; empty means no quip (and no quip tokens).
		QuipVoice string
	}
)

// registry lists every persona in menu order; "persona <number>" picks by this order.
var registry = []*Persona{Direct, Frankie}

// All returns every persona in menu order.
func All() []*Persona {
	return registry
}

// Get returns the persona stored as id, or the default one when id is empty or unknown.
func Get(id string) *Persona {
	for _, p := range registry {
		if string(p.ID) == id {
			return p
		}
	}
	return Default()
}

func Default() *Persona {
	return Get(string(DefaultID))
}

// Of returns user's persona; a nil user (not registered yet) gets the default.
func Of(user *domain.User) *Persona {
	if user == nil {
		return Default()
	}
	return Get(user.Persona)
}

// Find resolves what the user typed after "persona": an ID, a name, an alias, or a menu number.
func Find(choice string) (*Persona, bool) {
	choice = strings.ToLower(strings.TrimSpace(choice))

	if number, err := strconv.Atoi(choice); err == nil {
		if number >= 1 && number <= len(registry) {
			return registry[number-1], true
		}
		return nil, false
	}

	for _, p := range registry {
		if string(p.ID) == choice || strings.ToLower(p.Name) == choice {
			return p, true
		}
		for _, alias := range p.Aliases {
			if alias == choice {
				return p, true
			}
		}
	}

	return nil, false
}

// Voice is the voice the AI writes this persona's quips in, or nil when the persona has no quips.
func (p *Persona) Voice() *domain.QuipVoice {
	if p.QuipVoice == "" {
		return nil
	}
	return &domain.QuipVoice{Key: string(p.ID), Description: p.QuipVoice}
}

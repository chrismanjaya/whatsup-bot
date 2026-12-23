package whatsapp

import (
	"context"
	"sync"
	"time"

	"whatsupbot/internal/util"

	whatsapp_client "whatsupbot/internal/infra/external/whatsapp"

	"go.mau.fi/whatsmeow/types"
)

const (
	groupInfoTimeout = 5 * time.Second

	// How long a failed lookup is remembered, so an outage does not slow down every group message.
	groupNameRetryAfter = 10 * time.Minute
)

// groupNames remembers group names: messages carry only the group's JID, and asking WhatsApp on every message would be slow. Renames arrive as events. Safe for concurrent use.
type groupNames struct {
	fetch func(ctx context.Context, jid types.JID) (string, error)
	now   func() time.Time

	mu      sync.Mutex
	entries map[types.JID]groupNameEntry
}

type groupNameEntry struct {
	name    string
	retryAt time.Time // set when the lookup failed
}

func newGroupNames(whatsapp *whatsapp_client.Client) *groupNames {
	return &groupNames{
		fetch: func(ctx context.Context, jid types.JID) (string, error) {
			info, err := whatsapp.Client().GetGroupInfo(ctx, jid)
			if err != nil {
				return "", util.Wrap(err, "get group info failed")
			}
			return info.Name, nil
		},
		now:     time.Now,
		entries: make(map[types.JID]groupNameEntry),
	}
}

// get returns the group's name, or "" when WhatsApp cannot tell it.
func (g *groupNames) get(ctx context.Context, jid types.JID) string {
	g.mu.Lock()
	entry, ok := g.entries[jid]
	g.mu.Unlock()
	if ok && (entry.name != "" || g.now().Before(entry.retryAt)) {
		return entry.name
	}

	// fetched outside the lock, so a slow lookup holds up only this chat
	ctx, cancel := context.WithTimeout(ctx, groupInfoTimeout)
	defer cancel()

	name, err := g.fetch(ctx, jid)
	if err != nil {
		util.LogWarn("lookup group name failed", err)
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	// a rename that arrived during the lookup is newer
	if current := g.entries[jid]; current.name != "" {
		return current.name
	}
	g.entries[jid] = groupNameEntry{name: name, retryAt: g.now().Add(groupNameRetryAfter)}

	return name
}

func (g *groupNames) set(jid types.JID, name string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.entries[jid] = groupNameEntry{name: name}
}

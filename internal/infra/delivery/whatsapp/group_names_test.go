package whatsapp

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types"
)

func TestGroupNames(t *testing.T) {
	var (
		ctx     = context.Background()
		jid     = types.NewJID("120363", types.GroupServer)
		now     = time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
		calls   int
		fetched string
		failure error
	)
	names := &groupNames{
		fetch: func(context.Context, types.JID) (string, error) {
			calls++
			return fetched, failure
		},
		now:     func() time.Time { return now },
		entries: make(map[types.JID]groupNameEntry),
	}

	expect := func(step, wantName string, wantCalls int) {
		t.Helper()
		if got := names.get(ctx, jid); got != wantName || calls != wantCalls {
			t.Fatalf("%s: got %q after %d lookups, want %q after %d", step, got, calls, wantName, wantCalls)
		}
	}

	failure = errors.New("offline")
	expect("failed lookup", "", 1)
	expect("failure is remembered", "", 1)

	now, fetched, failure = now.Add(groupNameRetryAfter), "Rumah", nil
	expect("retried later", "Rumah", 2)
	expect("name is remembered", "Rumah", 2)

	names.set(jid, "Rumah Baru")
	expect("renamed", "Rumah Baru", 2)
}

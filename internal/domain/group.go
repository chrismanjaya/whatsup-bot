package domain

import "time"

type (
	Group struct {
		ID        int64
		JID       string
		Name      string
		CreatedAt time.Time

		// BalanceSince is the first day the running balance counts; nil counts everything.
		BalanceSince *time.Time
	}

	GroupMember struct {
		User *User

		// SplitFrom is the first day the member shares the group's expenses; nil shares everything.
		SplitFrom *time.Time
	}
)

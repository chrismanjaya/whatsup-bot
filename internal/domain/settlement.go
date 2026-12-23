package domain

import "time"

// Settlement is a payment from one group member to another. It lowers what the payer owes and is never counted as an expense.
type Settlement struct {
	ID             int64
	GroupID        int64
	FromUserID     int64
	ToUserID       int64
	Amount         int64
	SettlementDate time.Time
	RecordedBy     int64 // the payer or the receiver; only they can change it
	MessageID      *string
	CreatedAt      time.Time
}

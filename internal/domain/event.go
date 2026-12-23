package domain

import "time"

const (
	EventSourceWhatsApp EventSource = "whatsapp"
	EventSourceWeb      EventSource = "web"

	EventActionAdd     EventAction = "add"
	EventActionUpdate  EventAction = "update"
	EventActionDelete  EventAction = "delete"
	EventActionRestore EventAction = "restore"

	EventEntityTransaction EventEntity = "transaction"
	EventEntitySettlement  EventEntity = "settlement"
)

type (
	// EventSource is the interface a change was made from.
	EventSource string

	EventAction string

	EventEntity string

	// Event is one entry of the change history. Before and After are JSON snapshots of the entity: an add has no Before, a delete has no After.
	Event struct {
		ID         int64
		GroupID    *int64 // nil: a personal transaction
		EntityType EventEntity
		EntityID   int64
		ActorID    int64
		Source     EventSource
		Action     EventAction
		Before     *string
		After      *string
		CreatedAt  time.Time
	}
)

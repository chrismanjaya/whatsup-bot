// Package event writes the change history. Other repositories call it inside their own transaction, so a change and its event are saved together or not at all.
package event

import (
	"context"
	"database/sql"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const insertQuery = `
	INSERT INTO events (
		group_id,
		entity_type,
		entity_id,
		actor_id,
		source,
		action,
		before,
		after
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
`

// Insert saves e as part of tx.
func Insert(ctx context.Context, tx *sql.Tx, e domain.Event) error {
	if _, err := tx.ExecContext(ctx, insertQuery,
		e.GroupID,
		e.EntityType,
		e.EntityID,
		e.ActorID,
		e.Source,
		e.Action,
		e.Before,
		e.After,
	); err != nil {
		return util.Wrap(err, "insert event failed")
	}

	return nil
}

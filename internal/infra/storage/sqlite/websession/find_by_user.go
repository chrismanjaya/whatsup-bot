package websession

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByUserQuery = `
	SELECT ` + columns + `
	FROM web_sessions
	WHERE
		user_id = ? AND
		expires_at > ?
	ORDER BY id DESC
`

// FindByUser lists the user's sessions that are still valid at now, the latest sign-in first.
func (r *Repository) FindByUser(ctx context.Context, userID int64, now time.Time) ([]*domain.WebSession, error) {
	rows, err := r.db.QueryContext(ctx, findByUserQuery, userID, now.UTC())
	if err != nil {
		return nil, util.Wrap(err, "query web sessions failed")
	}
	defer rows.Close()

	var result []*domain.WebSession
	for rows.Next() {
		session, err := scan(rows)
		if err != nil {
			return nil, util.Wrap(err, "scan web session failed")
		}
		result = append(result, session)
	}
	if err := rows.Err(); err != nil {
		return nil, util.Wrap(err, "read web sessions failed")
	}
	return result, nil
}

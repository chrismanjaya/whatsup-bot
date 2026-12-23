package websession

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	deleteExpiredQuery = `DELETE FROM web_sessions WHERE expires_at <= ?`

	createQuery = `
		INSERT INTO web_sessions (
			user_id,
			token_hash,
			expires_at
		) VALUES (?, ?, ?)
	`
)

// Create saves a web session, and clears expired ones so the table stays small. Times are stored in UTC so they compare as text.
func (r *Repository) Create(ctx context.Context, value *domain.WebSession) error {
	if _, err := r.db.ExecContext(ctx, deleteExpiredQuery, time.Now().UTC()); err != nil {
		return util.Wrap(err, "delete expired web sessions failed")
	}

	if _, err := r.db.ExecContext(ctx, createQuery, value.UserID, value.TokenHash, value.ExpiresAt.UTC()); err != nil {
		return util.Wrap(err, "insert web session failed")
	}
	return nil
}

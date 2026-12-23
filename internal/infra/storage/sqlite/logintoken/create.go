package logintoken

import (
	"context"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	deleteExpiredQuery = `DELETE FROM login_tokens WHERE expires_at <= ?`

	createQuery = `
		INSERT INTO login_tokens (
			user_id,
			token_hash,
			expires_at
		) VALUES (?, ?, ?)
	`
)

// Create saves a login token, and clears expired ones so the table stays small. Times are stored in UTC so they compare as text.
func (r *Repository) Create(ctx context.Context, value *domain.LoginToken) error {
	if _, err := r.db.ExecContext(ctx, deleteExpiredQuery, time.Now().UTC()); err != nil {
		return util.Wrap(err, "delete expired login tokens failed")
	}

	if _, err := r.db.ExecContext(ctx, createQuery, value.UserID, value.TokenHash, value.ExpiresAt.UTC()); err != nil {
		return util.Wrap(err, "insert login token failed")
	}
	return nil
}

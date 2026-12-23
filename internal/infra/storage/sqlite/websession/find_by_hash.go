package websession

import (
	"context"
	"database/sql"
	"errors"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByHashQuery = `
	SELECT id, user_id, token_hash, expires_at, created_at
	FROM web_sessions
	WHERE
		token_hash = ?
`

// FindByHash returns nil when there is none. The caller checks whether it is still valid.
func (r *Repository) FindByHash(ctx context.Context, tokenHash string) (*domain.WebSession, error) {
	var result domain.WebSession

	err := r.db.QueryRowContext(ctx, findByHashQuery, tokenHash).Scan(
		&result.ID,
		&result.UserID,
		&result.TokenHash,
		&result.ExpiresAt,
		&result.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, util.Wrap(err, "query web session failed")
	}

	return &result, nil
}

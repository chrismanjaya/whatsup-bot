package logintoken

import (
	"context"
	"database/sql"
	"errors"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByHashQuery = `
	SELECT id, user_id, token_hash, expires_at, used_at, created_at
	FROM login_tokens
	WHERE
		token_hash = ?
`

// FindByHash returns nil when there is none. The caller checks whether it is still valid.
func (r *Repository) FindByHash(ctx context.Context, tokenHash string) (*domain.LoginToken, error) {
	var result domain.LoginToken

	err := r.db.QueryRowContext(ctx, findByHashQuery, tokenHash).Scan(
		&result.ID,
		&result.UserID,
		&result.TokenHash,
		&result.ExpiresAt,
		&result.UsedAt,
		&result.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, util.Wrap(err, "query login token failed")
	}

	return &result, nil
}

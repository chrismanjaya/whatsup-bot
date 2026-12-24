package websession

import (
	"database/sql"
	"whatsupbot/internal/domain"
)

const columns = `id, user_id, token_hash, expires_at, created_at, device, last_used_at`

// scan reads the columns of one session. Sessions from before last_used_at existed count as last used at sign-in.
func scan(row interface{ Scan(dest ...any) error }) (*domain.WebSession, error) {
	var (
		result     domain.WebSession
		lastUsedAt sql.NullTime
	)
	if err := row.Scan(
		&result.ID,
		&result.UserID,
		&result.TokenHash,
		&result.ExpiresAt,
		&result.CreatedAt,
		&result.Device,
		&lastUsedAt,
	); err != nil {
		return nil, err
	}

	result.LastUsedAt = result.CreatedAt
	if lastUsedAt.Valid {
		result.LastUsedAt = lastUsedAt.Time
	}
	return &result, nil
}

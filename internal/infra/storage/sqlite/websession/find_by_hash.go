package websession

import (
	"context"
	"database/sql"
	"errors"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByHashQuery = `
	SELECT ` + columns + `
	FROM web_sessions
	WHERE
		token_hash = ?
`

// FindByHash returns nil when there is none. The caller checks whether it is still valid.
func (r *Repository) FindByHash(ctx context.Context, tokenHash string) (*domain.WebSession, error) {
	result, err := scan(r.db.QueryRowContext(ctx, findByHashQuery, tokenHash))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, util.Wrap(err, "query web session failed")
	}

	return result, nil
}

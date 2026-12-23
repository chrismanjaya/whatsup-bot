package logintoken

import (
	"context"
	"time"
	"whatsupbot/internal/util"
)

const useQuery = `
	UPDATE login_tokens SET
		used_at = ?
	WHERE
		token_hash = ? AND
		used_at IS NULL AND
		expires_at > ?
`

// Use spends a token in one statement, so two requests at once cannot both succeed. ok is false when it is unknown, expired or already spent.
func (r *Repository) Use(ctx context.Context, tokenHash string, now time.Time) (ok bool, err error) {
	result, err := r.db.ExecContext(ctx, useQuery, now.UTC(), tokenHash, now.UTC())
	if err != nil {
		return false, util.Wrap(err, "use login token failed")
	}

	count, err := result.RowsAffected()
	if err != nil {
		return false, util.Wrap(err, "count used login tokens failed")
	}
	return count == 1, nil
}

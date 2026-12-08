package user

import (
	"context"
	"whatsupbot/internal/util"
)

const updatePersonaQuery = `
		UPDATE users 
		SET 
			persona = ?
		WHERE 
			id = ?
`

func (r *Repository) UpdatePersona(ctx context.Context, userID int64, persona string) error {
	if _, err := r.db.ExecContext(ctx, updatePersonaQuery, persona, userID); err != nil {
		return util.Wrap(err, "update user persona failed")
	}

	return nil
}

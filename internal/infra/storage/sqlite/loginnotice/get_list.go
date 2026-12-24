package loginnotice

import (
	"context"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const getListQuery = `
	SELECT id, user_id, device, ended_devices, signed_in_at
	FROM login_notices
	ORDER BY id
`

// GetList returns the notices not sent yet, the oldest first. The web session repository writes them.
func (r *Repository) GetList(ctx context.Context) ([]*domain.LoginNotice, error) {
	rows, err := r.db.QueryContext(ctx, getListQuery)
	if err != nil {
		return nil, util.Wrap(err, "query login notices failed")
	}
	defer rows.Close()

	var result []*domain.LoginNotice
	for rows.Next() {
		var notice domain.LoginNotice
		if err := rows.Scan(&notice.ID, &notice.UserID, &notice.Device, &notice.EndedDevices, &notice.SignedInAt); err != nil {
			return nil, util.Wrap(err, "scan login notice failed")
		}
		result = append(result, &notice)
	}
	if err := rows.Err(); err != nil {
		return nil, util.Wrap(err, "read login notices failed")
	}
	return result, nil
}

package settlement

import (
	"context"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const findByMessageQuery = `
	SELECT ` + settlementColumns + ` FROM settlements 
	WHERE 
		message_id = ?
`

// FindByMessage returns nil, nil when no settlement has that confirmation message.
func (r *Repository) FindByMessage(ctx context.Context, messageID string) (*domain.Settlement, error) {
	result, err := scanRowFrom(r.db.QueryRowContext(ctx, findByMessageQuery, messageID).Scan)
	if err != nil {
		return nil, util.Wrap(err, "query settlement failed")
	}

	return result, nil
}

package settlement

import (
	"context"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// FindByID returns nil, nil when the settlement does not exist.
func (r *Repository) FindByID(ctx context.Context, settlementID int64) (*domain.Settlement, error) {
	result, err := scanRowFrom(r.db.QueryRowContext(ctx, findByIDQuery, settlementID).Scan)
	if err != nil {
		return nil, util.Wrap(err, "query settlement failed")
	}

	return result, nil
}

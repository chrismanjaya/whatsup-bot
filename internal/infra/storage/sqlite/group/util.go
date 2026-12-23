package group

import (
	"database/sql"
	"errors"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const groupColumns = `
	id, 
	jid, 
	name, 
	created_at,
	balance_since
`

func scanRow(row *sql.Row) (*domain.Group, error) {
	return scanRowFrom(row.Scan)
}

func scanRows(rows *sql.Rows) ([]*domain.Group, error) {
	var results []*domain.Group
	for rows.Next() {
		group, err := scanRowFrom(rows.Scan)
		if err != nil {
			return nil, err
		}

		if group == nil {
			continue
		}

		results = append(results, group)
	}
	return results, rows.Err()
}

func scanRowFrom(scan func(dest ...any) error) (*domain.Group, error) {
	var (
		group        domain.Group
		balanceSince sql.NullString
	)

	err := scan(
		&group.ID,
		&group.JID,
		&group.Name,
		&group.CreatedAt,
		&balanceSince,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, util.Wrap(err, "scan group")
	}

	if group.BalanceSince, err = parseDay(balanceSince); err != nil {
		return nil, err
	}

	return &group, nil
}

// parseDay reads a YYYY-MM-DD column as that day in Jakarta; NULL is nil.
func parseDay(value sql.NullString) (*time.Time, error) {
	if !value.Valid {
		return nil, nil
	}

	day, err := time.ParseInLocation(time.DateOnly, value.String, util.Jakarta)
	if err != nil {
		return nil, util.Wrap(err, "parse day failed")
	}
	return &day, nil
}

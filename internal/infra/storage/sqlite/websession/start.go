package websession

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	deleteExpiredQuery = `DELETE FROM web_sessions WHERE expires_at <= ?`

	// IDs only grow, so the highest are the latest sign-ins
	deleteOldestQuery = `
		DELETE FROM web_sessions
		WHERE
			user_id = ? AND
			id NOT IN (SELECT id FROM web_sessions WHERE user_id = ? ORDER BY id DESC LIMIT ?)
		RETURNING device
	`

	createQuery = `
		INSERT INTO web_sessions (
			user_id,
			token_hash,
			expires_at,
			device,
			last_used_at
		) VALUES (?, ?, ?, ?, ?)
	`

	createNoticeQuery = `
		INSERT INTO login_notices (
			user_id,
			device,
			ended_devices,
			signed_in_at
		) VALUES (?, ?, ?, ?)
	`
)

// Start saves a web session and the notice about it together, so nobody signs in unannounced. It ends the session replacedHash belongs to, and the user's oldest ones until at most limit are left, the new one included. Expired ones are cleared first, so they don't count. Times are stored in UTC so they compare as text.
func (r *Repository) Start(ctx context.Context, value *domain.WebSession, replacedHash string, limit int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return util.Wrap(err, "begin web session failed")
	}
	defer tx.Rollback() // no effect after commit

	if _, err := tx.ExecContext(ctx, deleteExpiredQuery, time.Now().UTC()); err != nil {
		return util.Wrap(err, "delete expired web sessions failed")
	}
	if _, err := tx.ExecContext(ctx, deleteByHashQuery, replacedHash); err != nil {
		return util.Wrap(err, "delete replaced web session failed")
	}

	ended, err := deleteOldest(ctx, tx, value.UserID, limit-1)
	if err != nil {
		return err
	}

	signedInAt := value.LastUsedAt.UTC()
	if _, err := tx.ExecContext(ctx, createQuery, value.UserID, value.TokenHash, value.ExpiresAt.UTC(), value.Device, signedInAt); err != nil {
		return util.Wrap(err, "insert web session failed")
	}
	if _, err := tx.ExecContext(ctx, createNoticeQuery, value.UserID, value.Device, joinDevices(ended), signedInAt); err != nil {
		return util.Wrap(err, "insert login notice failed")
	}

	if err := tx.Commit(); err != nil {
		return util.Wrap(err, "commit web session failed")
	}
	return nil
}

// deleteOldest keeps the user's latest sessions, and returns the devices of the others.
func deleteOldest(ctx context.Context, tx *sql.Tx, userID int64, keep int) ([]string, error) {
	rows, err := tx.QueryContext(ctx, deleteOldestQuery, userID, userID, keep)
	if err != nil {
		return nil, util.Wrap(err, "delete oldest web sessions failed")
	}
	defer rows.Close()

	var devices []string
	for rows.Next() {
		var device string
		if err := rows.Scan(&device); err != nil {
			return nil, util.Wrap(err, "scan ended web session failed")
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		return nil, util.Wrap(err, "delete oldest web sessions failed")
	}
	return devices, nil
}

// joinDevices lists devices once each, like "Chrome on Mac, Unknown device ×2".
func joinDevices(devices []string) string {
	var names []string
	counts := make(map[string]int)
	for _, device := range devices {
		if counts[device] == 0 {
			names = append(names, device)
		}
		counts[device]++
	}

	for i, name := range names {
		if counts[name] > 1 {
			names[i] = fmt.Sprintf("%s ×%d", name, counts[name])
		}
	}
	return strings.Join(names, ", ")
}

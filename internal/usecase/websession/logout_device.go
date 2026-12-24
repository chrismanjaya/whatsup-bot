package websession

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type LogoutDevice struct {
	webSessionRepo WebSessionRepository
}

func NewLogoutDevice(webSessionRepo WebSessionRepository) *LogoutDevice {
	return &LogoutDevice{webSessionRepo: webSessionRepo}
}

// Execute ends one of the user's sessions. One that already ended, or is someone else's, changes nothing.
func (uc *LogoutDevice) Execute(ctx context.Context, user *domain.User, sessionID int64) error {
	if user == nil || user.ID <= 0 {
		return util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	if err := uc.webSessionRepo.DeleteByID(ctx, user.ID, sessionID); err != nil {
		return util.WrapStd(constant.ErrInternal, "delete web session failed", err)
	}
	return nil
}

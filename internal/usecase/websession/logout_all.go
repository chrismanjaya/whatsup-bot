package websession

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

type LogoutAll struct {
	loginTokenRepo LoginTokenRepository
	webSessionRepo WebSessionRepository
}

func NewLogoutAll(loginTokenRepo LoginTokenRepository, webSessionRepo WebSessionRepository) *LogoutAll {
	return &LogoutAll{
		loginTokenRepo: loginTokenRepo,
		webSessionRepo: webSessionRepo,
	}
}

// Execute signs user out everywhere. Links not used yet go first, so none can start a session afterwards.
func (uc *LogoutAll) Execute(ctx context.Context, user *domain.User) error {
	if user == nil || user.ID <= 0 {
		return util.Wrap(constant.ErrInvalidUser, "invalid user")
	}

	if err := uc.loginTokenRepo.DeleteByUser(ctx, user.ID); err != nil {
		return util.WrapStd(constant.ErrInternal, "delete login tokens failed", err)
	}

	if err := uc.webSessionRepo.DeleteByUser(ctx, user.ID); err != nil {
		return util.WrapStd(constant.ErrInternal, "delete web sessions failed", err)
	}
	return nil
}

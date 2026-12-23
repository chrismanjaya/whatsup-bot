package websession

import (
	"context"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/util"
)

type Logout struct {
	webSessionRepo WebSessionRepository
}

func NewLogout(webSessionRepo WebSessionRepository) *Logout {
	return &Logout{webSessionRepo: webSessionRepo}
}

// Execute ends the session of one browser.
func (uc *Logout) Execute(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	if err := uc.webSessionRepo.DeleteByHash(ctx, hashToken(token)); err != nil {
		return util.WrapStd(constant.ErrInternal, "delete web session failed", err)
	}
	return nil
}

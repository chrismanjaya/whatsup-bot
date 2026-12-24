package websession

import (
	"context"
	"errors"
	"time"
	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

// noticeLifetime is how long to keep trying. Later than this, the device list on the website tells more than an old message.
const noticeLifetime = 24 * time.Hour

type AnnounceLogins struct {
	loginNoticeRepo LoginNoticeRepository
	userRepo        UserRepository
	now             func() time.Time
}

func NewAnnounceLogins(loginNoticeRepo LoginNoticeRepository, userRepo UserRepository) *AnnounceLogins {
	return &AnnounceLogins{
		loginNoticeRepo: loginNoticeRepo,
		userRepo:        userRepo,
		now:             time.Now,
	}
}

// Execute hands every waiting notice to send. A notice goes away once it is sent, so one that fails is tried again on the next call and doesn't hold up the others.
func (uc *AnnounceLogins) Execute(ctx context.Context, send func(ctx context.Context, user *domain.User, notice *domain.LoginNotice) error) error {
	notices, err := uc.loginNoticeRepo.GetList(ctx)
	if err != nil {
		return util.WrapStd(constant.ErrInternal, "get login notices failed", err)
	}

	var failures []error
	for _, notice := range notices {
		if err := uc.announce(ctx, notice, send); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (uc *AnnounceLogins) announce(ctx context.Context, notice *domain.LoginNotice, send func(ctx context.Context, user *domain.User, notice *domain.LoginNotice) error) error {
	if uc.now().Sub(notice.SignedInAt) < noticeLifetime {
		user, err := uc.userRepo.FindByID(ctx, notice.UserID)
		if err != nil {
			return util.WrapStd(constant.ErrInternal, "find user failed", err)
		}
		if user != nil {
			if err := send(ctx, user, notice); err != nil {
				return util.WrapStd(constant.ErrInternal, "send login notice failed", err)
			}
		}
	}

	if err := uc.loginNoticeRepo.Delete(ctx, notice.ID); err != nil {
		return util.WrapStd(constant.ErrInternal, "delete login notice failed", err)
	}
	return nil
}

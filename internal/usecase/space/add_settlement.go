package space

import (
	"context"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/settlement"
	"whatsupbot/internal/util"
)

type (
	// AddSettlement saves a payment between the user and another member.
	AddSettlement struct {
		groupRepo GroupRepository
		recorder  SettlementRecorder
	}

	// SettlementInput is what the user typed for a payment.
	SettlementInput struct {
		MemberID   int64
		IsReceived bool // the member paid the user, instead of the user paying them
		Amount     int64
		Date       time.Time
	}
)

func NewAddSettlement(groupRepo GroupRepository, recorder SettlementRecorder) *AddSettlement {
	return &AddSettlement{groupRepo: groupRepo, recorder: recorder}
}

func (uc *AddSettlement) Execute(ctx context.Context, user *domain.User, group *domain.Group, input SettlementInput, now time.Time) (*domain.Settlement, error) {
	now = now.In(util.Jakarta) // the stored date keeps its time zone, and lists compare the day in it

	// validate access
	if _, err := getGroupMembers(ctx, uc.groupRepo, user, group); err != nil {
		return nil, err
	}

	// validate input: the recorder checks the rest
	if input.MemberID <= 0 {
		return nil, util.Wrap(constant.ErrMemberNotFound, "no member chosen")
	}
	if err := validateSettlementDate(input.Date, now, group); err != nil {
		return nil, err
	}

	// save settlement: one for today keeps the time, like in WhatsApp
	date := input.Date
	if dayOf(date) == dayOf(now) {
		date = now
	}
	result, err := uc.recorder.Execute(ctx, settlement.RecordRequest{
		User:       user,
		Group:      group,
		Amount:     input.Amount,
		IsReceived: input.IsReceived,
		Member:     settlement.MemberRef{UserID: input.MemberID},
		ReceivedAt: date,
	})
	if err != nil {
		return nil, util.Wrap(err, "save settlement failed")
	}
	return result.Settlements[0].Settlement, nil
}

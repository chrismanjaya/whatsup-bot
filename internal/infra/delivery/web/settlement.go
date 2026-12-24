package web

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/prediction"
	settlementuc "whatsupbot/internal/usecase/settlement"
	spaceuc "whatsupbot/internal/usecase/space"
)

const (
	settlementsPath = "settlements"

	fieldMember   = "member"
	fieldReceived = "received" // "1": the member paid the reader
	isReceived    = "1"
)

type (
	// settlementData is the form to record or change a payment, or its details.
	settlementData struct {
		formData
		detailsData
		IsDetails bool

		// new: between the reader and one of the others
		IsReceived bool
		Members    []memberOption

		// recorded before
		Payment  string // who paid whom, which can't be changed
		Payer    string
		Receiver string
		Recorder string // empty when it is the reader
		DayText  string
	}

	memberOption struct {
		ID         int64
		Person     personData
		IsSelected bool
	}
)

// handleSettlements adds the settlement routes. The personal space has none.
func (h *Handler) handleSettlements(mux *http.ServeMux) {
	routes := []struct {
		method, path string
		handle       entryHandler
	}{
		{http.MethodGet, "/new", h.newSettlement},
		{http.MethodPost, "", h.addSettlement},
		{http.MethodGet, "/{entry}", h.showSettlement},
		{http.MethodGet, "/{entry}/edit", h.editSettlement},
		{http.MethodPost, "/{entry}", h.updateSettlement},
		{http.MethodPost, "/{entry}/delete", h.deleteSettlement},
		{http.MethodPost, "/{entry}/restore", h.restoreSettlement},
	}
	for _, route := range routes {
		mux.Handle(route.method+" /groups/{id}/"+settlementsPath+route.path, compress(h.signedIn(h.inSpace(true, route.handle))))
	}
}

// newSettlement fills in what the balance says is owed, to the member in the address or else the first one.
func (h *Handler) newSettlement(w http.ResponseWriter, r *entryRequest) {
	balance, err := h.webService.GetBalance(r.Context(), r.user, r.group)
	if err != nil {
		renderEntryError(w, err)
		return
	}

	query := r.URL.Query()
	memberID, received := parseID(query.Get(fieldMember)), query.Get(fieldReceived) == isReceived
	var amount string
	for _, transfer := range balance.Transfers {
		other, isPaidToReader := otherSide(transfer, r.user)
		if other == nil {
			continue
		}
		if memberID == 0 {
			memberID, received = other.ID, isPaidToReader
		}
		if memberID == other.ID && received == isPaidToReader {
			amount = groupDigits(transfer.Amount)
			break
		}
	}

	data, ok := h.newSettlementForm(r, balance, memberID, received)
	if !ok {
		renderNotFound(w)
		return
	}
	data.Amount, data.Date = amount, data.MaxDate
	render(w, http.StatusOK, pageSettlement, data)
}

func (h *Handler) addSettlement(w http.ResponseWriter, r *entryRequest) {
	form := readForm(r.Request)
	amount, _ := prediction.ParseAmount(form.Amount) // 0 is refused
	input := spaceuc.SettlementInput{
		MemberID:   parseID(r.PostFormValue(fieldMember)),
		IsReceived: r.PostFormValue(fieldReceived) == isReceived,
		Amount:     amount,
		Date:       form.Date,
	}
	added, err := h.webService.AddSettlement(r.Context(), r.user, r.group, input, h.now())
	if err == nil {
		h.done(w, r, r.state.withoutFilter().withDay(startOfDay(added.SettlementDate)), notice{Kind: noticePaid, ID: added.ID})
		return
	}

	// show the form again
	balance, balanceErr := h.webService.GetBalance(r.Context(), r.user, r.group)
	if balanceErr != nil {
		renderEntryError(w, err)
		return
	}
	data, ok := h.newSettlementForm(r, balance, input.MemberID, input.IsReceived)
	if !ok {
		renderNotFound(w)
		return
	}
	renderSettlementForm(w, data, form, err)
}

// showSettlement shows the details of a payment to any member.
func (h *Handler) showSettlement(w http.ResponseWriter, r *entryRequest) {
	result, err := h.webService.FindSettlement(r.Context(), r.user, r.group, r.id)
	if err != nil {
		renderEntryError(w, err)
		return
	}

	data, settlement := h.savedSettlementData(r, result), result.Settlement
	data.IsDetails = true
	data.Title = data.Payment
	data.Amount = groupDigits(settlement.Amount)
	data.DayText = dayLabel(settlement.SettlementDate, h.now())
	if result.IsOwner {
		data.EditURL = r.state.settlementURL(entryPath(r.id) + "/edit")
		data.DeleteAction = r.state.settlementURL(entryPath(r.id) + "/delete")
	} else {
		data.Recorder = people{reader: r.user, members: result.Members}.find(settlement.RecordedBy).Name
	}
	render(w, http.StatusOK, pageSettlement, data)
}

func (h *Handler) editSettlement(w http.ResponseWriter, r *entryRequest) {
	data, settlement, ok := h.editSettlementForm(w, r)
	if !ok {
		return
	}
	data.Amount, data.Date = groupDigits(settlement.Amount), isoDay(settlement.SettlementDate)
	render(w, http.StatusOK, pageSettlement, data)
}

func (h *Handler) updateSettlement(w http.ResponseWriter, r *entryRequest) {
	form := readForm(r.Request)
	amount, _ := prediction.ParseAmount(form.Amount) // 0 is refused
	err := h.webService.UpdateSettlement(r.Context(), r.user, r.group, r.id, amount, form.Date, h.now())
	if err == nil {
		h.done(w, r, r.state.withDay(form.Date), notice{Kind: noticePaymentSaved, ID: r.id})
		return
	}
	if data, _, ok := h.editSettlementForm(w, r); ok {
		renderSettlementForm(w, data, form, err)
	}
}

func (h *Handler) deleteSettlement(w http.ResponseWriter, r *entryRequest) {
	if err := h.webService.DeleteSettlement(r.Context(), r.user, r.group, r.id); err != nil {
		renderEntryError(w, err)
		return
	}
	h.done(w, r, r.state, notice{Kind: noticePaymentDeleted, ID: r.id})
}

func (h *Handler) restoreSettlement(w http.ResponseWriter, r *entryRequest) {
	restored, err := h.webService.UndoDeleteSettlement(r.Context(), r.user, r.group, r.id)
	if err != nil {
		renderEntryError(w, err)
		return
	}
	h.done(w, r, r.state.withDay(startOfDay(restored.SettlementDate)), notice{Kind: noticePaymentRestored, ID: r.id})
}

// newSettlementForm reports false when there is nobody to settle with.
func (h *Handler) newSettlementForm(r *entryRequest, balance *settlementuc.Balance, memberID int64, received bool) (settlementData, bool) {
	data := h.newSettlementData(r)
	data.Title, data.SubmitText = "Settle up", "Record"
	data.IsNew = true
	data.Action = r.state.settlementURL("")
	data.IsReceived = received

	members := make([]*domain.GroupMember, 0, len(balance.Members))
	for _, member := range balance.Members {
		members = append(members, &domain.GroupMember{User: member.User})
	}
	p := people{reader: r.user, members: members}
	for _, member := range members {
		if member.User.ID != r.user.ID {
			data.Members = append(data.Members, memberOption{
				ID:         member.User.ID,
				Person:     p.find(member.User.ID),
				IsSelected: member.User.ID == memberID,
			})
		}
	}
	if len(data.Members) == 1 {
		data.Members[0].IsSelected = true
	}
	return data, len(data.Members) > 0
}

// editSettlementForm answers the request itself, and reports false, when the reader can't change the settlement.
func (h *Handler) editSettlementForm(w http.ResponseWriter, r *entryRequest) (settlementData, *domain.Settlement, bool) {
	result, err := h.webService.FindSettlement(r.Context(), r.user, r.group, r.id)
	if err == nil && !result.IsOwner {
		err = constant.ErrNotTransactionOwner
	}
	if err != nil {
		renderEntryError(w, err)
		return settlementData{}, nil, false
	}

	data := h.savedSettlementData(r, result)
	data.Title = "Edit payment"
	data.Action = r.state.settlementURL(entryPath(r.id))
	return data, result.Settlement, true
}

// savedSettlementData says who paid whom.
func (h *Handler) savedSettlementData(r *entryRequest, result *spaceuc.SettlementResult) settlementData {
	settlement, p := result.Settlement, people{reader: r.user, members: result.Members}
	data := h.newSettlementData(r)
	data.Payment = p.payment(settlement)
	data.Payer, data.Receiver = p.find(settlement.FromUserID).Name, p.find(settlement.ToUserID).Name
	return data
}

func (h *Handler) newSettlementData(r *entryRequest) settlementData {
	data := settlementData{formData: h.newFormData(r)}
	data.Note = data.Name + ". This only records a payment; it doesn't send money."
	if r.group.BalanceSince != nil {
		data.MinDate = isoDay(*r.group.BalanceSince)
	}
	return data
}

// renderSettlementForm shows the form again when a field is wrong, and an error page for anything else.
func renderSettlementForm(w http.ResponseWriter, data settlementData, form expenseForm, err error) {
	switch {
	case errors.Is(err, constant.ErrInvalidTransactionAmount):
		data.ErrorField, data.Error = fieldAmount, amountError
	case errors.Is(err, constant.ErrMemberNotFound):
		data.ErrorField, data.Error = fieldMember, "Choose who it was with."
	case errors.Is(err, constant.ErrFutureTransactionDate):
		data.ErrorField, data.Error = fieldDate, futureError
	case errors.Is(err, constant.ErrUnclearTransactionDate):
		data.ErrorField, data.Error = fieldDate, "Choose a date."
		if !form.Date.IsZero() && data.MinDate != "" {
			data.Error = "The balance starts on " + parseDay(data.MinDate).Format("2 January 2006") + ". Choose that day or later."
		}
	default:
		renderEntryError(w, err)
		return
	}

	data.Amount = form.Amount
	if !form.Date.IsZero() {
		data.Date = isoDay(form.Date)
	}
	render(w, http.StatusUnprocessableEntity, pageSettlement, data)
}

// otherSide returns who the transfer is with, and whether the reader receives it; nil when the reader has no part in it.
func otherSide(transfer settlementuc.Transfer, reader *domain.User) (*domain.User, bool) {
	switch reader.ID {
	case transfer.From.ID:
		return transfer.To, false
	case transfer.To.ID:
		return transfer.From, true
	default:
		return nil, false
	}
}

// settleURL opens the form with the transfer filled in; empty when the reader has no part in it.
func (s state) settleURL(transfer settlementuc.Transfer, reader *domain.User) string {
	other, isPaidToReader := otherSide(transfer, reader)
	if other == nil {
		return ""
	}
	values := url.Values{fieldMember: {strconv.FormatInt(other.ID, 10)}}
	if isPaidToReader {
		values.Set(fieldReceived, isReceived)
	}
	return s.settlementURL("/new") + "&" + values.Encode()
}

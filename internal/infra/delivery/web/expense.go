package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/usecase/prediction"
	spaceuc "whatsupbot/internal/usecase/space"
	"whatsupbot/internal/util"
)

const (
	expensesPath = "expenses"

	fieldAmount      = "amount"
	fieldDescription = "description"
	fieldCategory    = "category"
	fieldType        = "type"
	fieldDate        = "date"
	fieldText        = "text"
	fieldMore        = "more" // open the full form instead of saving

	paramCopy = "copy" // the expense that a new one starts from

	amountError = "Enter an amount up to Rp10 billion, like 45.000 or 45rb."
	futureError = "The date can't be in the future."

	// app.js sends this with a form it submits itself
	scriptHeader = "X-Requested-With"
)

type (
	// entryRequest is a request about the expenses or settlements of one space. Its address also carries the state of the page it came from, to return there.
	entryRequest struct {
		*http.Request
		user  *domain.User
		group *domain.Group // nil: the personal space
		state state
		id    int64 // 0 when the address names no entry
	}

	entryHandler func(w http.ResponseWriter, r *entryRequest)

	// formData is what the forms of expenses and settlements share.
	formData struct {
		Title    string
		Name     string // of the space
		Note     string
		IsNew    bool
		CloseURL string

		Action     string
		SubmitText string
		Error      string
		ErrorField string
		Amount     string
		Date       string
		MinDate    string // may be empty
		MaxDate    string
	}

	// detailsData is what can be done with an entry that is shown. An empty address hides its button.
	detailsData struct {
		EditURL      string
		DeleteAction string
		CopyURL      string // opens the form for a new one, filled in the same
	}

	// expenseData is the form to add or change an expense, or its details.
	expenseData struct {
		formData
		detailsData
		HasType     bool // the personal space: choose between expense and income
		IsIncome    bool
		Description string
		Category    string
		Categories  []categoryOption

		Entry   *entry // set: show it, without a form
		IsOwner bool
		DayText string
	}

	categoryOption struct {
		Value string
		Look  look
	}
)

// handleExpenses adds the expense routes of groups and of the personal space.
func (h *Handler) handleExpenses(mux *http.ServeMux) {
	routes := []struct {
		method, path string
		handle       entryHandler
	}{
		{http.MethodGet, "/new", h.newExpense},
		{http.MethodPost, "", h.addExpense},
		{http.MethodPost, "/quick", h.quickAddExpense},
		{http.MethodGet, "/{entry}", h.showExpense},
		{http.MethodGet, "/{entry}/edit", h.editExpense},
		{http.MethodPost, "/{entry}", h.updateExpense},
		{http.MethodPost, "/{entry}/move", h.moveExpense},
		{http.MethodPost, "/{entry}/delete", h.deleteExpense},
		{http.MethodPost, "/{entry}/restore", h.restoreExpense},
	}
	for _, route := range routes {
		path := expensesPath + route.path
		mux.Handle(route.method+" /groups/{id}/"+path, compress(h.signedIn(h.inSpace(true, route.handle))))
		mux.Handle(route.method+" /personal/"+path, compress(h.signedIn(h.inSpace(false, route.handle))))
	}
}

// inSpace opens the group in the address, or the personal space.
func (h *Handler) inSpace(isGroup bool, next entryHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, user *domain.User) {
		req := &entryRequest{Request: r, user: user}

		var groupID int64
		if isGroup {
			if groupID = parseID(r.PathValue("id")); groupID == 0 {
				renderNotFound(w)
				return
			}
			result, err := h.webService.OpenGroup(r.Context(), user, groupID)
			if err != nil {
				renderEntryError(w, err)
				return
			}
			req.group = result.Group
		}

		if value := r.PathValue("entry"); value != "" {
			if req.id = parseID(value); req.id == 0 {
				renderNotFound(w)
				return
			}
		}

		query := r.URL.Query()
		view, ok := findView(query.Get(paramView))
		if !ok {
			view.Key = defaultView
		}
		req.state = parseState(groupID, view.Key, query, h.now())
		next(w, req)
	}
}

// newExpense shows an empty form, or one filled in like the expense in the address. Nothing is saved yet.
func (h *Handler) newExpense(w http.ResponseWriter, r *entryRequest) {
	data := h.newExpenseForm(r)
	if value := r.URL.Query().Get(paramCopy); value != "" {
		result, err := h.webService.FindExpense(r.Context(), r.user, r.group, parseID(value))
		if err != nil {
			renderEntryError(w, err)
			return
		}
		data.fillFrom(result.Expense)
		render(w, http.StatusOK, pageExpense, data)
		return
	}

	data.Date = isoDay(r.state.Date)
	if !r.state.HasDay || data.Date > data.MaxDate {
		data.Date = data.MaxDate
	}
	render(w, http.StatusOK, pageExpense, data)
}

func (h *Handler) addExpense(w http.ResponseWriter, r *entryRequest) {
	h.saveNew(w, r, readForm(r.Request))
}

// quickAddExpense reads one line, such as "kopi 25rb". What it can't read is asked for in the full form.
func (h *Handler) quickAddExpense(w http.ResponseWriter, r *entryRequest) {
	line := prediction.ParseExpenseLine(r.PostFormValue(fieldText), parseDay(r.PostFormValue(fieldDate)), h.now())
	form := expenseForm{Description: line.Description, Date: line.Date}
	if line.IsIncome && r.group == nil {
		form.Type = domain.Income
	}
	if line.Amount > 0 {
		form.Amount = groupDigits(line.Amount)
	}
	if r.PostFormValue(fieldMore) != "" {
		data := h.newExpenseForm(r)
		data.fill(form)
		render(w, http.StatusOK, pageExpense, data)
		return
	}
	h.saveNew(w, r, form)
}

func (h *Handler) saveNew(w http.ResponseWriter, r *entryRequest, form expenseForm) {
	added, err := h.webService.AddExpense(r.Context(), r.user, r.group, form.input(), h.now())
	if err != nil {
		data := h.newExpenseForm(r)
		renderExpenseForm(w, data, form, err)
		return
	}

	// without the filter, which could hide the new expense
	h.done(w, r, r.state.withoutFilter().withDay(startOfDay(added.TransactionDate)), notice{Kind: noticeAdded, ID: added.ID})
}

// showExpense shows the details of an expense to anyone in its space.
func (h *Handler) showExpense(w http.ResponseWriter, r *entryRequest) {
	result, err := h.webService.FindExpense(r.Context(), r.user, r.group, r.id)
	if err != nil {
		renderEntryError(w, err)
		return
	}

	expense := result.Expense
	e := newExpenseEntry(expense, people{reader: r.user, members: result.Members}, r.state)
	data := h.newExpenseData(r)
	data.Title = expense.Description
	data.Entry = &e
	data.IsOwner = result.IsOwner
	data.IsIncome = e.IsIncome
	data.DayText = dayLabel(expense.TransactionDate, h.now())
	data.CopyURL = r.state.expenseURL("/new") + "&" + url.Values{paramCopy: {strconv.FormatInt(r.id, 10)}}.Encode()
	if result.IsOwner {
		data.EditURL = r.state.expenseURL(entryPath(r.id) + "/edit")
		data.DeleteAction = r.state.expenseURL(entryPath(r.id) + "/delete")
	}
	render(w, http.StatusOK, pageExpense, data)
}

func (h *Handler) editExpense(w http.ResponseWriter, r *entryRequest) {
	result, err := h.webService.FindExpense(r.Context(), r.user, r.group, r.id)
	if err == nil && !result.IsOwner {
		err = constant.ErrNotTransactionOwner
	}
	if err != nil {
		renderEntryError(w, err)
		return
	}

	data := h.editExpenseForm(r)
	data.fillFrom(result.Expense)
	render(w, http.StatusOK, pageExpense, data)
}

func (h *Handler) updateExpense(w http.ResponseWriter, r *entryRequest) {
	form := readForm(r.Request)
	if err := h.webService.UpdateExpense(r.Context(), r.user, r.group, r.id, form.input(), h.now()); err != nil {
		renderExpenseForm(w, h.editExpenseForm(r), form, err)
		return
	}
	h.done(w, r, r.state.withDay(form.Date), notice{Kind: noticeSaved, ID: r.id})
}

// moveExpense changes the day: from dragging in the calendar, or undoing that.
func (h *Handler) moveExpense(w http.ResponseWriter, r *entryRequest) {
	date := parseDay(r.PostFormValue(fieldDate))
	previous, err := h.webService.MoveExpense(r.Context(), r.user, r.group, r.id, date, h.now())
	if err != nil {
		renderEntryError(w, err)
		return
	}
	h.done(w, r, r.state.withDay(date), notice{Kind: noticeMoved, ID: r.id, From: isoDay(previous)})
}

func (h *Handler) deleteExpense(w http.ResponseWriter, r *entryRequest) {
	if err := h.webService.DeleteExpense(r.Context(), r.user, r.group, r.id); err != nil {
		renderEntryError(w, err)
		return
	}
	h.done(w, r, r.state, notice{Kind: noticeDeleted, ID: r.id})
}

func (h *Handler) restoreExpense(w http.ResponseWriter, r *entryRequest) {
	restored, err := h.webService.UndoDeleteExpense(r.Context(), r.user, r.group, r.id)
	if err != nil {
		renderEntryError(w, err)
		return
	}
	h.done(w, r, r.state.withDay(startOfDay(restored.TransactionDate)), notice{Kind: noticeRestored, ID: r.id})
}

// done returns to the page the user came from, with a notice of what was done.
func (h *Handler) done(w http.ResponseWriter, r *entryRequest, s state, n notice) {
	target := n.addTo(s)
	if r.Header.Get(scriptHeader) != "" {
		// the script opens the page itself, so it is only sent once
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r.Request, target, http.StatusSeeOther)
}

func (h *Handler) newExpenseData(r *entryRequest) expenseData {
	data := expenseData{formData: h.newFormData(r), HasType: r.group == nil}
	data.Note = "Personal. Only you can see it."
	if r.group != nil {
		data.Note = data.Name + ". Split equally between the members."
	}
	return data
}

func (h *Handler) newFormData(r *entryRequest) formData {
	data := formData{SubmitText: "Save", Name: personalName, CloseURL: r.state.url(), MaxDate: isoDay(h.now())}
	if r.group != nil {
		data.Name = groupName(r.group)
	}
	return data
}

func (h *Handler) newExpenseForm(r *entryRequest) expenseData {
	data := h.newExpenseData(r)
	data.Title, data.SubmitText = "Add "+r.state.noun(), "Add"
	data.IsNew = true
	data.Action = r.state.expenseURL("")
	data.Categories = append([]categoryOption{{Look: autoLook}}, categoryOptions...)
	return data
}

func (h *Handler) editExpenseForm(r *entryRequest) expenseData {
	data := h.newExpenseData(r)
	data.Title = "Edit " + r.state.noun()
	data.Action = r.state.expenseURL(entryPath(r.id))
	data.Categories = categoryOptions
	return data
}

// expenseForm is what was typed, kept as it is to show it again next to an error.
type expenseForm struct {
	Type        domain.TransactionType
	Amount      string
	Description string
	Category    string
	Date        time.Time // zero when it can't be read
}

func readForm(r *http.Request) expenseForm {
	return expenseForm{
		Type:        domain.TransactionType(r.PostFormValue(fieldType)),
		Amount:      r.PostFormValue(fieldAmount),
		Description: r.PostFormValue(fieldDescription),
		Category:    r.PostFormValue(fieldCategory),
		Date:        parseDay(r.PostFormValue(fieldDate)),
	}
}

func (f expenseForm) input() spaceuc.ExpenseInput {
	amount, _ := prediction.ParseAmount(f.Amount) // 0 is refused
	return spaceuc.ExpenseInput{
		Type:        f.Type,
		Description: f.Description,
		Amount:      amount,
		Category:    domain.Category(f.Category),
		Date:        f.Date,
	}
}

// renderExpenseForm shows the form again when a field is wrong, and an error page for anything else.
func renderExpenseForm(w http.ResponseWriter, data expenseData, form expenseForm, err error) {
	switch {
	case errors.Is(err, constant.ErrInvalidTransactionAmount):
		data.ErrorField, data.Error = fieldAmount, amountError
	case errors.Is(err, constant.ErrInvalidDescription):
		data.ErrorField, data.Error = fieldDescription, "Say what it was for, in up to 100 characters."
	case errors.Is(err, constant.ErrFutureTransactionDate):
		data.ErrorField, data.Error = fieldDate, futureError
	case errors.Is(err, constant.ErrUnclearTransactionDate):
		data.ErrorField, data.Error = fieldDate, "Choose a date."
	default:
		renderEntryError(w, err)
		return
	}

	data.fill(form)
	render(w, http.StatusUnprocessableEntity, pageExpense, data)
}

// fillFrom shows a saved expense.
func (d *expenseData) fillFrom(expense spaceuc.Expense) {
	d.Description = expense.Description
	d.Category = lookupCategory(expense.Category).String()
	d.IsIncome = expense.Type == domain.Income
	d.Date = isoDay(expense.TransactionDate)
	if expense.Amount > 0 {
		d.Amount = groupDigits(expense.Amount)
	}
}

// fill shows what was typed.
func (d *expenseData) fill(form expenseForm) {
	d.IsIncome = form.Type == domain.Income
	d.Amount, d.Description, d.Category = form.Amount, form.Description, form.Category
	if !form.Date.IsZero() {
		d.Date = isoDay(form.Date)
	}
}

func renderEntryError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, constant.ErrTransactionNotFound), errors.Is(err, constant.ErrSettlementNotFound), errors.Is(err, constant.ErrGroupNotFound):
		renderNotFound(w)
	case errors.Is(err, constant.ErrNotTransactionOwner):
		render(w, http.StatusForbidden, pageMessage, messageData{
			Title: "You can't change this",
			Text:  "Only the person who added it can.",
		})
	case errors.Is(err, constant.ErrInvalidRequest), errors.Is(err, constant.ErrFutureTransactionDate), errors.Is(err, constant.ErrUnclearTransactionDate):
		render(w, http.StatusBadRequest, pageMessage, messageData{
			Title: "That can't be saved",
			Text:  "Nothing was changed. Go back and try again.",
		})
	default:
		util.LogError("change web entry failed", err)
		renderInternalError(w)
	}
}

const (
	noticeAdded    = "added"
	noticeSaved    = "saved"
	noticeMoved    = "moved"
	noticeDeleted  = "deleted"
	noticeRestored = "restored"

	noticePaid            = "paid"
	noticePaymentSaved    = "payment-saved"
	noticePaymentDeleted  = "payment-deleted"
	noticePaymentRestored = "payment-restored"

	paramNotice     = "done"
	paramNoticeID   = "id"
	paramNoticeFrom = "from"
)

type (
	// notice says what was just done. It travels in the address, so it holds no text: only what is needed to write it.
	notice struct {
		Kind string
		ID   int64
		From string // moved: the day it was on
	}

	noticeData struct {
		Text       string
		UndoAction string // empty when it can't be undone
		UndoDate   string
	}
)

func (n notice) addTo(s state) string {
	values := s.values()
	values.Set(paramNotice, n.Kind)
	values.Set(paramNoticeID, strconv.FormatInt(n.ID, 10))
	if n.From != "" {
		values.Set(paramNoticeFrom, n.From)
	}
	target := spacePath(s.GroupID, s.View) + "?" + values.Encode()
	if s.View != viewTransactions {
		return target
	}
	switch n.Kind {
	case noticeAdded, noticeSaved, noticeMoved, noticeRestored:
		target += "#" + entryAnchor(true, n.ID)
	case noticePaid, noticePaymentSaved, noticePaymentRestored:
		target += "#" + entryAnchor(false, n.ID)
	}
	return target
}

// newNotice reads the notice in the address. It returns nil when there is none, or when it isn't about an entry of the reader.
func (h *Handler) newNotice(ctx context.Context, req *spaceRequest, values url.Values) *noticeData {
	if values.Get(paramNotice) == noticeDeviceOut {
		return &noticeData{Text: "Device signed out"}
	}

	id := parseID(values.Get(paramNoticeID))
	if id == 0 {
		return nil
	}
	path := entryPath(id)
	if values.Get(paramNotice) == noticeDeleted {
		return &noticeData{Text: capitalize(req.state.noun()) + " deleted", UndoAction: req.state.expenseURL(path + "/restore")}
	}

	var data noticeData
	switch values.Get(paramNotice) {
	case noticeAdded, noticeMoved:
		result, err := h.webService.FindExpense(ctx, req.user, req.group, id)
		if err != nil || !result.IsOwner {
			return nil
		}
		if values.Get(paramNotice) == noticeAdded {
			data.Text = "Added " + result.Expense.Description + " as " + lookOf(result.Expense.Category).Label
			break
		}
		data.Text = "Moved to " + dateLabel(result.Expense.TransactionDate, req.today)
		if from := parseDay(values.Get(paramNoticeFrom)); !from.IsZero() && isoDay(from) != isoDay(result.Expense.TransactionDate) {
			data.UndoAction, data.UndoDate = req.state.expenseURL(path+"/move"), isoDay(from)
		}
	case noticeSaved:
		data.Text = "Changes saved"
	case noticeRestored:
		data.Text = capitalize(req.state.noun()) + " restored"
	case noticePaid:
		result, err := h.webService.FindSettlement(ctx, req.user, req.group, id)
		if err != nil || !result.IsOwner {
			return nil
		}
		p := people{reader: req.user, members: result.Members}
		data.Text = "Recorded: " + p.payment(result.Settlement) + " " + rupiah(result.Settlement.Amount)
	case noticePaymentSaved:
		data.Text = "Changes saved"
	case noticePaymentDeleted:
		data.Text, data.UndoAction = "Payment deleted", req.state.settlementURL(path+"/restore")
	case noticePaymentRestored:
		data.Text = "Payment restored"
	default:
		return nil
	}
	return &data
}

func entryPath(id int64) string {
	return "/" + strconv.FormatInt(id, 10)
}

// entryAnchor is the ID of an entry on the page. Expenses and settlements are numbered apart.
func entryAnchor(isExpense bool, id int64) string {
	if isExpense {
		return "expense-" + strconv.FormatInt(id, 10)
	}
	return "settlement-" + strconv.FormatInt(id, 10)
}

// parseDay returns the zero time for anything that is not a day.
func parseDay(value string) time.Time {
	day, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(value), util.Jakarta)
	if err != nil {
		return time.Time{}
	}
	return day
}

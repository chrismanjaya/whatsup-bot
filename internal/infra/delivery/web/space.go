package web

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

const (
	viewCalendar     = "calendar"
	viewTransactions = "transactions"
	viewBalance      = "balance"
	viewHistory      = "history"

	defaultView = viewCalendar

	personalName = "Personal"
)

type viewInfo struct {
	Key          string
	Label        string
	Icon         string // svg path
	Page         string
	IsMonthly    bool // shows one month, with links to the others
	IsFilterable bool
}

// views are the tabs of a space, in order.
var views = []viewInfo{
	{Key: viewCalendar, Label: "Calendar", Icon: "M4 6h16v14H4zM4 10h16M8 3v4M16 3v4", Page: pageCalendar, IsMonthly: true, IsFilterable: true},
	{Key: viewTransactions, Label: "Transactions", Icon: "M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01", Page: pageTransactions, IsMonthly: true, IsFilterable: true},
	{Key: viewBalance, Label: "Balance", Icon: "M12 4v16M7 20h10M5 7h14M5 7l-2.5 6h5zM19 7l-2.5 6h5z", Page: pageBalance, IsMonthly: true},
	{Key: viewHistory, Label: "History", Icon: "M12 7v5l3 2M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", Page: pageHistory},
}

// home opens the user's first group, or their personal space when they are in no group.
func (h *Handler) home(w http.ResponseWriter, r *http.Request, user *domain.User) {
	result, err := h.webService.OpenGroup(r.Context(), user, 0)
	if err != nil {
		util.LogError("open web home failed", err)
		renderInternalError(w)
		return
	}

	var groupID int64
	if result.Group != nil {
		groupID = result.Group.ID
	}
	http.Redirect(w, r, spacePath(groupID, defaultView), http.StatusSeeOther)
}

func (h *Handler) group(w http.ResponseWriter, r *http.Request, user *domain.User) {
	groupID := parseID(r.PathValue("id"))
	if groupID == 0 {
		renderNotFound(w)
		return
	}
	h.space(w, r, user, groupID)
}

// personal shows the signed-in user's private expenses and income. The address holds no user, so there is nothing to change to see someone else's.
func (h *Handler) personal(w http.ResponseWriter, r *http.Request, user *domain.User) {
	h.space(w, r, user, 0)
}

// space shows one view of a group, or of the user's personal space when groupID is 0.
func (h *Handler) space(w http.ResponseWriter, r *http.Request, user *domain.User, groupID int64) {
	// the short address, as shared in the group
	viewKey := r.PathValue("view")
	if viewKey == "" {
		http.Redirect(w, r, spacePath(groupID, defaultView), http.StatusSeeOther)
		return
	}

	view, ok := findView(viewKey)
	if !ok {
		renderNotFound(w)
		return
	}

	// open the space; the personal one needs the group list too, for the picker
	result, err := h.webService.OpenGroup(r.Context(), user, groupID)
	if err != nil {
		h.renderSpaceError(w, view, err)
		return
	}
	group := result.Group
	if groupID == 0 {
		group = nil
	}

	// build the view
	req := spaceRequest{
		user:   user,
		group:  group,
		state:  parseState(groupID, view.Key, r.URL.Query(), h.now()),
		before: parseID(r.URL.Query().Get(paramBefore)),
		today:  h.now().In(util.Jakarta),
	}
	content, err := h.buildView(r.Context(), &req)
	if err != nil {
		h.renderSpaceError(w, view, err)
		return
	}

	devices, err := h.webService.ListDevices(r.Context(), user, h.sessionToken(r))
	if err != nil {
		h.renderSpaceError(w, view, err)
		return
	}

	data := newSpaceData(user, group, result.Groups, view, req.state, req.today)
	data.User.Devices = newDevicesData(devices, req.today)
	data.HasDays = view.Key == viewCalendar
	data.HidesSide, data.HidesDays = hiddenPanels(r)
	data.Filter = req.filter
	data.Content = content
	data.Notice = h.newNotice(r.Context(), &req, r.URL.Query())
	render(w, http.StatusOK, view.Page, data)
}

// panelsCookie lists the side panels the reader has hidden. app.js writes it; reading it here keeps them from flashing by on every page.
const panelsCookie = "panels"

func hiddenPanels(r *http.Request) (side, days bool) {
	cookie, err := r.Cookie(panelsCookie)
	if err != nil {
		return false, false
	}
	names := strings.Split(cookie.Value, ".")
	return slices.Contains(names, "no-side"), slices.Contains(names, "no-days")
}

func (h *Handler) renderSpaceError(w http.ResponseWriter, view viewInfo, err error) {
	if errors.Is(err, constant.ErrGroupNotFound) {
		renderNotFound(w)
		return
	}
	util.LogError("open web space failed", err, "view", view.Key)
	renderInternalError(w)
}

type spaceRequest struct {
	user   *domain.User
	group  *domain.Group // nil: the personal space
	state  state
	before int64 // history: only changes older than this event
	today  time.Time

	filter *filterData // set by the views that have one
}

func (h *Handler) buildView(ctx context.Context, req *spaceRequest) (any, error) {
	switch req.state.View {
	case viewCalendar:
		return h.buildCalendar(ctx, req)
	case viewTransactions:
		return h.buildTransactions(ctx, req)
	case viewBalance:
		return h.buildBalance(ctx, req)
	default:
		return h.buildHistory(ctx, req)
	}
}

func (h *Handler) buildCalendar(ctx context.Context, req *spaceRequest) (any, error) {
	result, err := h.webService.GetEntries(ctx, req.user, req.group, gridOf(req.state.Date))
	if err != nil {
		return nil, util.Wrap(err, "get calendar entries failed")
	}

	entries := newEntries(result, req.user, req.state)
	monthEntries := entriesOf(entries, req.state.Date)
	req.state = req.state.selectDay(monthEntries, req.today)
	req.filter = newFilterData(result, req.user, req.state)

	// the balance, or what was spent in the personal space
	if req.group == nil {
		total, _ := sumExpenses(monthEntries)
		summary := summaryData{Title: req.state.Date.Format("January"), Label: "Spent", Amount: rupiah(total)}
		if income := sumIncome(monthEntries); income > 0 {
			summary.Income = rupiah(income)
		}
		return newCalendarData(entries, req.state, req.today, summary), nil
	}
	balance, err := h.webService.GetBalance(ctx, req.user, req.group)
	if err != nil {
		return nil, util.Wrap(err, "get calendar balance failed")
	}
	return newCalendarData(entries, req.state, req.today, newBalanceSummary(balance, req.user)), nil
}

func (h *Handler) buildTransactions(ctx context.Context, req *spaceRequest) (any, error) {
	result, err := h.webService.GetEntries(ctx, req.user, req.group, periodOf(req.state.Date))
	if err != nil {
		return nil, util.Wrap(err, "get month entries failed")
	}

	req.filter = newFilterData(result, req.user, req.state)
	return newMonthData(newEntries(result, req.user, req.state), result.PreviousDay, req.state), nil
}

func (h *Handler) buildBalance(ctx context.Context, req *spaceRequest) (any, error) {
	// the month before too, to compare
	period := periodOf(req.state.Date)
	period.Start = period.Start.AddDate(0, -1, 0)
	result, err := h.webService.GetEntries(ctx, req.user, req.group, period)
	if err != nil {
		return nil, util.Wrap(err, "get months to compare failed")
	}
	if req.group == nil {
		return newPersonalBalanceData(result, req.user, req.state), nil
	}

	balance, err := h.webService.GetBalance(ctx, req.user, req.group)
	if err != nil {
		return nil, util.Wrap(err, "get balance failed")
	}
	return newBalanceData(balance, result, req.user, req.state, req.today), nil
}

func (h *Handler) buildHistory(ctx context.Context, req *spaceRequest) (any, error) {
	result, err := h.webService.GetHistory(ctx, req.user, req.group, req.before)
	if err != nil {
		return nil, util.Wrap(err, "get history failed")
	}
	return newHistoryData(result, req.user, req.state, req.today), nil
}

func newSpaceData(user *domain.User, group *domain.Group, groups []*domain.Group, view viewInfo, s state, today time.Time) spaceData {
	data := spaceData{
		User:       newUserData(user),
		Name:       personalName,
		IsPersonal: group == nil,
		HasNoGroup: len(groups) == 0,
		View:       view,
		Heading:    view.Label,
		AddURL:     s.expenseURL("/new"),
		AddLabel:   "Add " + s.noun(),
		Mini:       newMiniData(s, today),
	}
	if group != nil {
		data.Name = groupName(group)
	}

	if view.IsMonthly {
		data.PreviousURL = s.withMonth(-1).url()
		data.NextURL = s.withMonth(1).url()
		data.TodayURL = s.withDay(startOfDay(today)).url()
	}
	if view.Key == viewCalendar || view.Key == viewBalance {
		data.Heading = monthLabel(s.Date)
	}

	for _, tab := range views {
		data.Tabs = append(data.Tabs, linkData{
			Label:     tab.Label,
			Icon:      tab.Icon,
			URL:       s.withView(tab.Key).url(),
			IsCurrent: tab.Key == view.Key,
		})
	}

	// another space opens the same view and month, without the filter
	other := s.withoutFilter()
	for _, g := range groups {
		other.GroupID = g.ID
		data.Spaces = append(data.Spaces, linkData{
			Label:     groupName(g),
			URL:       other.url(),
			IsCurrent: group != nil && g.ID == group.ID,
		})
	}
	other.GroupID = 0
	data.Spaces = append(data.Spaces, linkData{
		Label:     personalName,
		URL:       other.url(),
		IsCurrent: group == nil,
		IsPrivate: true,
	})
	return data
}

func findView(key string) (viewInfo, bool) {
	for _, view := range views {
		if view.Key == key {
			return view, true
		}
	}
	return viewInfo{}, false
}

// groupName hides the WhatsApp ID that stands in until the bot learns the group's name.
func groupName(group *domain.Group) string {
	if group.Name == "" || group.Name == group.JID {
		return "WhatsApp group"
	}
	return group.Name
}

func newUserData(user *domain.User) userData {
	return userData{Name: user.Name, Initial: initialOf(user.Name), Limit: websessionuc.SessionLimit}
}

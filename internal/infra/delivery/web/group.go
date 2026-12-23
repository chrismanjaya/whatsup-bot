package web

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const defaultView = "calendar"

type viewInfo struct {
	Key     string
	Label   string
	Icon    string // svg path
	Text    string // shown until the view is built
	Command string // does the same in WhatsApp; empty when nothing does
}

// views are the tabs of a group, in order.
var views = []viewInfo{
	{Key: "calendar", Label: "Calendar", Icon: "M4 6h16v14H4zM4 10h16M8 3v4M16 3v4", Text: "Your expenses by day will show here soon. Until then, ask in WhatsApp:", Command: "trx this month"},
	{Key: "transactions", Label: "Transactions", Icon: "M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01", Text: "Your list of expenses will show here soon. Until then, ask in WhatsApp:", Command: "trx this month"},
	{Key: "balance", Label: "Balance", Icon: "M12 4v16M7 20h10M5 7h14M5 7l-2.5 6h5zM19 7l-2.5 6h5z", Text: "Who owes whom will show here soon. Until then, ask in the WhatsApp group:", Command: "settle"},
	{Key: "history", Label: "History", Icon: "M12 7v5l3 2M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18z", Text: "Every change to the group's expenses will show here soon."},
}

// home opens the user's first group.
func (h *Handler) home(w http.ResponseWriter, r *http.Request, user *domain.User) {
	result, err := h.webService.OpenGroup(r.Context(), user, 0)
	if err != nil {
		util.LogError("open web home failed", err)
		renderInternalError(w)
		return
	}

	if result.Group == nil {
		render(w, http.StatusOK, pageNoGroup, noGroupData{User: newUserData(user)})
		return
	}
	http.Redirect(w, r, groupPath(result.Group.ID, defaultView), http.StatusSeeOther)
}

func (h *Handler) group(w http.ResponseWriter, r *http.Request, user *domain.User) {
	groupID := parseID(r.PathValue("id"))
	if groupID == 0 {
		renderNotFound(w)
		return
	}

	// the short address, as shared in the group
	viewKey := r.PathValue("view")
	if viewKey == "" {
		http.Redirect(w, r, groupPath(groupID, defaultView), http.StatusSeeOther)
		return
	}

	current, ok := findView(viewKey)
	if !ok {
		renderNotFound(w)
		return
	}

	result, err := h.webService.OpenGroup(r.Context(), user, groupID)
	if errors.Is(err, constant.ErrGroupNotFound) {
		renderNotFound(w)
		return
	}
	if err != nil {
		util.LogError("open web group failed", err)
		renderInternalError(w)
		return
	}

	data := groupData{
		User:      newUserData(user),
		GroupName: groupName(result.Group),
		View:      current,
	}
	for _, view := range views {
		data.Tabs = append(data.Tabs, linkData{
			Label:     view.Label,
			Icon:      view.Icon,
			URL:       groupPath(groupID, view.Key),
			IsCurrent: view.Key == current.Key,
		})
	}
	for _, group := range result.Groups {
		data.Groups = append(data.Groups, linkData{
			Label:     groupName(group),
			URL:       groupPath(group.ID, current.Key),
			IsCurrent: group.ID == groupID,
		})
	}

	render(w, http.StatusOK, pageGroup, data)
}

func findView(key string) (viewInfo, bool) {
	for _, view := range views {
		if view.Key == key {
			return view, true
		}
	}
	return viewInfo{}, false
}

func groupPath(groupID int64, view string) string {
	return fmt.Sprintf("/groups/%d/%s", groupID, view)
}

// groupName hides the WhatsApp ID that stands in until the bot learns the group's name.
func groupName(group *domain.Group) string {
	if group.Name == "" || group.Name == group.JID {
		return "WhatsApp group"
	}
	return group.Name
}

func newUserData(user *domain.User) userData {
	initial, _ := utf8.DecodeRuneInString(strings.TrimSpace(user.Name))
	return userData{
		Name:    user.Name,
		Initial: string(unicode.ToUpper(initial)),
	}
}

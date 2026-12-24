package web

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"whatsupbot/internal/domain"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

// noticeDeviceOut is the notice after signing out another device. Unlike the others it is about no entry.
const noticeDeviceOut = "device-out"

type (
	deviceData struct {
		ID        int64
		Name      string
		SignedIn  string
		LastUsed  string // empty for the current device
		IsCurrent bool
	}

	// userAgentName is a name for browsers or systems whose User-Agent has mark.
	userAgentName struct {
		mark string
		name string
	}
)

var (
	// the first match wins: most browsers also claim to be Chrome, and Chrome claims to be Safari
	browserNames = []userAgentName{
		{"Edg", "Edge"}, // Edg, EdgA and EdgiOS
		{"OPR/", "Opera"},
		{"OPT/", "Opera"},
		{"SamsungBrowser/", "Samsung Internet"},
		{"FxiOS/", "Firefox"},
		{"Firefox/", "Firefox"},
		{"CriOS/", "Chrome"},
		{"Chrome/", "Chrome"},
		{"Safari/", "Safari"},
	}

	// iPhones also claim to be a Mac, and Android to be Linux
	systemNames = []userAgentName{
		{"iPhone", "iPhone"},
		{"iPad", "iPad"},
		{"Android", "Android"},
		{"Windows", "Windows"},
		{"CrOS", "ChromeOS"},
		{"Macintosh", "Mac"},
		{"Linux", "Linux"},
	}
)

// deviceName turns a User-Agent into something a person recognizes, like "Chrome on Mac". The result only ever holds the names above: a visitor picks their User-Agent, and this ends up in a WhatsApp message.
func deviceName(userAgent string) string {
	browser, system := nameIn(browserNames, userAgent), nameIn(systemNames, userAgent)
	switch {
	case browser != "" && system != "":
		return browser + " on " + system
	case browser != "":
		return browser
	case system != "":
		return system
	default:
		return domain.UnknownDevice
	}
}

func nameIn(names []userAgentName, userAgent string) string {
	for _, n := range names {
		if strings.Contains(userAgent, n.mark) {
			return n.name
		}
	}
	return ""
}

// logoutDevice signs out one of the user's devices, and goes back to the page the menu was opened on.
func (h *Handler) logoutDevice(w http.ResponseWriter, r *http.Request, user *domain.User) {
	id := parseID(r.PathValue("id"))
	if id == 0 {
		renderNotFound(w)
		return
	}

	if err := h.webService.LogoutDevice(r.Context(), user, id); err != nil {
		util.LogError("web logout device failed", err)
		renderInternalError(w)
		return
	}

	http.Redirect(w, r, backTo(r, noticeDeviceOut), http.StatusSeeOther)
}

// backTo is the page of this site the form was on, showing notice. Only its path and query are used, so it can't lead to another site.
func backTo(r *http.Request, notice string) string {
	from, err := url.Parse(r.Referer())
	if err != nil || !strings.HasPrefix(from.Path, "/") || strings.HasPrefix(from.Path, "//") {
		return "/"
	}

	values := from.Query()
	values.Del(paramNoticeID)
	values.Del(paramNoticeFrom)
	values.Set(paramNotice, notice)
	return (&url.URL{Path: from.Path, RawQuery: values.Encode()}).String()
}

func newDevicesData(devices []websessionuc.Device, today time.Time) []deviceData {
	result := make([]deviceData, 0, len(devices))
	for _, device := range devices {
		data := deviceData{
			ID:        device.Session.ID,
			Name:      device.Session.Device,
			SignedIn:  momentLabel(device.Session.CreatedAt, today),
			IsCurrent: device.IsCurrent,
		}
		if !device.IsCurrent {
			data.LastUsed = momentLabel(device.Session.LastUsedAt, today)
		}
		result = append(result, data)
	}
	return result
}

// momentLabel is a day and time, like "Today, 09:12".
func momentLabel(moment, today time.Time) string {
	return dayLabel(moment, today) + ", " + moment.In(util.Jakarta).Format("15:04")
}

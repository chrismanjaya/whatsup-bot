package web

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"whatsupbot/internal/constant"
	websessionuc "whatsupbot/internal/usecase/websession"
	"whatsupbot/internal/util"
)

const (
	sessionCookie = "session"
	// browsers only accept a __Host- cookie over https and for this exact host
	secureCookiePrefix = "__Host-"
)

// showLogin asks to confirm a sign-in link. Opening the link does not spend it, so a link preview cannot use it up.
func (h *Handler) showLogin(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")

	user, err := h.webService.FindLogin(r.Context(), token)
	if err != nil {
		renderLoginError(w, err)
		return
	}

	render(w, http.StatusOK, pageLogin, loginData{
		UserName: user.Name,
		Token:    token,
		GroupID:  parseID(r.URL.Query().Get("group")),
		Limit:    websessionuc.SessionLimit,
	})
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	result, err := h.webService.Login(r.Context(), websessionuc.LoginInput{
		LoginToken:    r.PostFormValue("token"),
		Device:        deviceName(r.UserAgent()),
		ReplacedToken: h.sessionToken(r),
	})
	if err != nil {
		renderLoginError(w, err)
		return
	}

	h.setSessionCookie(w, result.Token, result.ExpiresAt)

	path := "/"
	if groupID := parseID(r.PostFormValue("group")); groupID > 0 {
		path = spacePath(groupID, defaultView)
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.webService.Logout(r.Context(), h.sessionToken(r)); err != nil {
		util.LogError("web logout failed", err)
		renderInternalError(w)
		return
	}

	h.setSessionCookie(w, "", time.Unix(1, 0))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func renderLoginError(w http.ResponseWriter, err error) {
	if !errors.Is(err, constant.ErrInvalidLogin) {
		util.LogError("web login failed", err)
		renderInternalError(w)
		return
	}

	render(w, http.StatusGone, pageMessage, messageData{
		Title:   "This link doesn't work any more",
		Text:    "Sign-in links work once, for 10 minutes. Send this in WhatsApp to get a new one:",
		Command: "web",
	})
}

func (h *Handler) cookieName() string {
	if h.isSecure {
		return secureCookiePrefix + sessionCookie
	}
	return sessionCookie
}

func (h *Handler) sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(h.cookieName())
	if err != nil {
		return ""
	}
	return cookie.Value
}

// setSessionCookie saves the session in the browser; an expiry in the past removes it.
func (h *Handler) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName(),
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		Secure:   h.isSecure,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode, // Lax, so the group address opened from WhatsApp stays signed in
	})
}

// parseID returns 0 for anything that is not a positive ID.
func parseID(text string) int64 {
	id, err := strconv.ParseInt(text, 10, 64)
	if err != nil || id < 0 {
		return 0
	}
	return id
}

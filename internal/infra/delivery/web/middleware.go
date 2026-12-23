package web

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"whatsupbot/internal/constant"
	"whatsupbot/internal/domain"
	"whatsupbot/internal/util"
)

const (
	// everything is served by this site; no inline scripts or styles
	contentSecurityPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

	strictTransportSecurity = "max-age=31536000"
)

type userHandler func(w http.ResponseWriter, r *http.Request, user *domain.User)

// secureHeaders sets the headers every response needs. Pages are never stored, so signing out really hides them; static files override that.
func (h *Handler) secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Robots-Tag", "noindex, nofollow")
		header.Set("Referrer-Policy", "same-origin") // a sign-in link must not leak to another site
		header.Set("Cache-Control", "no-store")
		if h.isSecure {
			header.Set("Strict-Transport-Security", strictTransportSecurity)
		}

		next.ServeHTTP(w, r)
	})
}

// signedIn passes the signed-in user on, or shows visitors how to sign in.
func (h *Handler) signedIn(next userHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := h.webService.Authenticate(r.Context(), h.sessionToken(r))
		if errors.Is(err, constant.ErrInvalidSession) {
			render(w, http.StatusUnauthorized, pageWelcome, nil)
			return
		}
		if err != nil {
			util.LogError("authenticate web session failed", err)
			renderInternalError(w)
			return
		}

		next(w, r, user)
	}
}

// rateLimiter allows each visitor a number of requests per window.
type rateLimiter struct {
	limit  int
	window time.Duration
	now    func() time.Time

	mu      sync.Mutex
	started time.Time
	counts  map[string]int
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:  limit,
		window: window,
		now:    time.Now,
		counts: map[string]int{},
	}
}

func (l *rateLimiter) allow(visitor string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// every window starts empty, so the map cannot keep growing
	if now := l.now(); now.Sub(l.started) >= l.window {
		l.started = now
		clear(l.counts)
	}

	l.counts[visitor]++
	return l.counts[visitor] <= l.limit
}

func (l *rateLimiter) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(visitorIP(r)) {
			render(w, http.StatusTooManyRequests, pageMessage, messageData{
				Title: "Too many tries",
				Text:  "Wait a minute, then open your sign-in link again.",
			})
			return
		}
		next(w, r)
	}
}

// visitorIP is the address Caddy saw. Caddy adds it as the last entry of X-Forwarded-For, so earlier entries, which a visitor can fake, are ignored.
func visitorIP(r *http.Request) string {
	if forwarded := r.Header.Values("X-Forwarded-For"); len(forwarded) > 0 {
		entries := strings.Split(forwarded[len(forwarded)-1], ",")
		return strings.TrimSpace(entries[len(entries)-1])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

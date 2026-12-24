package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"whatsupbot/internal/infra/service"
	"whatsupbot/internal/util"
)

const (
	readTimeout     = 10 * time.Second
	writeTimeout    = 30 * time.Second
	idleTimeout     = 60 * time.Second
	shutdownTimeout = 10 * time.Second

	maxHeaderBytes = 32 << 10
	maxBodyBytes   = 16 << 10

	// sign-in requests allowed per visitor
	loginLimit  = 20
	loginWindow = time.Minute
)

type (
	Handler struct {
		server     *http.Server
		webService *service.Web
		isSecure   bool
		now        func() time.Time
	}

	Config struct {
		Addr     string
		IsSecure bool // the site is served over https
	}
)

func NewHandler(cfg Config, webService *service.Web) *Handler {
	h := &Handler{
		webService: webService,
		isSecure:   cfg.IsSecure,
		now:        time.Now,
	}

	limiter := newRateLimiter(loginLimit, loginWindow)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.Handle("GET /static/", compress(staticHandler()))
	mux.HandleFunc("GET /login/{token}", limiter.wrap(h.showLogin))
	mux.HandleFunc("POST /login", limiter.wrap(h.login))
	mux.HandleFunc("POST /logout", h.logout)
	mux.HandleFunc("POST /devices/{id}/logout", h.signedIn(h.logoutDevice))
	mux.HandleFunc("GET /{$}", h.signedIn(h.home))
	mux.HandleFunc("GET /groups/{id}", h.signedIn(h.group))
	mux.Handle("GET /groups/{id}/{view}", compress(h.signedIn(h.group)))
	mux.HandleFunc("GET /personal", h.signedIn(h.personal))
	mux.Handle("GET /personal/{view}", compress(h.signedIn(h.personal)))
	h.handleExpenses(mux)
	h.handleSettlements(mux)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { renderNotFound(w) })

	// rejects forms sent from other websites
	crossOrigin := http.NewCrossOriginProtection()

	h.server = &http.Server{
		Addr:           cfg.Addr,
		Handler:        h.secureHeaders(crossOrigin.Handler(http.MaxBytesHandler(mux, maxBodyBytes))),
		ReadTimeout:    readTimeout,
		WriteTimeout:   writeTimeout,
		IdleTimeout:    idleTimeout,
		MaxHeaderBytes: maxHeaderBytes,
	}
	return h
}

// Serve blocks until the server stops. It returns nil after a graceful Shutdown.
func (h *Handler) Serve() error {
	if err := h.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return util.Wrap(err, "serve web failed")
	}
	return nil
}

func (h *Handler) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, shutdownTimeout)
	defer cancel()

	return h.server.Shutdown(ctx)
}

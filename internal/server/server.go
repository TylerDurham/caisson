// Package server is caisson's HTTP server.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/a-h/templ"

	"github.com/TylerDurham/caisson/internal/auth"
	"github.com/TylerDurham/caisson/internal/database/store"
	"github.com/TylerDurham/caisson/internal/web"
)

// Pinger reports whether the database is reachable. *pgxpool.Pool satisfies it.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Auth is the part of *auth.Service the server uses. Tests can fake it.
type Auth interface {
	Login(ctx context.Context, email, password, userAgent string) (string, auth.User, error)
	Authenticate(ctx context.Context, token string) (auth.User, error)
	Logout(ctx context.Context, token string) error
	NeedsSetup(ctx context.Context) (bool, error)
	CreateFirstAdmin(ctx context.Context, name, email, password, userAgent string) (string, auth.User, error)
}

// Server holds the dependencies shared by the HTTP handlers.
type Server struct {
	db           Pinger
	queries      *store.Queries
	auth         Auth
	log          *slog.Logger
	loginLimiter *ipLimiter
}

// New returns a Server. queries may be nil in tests that don't call the
// JSON API.
func New(db Pinger, queries *store.Queries, a Auth, log *slog.Logger) *Server {
	return &Server{
		db:           db,
		queries:      queries,
		auth:         a,
		log:          log,
		loginLimiter: newIPLimiter(loginAttemptsPerMinute),
	}
}

// Handler returns all routes, wrapped in CSRF protection and request logging.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Public.
	mux.HandleFunc("GET /healthz", s.handleHealthz)
	mux.HandleFunc("GET /readyz", s.handleReadyz)
	mux.Handle("GET /static/", http.StripPrefix("/static/", web.StaticHandler()))

	// Signing in and out.
	mux.Handle("GET /setup", s.withUser(http.HandlerFunc(s.handleSetupForm)))
	mux.Handle("POST /setup", http.HandlerFunc(s.handleSetup))
	mux.Handle("GET /login", s.withUser(http.HandlerFunc(s.handleLoginForm)))
	mux.Handle("POST /login", http.HandlerFunc(s.handleLogin))
	mux.Handle("POST /logout", http.HandlerFunc(s.handleLogout))
	mux.Handle("GET /manufacturers", s.withUser(s.requirePageUser(http.HandlerFunc(s.handleManufacturersPage))))
	mux.Handle("GET /manufacturers/{slug}", s.withUser(s.requirePageUser(http.HandlerFunc(s.handleManufacturerPage))))

	// Signed-in pages and API.
	mux.Handle("GET /{$}", s.withUser(s.requirePageUser(http.HandlerFunc(s.handleHome))))
	mux.Handle("GET /api/manufacturers", s.withUser(s.requireAPIUser(http.HandlerFunc(s.handleListManufacturers))))
	mux.Handle("GET /api/cartridges", s.withUser(s.requireAPIUser(http.HandlerFunc(s.handleListCartridges))))

	// CrossOriginProtection rejects cross-site POSTs (CSRF) using the
	// browser's Sec-Fetch-Site and Origin headers, so forms need no tokens.
	csrf := http.NewCrossOriginProtection()
	return s.logRequests(csrf.Handler(mux))
}

// handleHealthz reports that the process is up. It never touches the
// database, so a slow or down database doesn't get the container restarted.
func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleReadyz reports whether caisson can serve requests, i.e. whether the
// database is reachable.
func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		s.log.Warn("readiness check failed", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListManufacturers(w http.ResponseWriter, r *http.Request) {
	ms, err := s.queries.ListManufacturers(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, ms)
}

func (s *Server) handleListCartridges(w http.ResponseWriter, r *http.Request) {
	cs, err := s.queries.ListCartridges(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

// render writes a templ component as an HTML response.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		s.log.Error("render failed", "path", r.URL.Path, "err", err)
	}
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	if isAPI(r) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	http.Error(w, "Something went wrong. Please try again.", http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// logRequests logs one line per request. Health checks and static files are
// logged at debug level so they don't flood the logs.
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		level := slog.LevelInfo
		switch {
		case r.URL.Path == "/healthz", r.URL.Path == "/readyz", len(r.URL.Path) > 8 && r.URL.Path[:8] == "/static/":
			level = slog.LevelDebug
		}
		s.log.Log(r.Context(), level, "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).Round(time.Microsecond).String(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

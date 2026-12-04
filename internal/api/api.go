// Package api holds the HTTP layer for Zen Drift: the Hall of Legends
// endpoints, rate limiting and the embedded static game files.
//
// It is used by two entrypoints — the standalone binary (main.go) and the
// tests — and holds no global state.
package api

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Options configures a server.
type Options struct {
	Static      fs.FS  // the public/ directory
	DatabaseURL string // empty means "no leaderboard"
	Logger      *slog.Logger
	// Rate limits, per client IP. Zero values fall back to the defaults.
	WritePerMinute int
	ReadPerMinute  int
}

type server struct {
	static  http.Handler
	store   Store
	log     *slog.Logger
	writes  *limiter
	reads   *limiter
	started time.Time
}

const (
	maxBodyBytes = 8 << 10 // 8 KiB, same as the old Express limit
	topLimit     = 10
)

// New builds the full application handler: static files plus /api routes.
func New(opts Options) http.Handler {
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}

	writeLimit := opts.WritePerMinute
	if writeLimit <= 0 {
		writeLimit = 20
	}
	readLimit := opts.ReadPerMinute
	if readLimit <= 0 {
		readLimit = 120
	}

	s := &server{
		static:  staticHandler(opts.Static),
		log:     logger,
		writes:  newLimiter(writeLimit, time.Minute),
		reads:   newLimiter(readLimit, time.Minute),
		started: time.Now(),
	}

	if opts.DatabaseURL != "" {
		store, err := newPostgres(opts.DatabaseURL, logger)
		if err != nil {
			logger.Error("database unavailable, leaderboard disabled", "err", err)
		} else {
			s.store = store
		}
	} else {
		logger.Warn("DATABASE_URL is not set — the game plays, the Hall of Legends stays empty")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/legends", s.handleListLegends)
	mux.HandleFunc("POST /api/legends", s.handleSaveLegend)
	mux.HandleFunc("GET /api/version", s.handleVersion)
	// Anything else under /api is a 404 in JSON, not the HTML game.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
	})
	mux.Handle("/", s.static)

	return securityHeaders(s.withLogging(mux))
}

/* --------------------------------------------------------------- handlers */

func (s *server) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"server":  "go",
		"go":      goVersion(),
		"uptime":  time.Since(s.started).Truncate(time.Second).String(),
		"storage": storageKind(s.store),
	})
}

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if s.store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok": false, "db": false, "reason": "DATABASE_URL missing",
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ok": false, "db": false, "reason": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "db": true})
}

func (s *server) handleListLegends(w http.ResponseWriter, r *http.Request) {
	if !s.reads.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Rate limit exceeded."})
		return
	}
	if s.store == nil {
		writeJSON(w, http.StatusOK, []Entry{})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	entries, err := s.store.Top(ctx, topLimit)
	if err != nil {
		s.log.Error("legends read failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, entries)
}

func (s *server) handleSaveLegend(w http.ResponseWriter, r *http.Request) {
	if !s.writes.allow(clientIP(r)) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "Too many requests, please slow down."})
		return
	}
	if s.store == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "Hall of Legends is not configured"})
		return
	}

	var body struct {
		HeroName   string `json:"heroName"`
		Level      int    `json:"level"`
		RunSeconds int    `json:"runSeconds"`
		Kills      int    `json:"kills"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid payload structure"})
		return
	}

	entry, problem := validateEntry(body.HeroName, body.Level, body.RunSeconds, body.Kills)
	if problem != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": problem})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	id, err := s.store.Save(ctx, entry)
	if err != nil {
		s.log.Error("legends write failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "id": id})
}

/* ---------------------------------------------------------------- helpers */

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func storageKind(store Store) string {
	if store == nil {
		return "none"
	}
	return "postgres"
}

// clientIP trusts X-Forwarded-For only as far as the first entry, which is what
// every reverse proxy (Vercel, Railway, Fly, nginx) puts there.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

func (s *server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		// Static asset noise is not worth a log line.
		if strings.HasPrefix(r.URL.Path, "/api/") || rec.status >= 400 {
			s.log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"bytes", rec.bytes,
				"ms", float64(time.Since(start).Microseconds())/1000,
			)
		}
	})
}

// staticHandler serves the embedded game files with sensible cache headers.
func staticHandler(files fs.FS) http.Handler {
	if files == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.NotFound(w, r)
		})
	}
	fileServer := http.FileServerFS(files)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		_, err := fs.Stat(files, path)
		if err != nil {
			// Unknown path: give the SPA its index so a deep link still boots.
			if !strings.Contains(path, ".") {
				serveIndex(w, r, files)
				return
			}
			http.NotFound(w, r)
			return
		}
		// The HTML shell must never be cached, or players get an old build.
		if strings.HasSuffix(path, ".html") {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			// Assets are versioned with ?v=N in the markup.
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		fileServer.ServeHTTP(w, r)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, files fs.FS) {
	data, err := fs.ReadFile(files, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func goVersion() string {
	return runtime.Version()
}

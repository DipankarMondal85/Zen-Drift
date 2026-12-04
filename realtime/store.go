package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	_ "github.com/lib/pq" // Postgres driver (vendored, zero dependencies)
)

// Entry is one row of the Hall of Legends, shaped for the game client.
type Entry struct {
	HeroName   string `json:"hero_name"`
	Level      int    `json:"level"`
	RunSeconds int    `json:"run_seconds"`
	Kills      int    `json:"kills"`
}

// Store is the persistence boundary: the WebSocket gateway is tested against a
// fake, production uses Postgres.
type Store interface {
	Ping(ctx context.Context) error
	Top(ctx context.Context, limit int) ([]Entry, error)
	Save(ctx context.Context, entry Entry) (int64, error)
	Close() error
}

// errNoDatabase means "not connected yet"; the caller turns it into a message.
var errNoDatabase = errors.New("database unavailable")

/* -------------------------------------------------------------- postgres */

type postgres struct {
	db  *sql.DB
	log *slog.Logger

	mu          sync.Mutex
	schemaReady bool
}

// normalizeDSN keeps libpq's own parsing but makes the SSL default explicit:
// a hosted Postgres (Neon, Supabase, RDS) needs TLS, a local one usually does
// not, and sslmode=disable in the URL says so.
func normalizeDSN(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty DATABASE_URL")
	}
	if !strings.HasPrefix(raw, "postgres://") && !strings.HasPrefix(raw, "postgresql://") {
		return raw, nil // keyword/value DSN: leave it alone
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid DATABASE_URL: %w", err)
	}
	query := parsed.Query()
	query.Del("uselibpqcompat") // a node-postgres flag, not a libpq one
	if query.Get("sslmode") == "" {
		query.Set("sslmode", "require")
	}
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func newPostgres(rawURL string, log *slog.Logger) (*postgres, error) {
	dsn, err := normalizeDSN(rawURL)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	p := &postgres{db: db, log: log}

	// A serverless database may be asleep; retry the first ping a few times.
	var pingErr error
	for attempt := 1; attempt <= 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		pingErr = db.PingContext(ctx)
		cancel()
		if pingErr == nil {
			break
		}
		log.Warn("database ping failed, retrying", "attempt", attempt, "err", pingErr)
		time.Sleep(time.Duration(attempt) * 400 * time.Millisecond)
	}
	if pingErr != nil {
		_ = db.Close()
		return nil, pingErr
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := p.ensureSchema(ctx); err != nil {
		// Serve anyway: the next request retries.
		log.Warn("could not create the legends table yet", "err", err)
	}
	return p, nil
}

// ensureSchema creates the table once, and again after a failure.
func (p *postgres) ensureSchema(ctx context.Context) error {
	p.mu.Lock()
	if p.schemaReady {
		p.mu.Unlock()
		return nil
	}
	p.mu.Unlock()

	_, err := p.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS legends (
			id SERIAL PRIMARY KEY,
			hero_name VARCHAR(40) NOT NULL,
			level INTEGER NOT NULL,
			run_seconds INTEGER NOT NULL,
			kills INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`)
	if err != nil {
		return err
	}

	p.mu.Lock()
	p.schemaReady = true
	p.mu.Unlock()
	return nil
}

func (p *postgres) Ping(ctx context.Context) error {
	if err := p.db.PingContext(ctx); err != nil {
		return err
	}
	return p.ensureSchema(ctx)
}

func (p *postgres) Top(ctx context.Context, limit int) ([]Entry, error) {
	if err := p.ensureSchema(ctx); err != nil {
		return nil, err
	}
	rows, err := p.db.QueryContext(ctx,
		`SELECT hero_name, level, run_seconds, kills
		   FROM legends
		  ORDER BY run_seconds ASC, level DESC
		  LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]Entry, 0, limit)
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.HeroName, &entry.Level, &entry.RunSeconds, &entry.Kills); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func (p *postgres) Save(ctx context.Context, entry Entry) (int64, error) {
	if err := p.ensureSchema(ctx); err != nil {
		return 0, err
	}
	var id int64
	err := p.db.QueryRowContext(ctx,
		`INSERT INTO legends (hero_name, level, run_seconds, kills)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		entry.HeroName, entry.Level, entry.RunSeconds, entry.Kills,
	).Scan(&id)
	return id, err
}

func (p *postgres) Close() error {
	return p.db.Close()
}

/* ------------------------------------------------------------- lazy store */

// lazyStore connects on first use and keeps retrying after a failure, so a
// gateway that started while the database was down starts working again as
// soon as it comes back — without a restart.
type lazyStore struct {
	dsn string
	log *slog.Logger

	mu       sync.Mutex
	inner    *postgres
	retryAt  time.Time
	cooldown time.Duration
	connect  func(string, *slog.Logger) (*postgres, error)
}

func newLazyStore(dsn string, log *slog.Logger) *lazyStore {
	return &lazyStore{
		dsn:      dsn,
		log:      log,
		cooldown: 5 * time.Second,
		connect:  newPostgres,
	}
}

func (l *lazyStore) get() (*postgres, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.inner != nil {
		return l.inner, nil
	}
	if time.Now().Before(l.retryAt) {
		return nil, errNoDatabase
	}
	inner, err := l.connect(l.dsn, l.log)
	if err != nil {
		l.retryAt = time.Now().Add(l.cooldown)
		return nil, err
	}
	l.inner = inner
	return inner, nil
}

func (l *lazyStore) Ping(ctx context.Context) error {
	inner, err := l.get()
	if err != nil {
		return err
	}
	return inner.Ping(ctx)
}

func (l *lazyStore) Top(ctx context.Context, limit int) ([]Entry, error) {
	inner, err := l.get()
	if err != nil {
		return nil, err
	}
	return inner.Top(ctx, limit)
}

func (l *lazyStore) Save(ctx context.Context, entry Entry) (int64, error) {
	inner, err := l.get()
	if err != nil {
		return 0, err
	}
	id, err := inner.Save(ctx, entry)
	if err != nil {
		// Drop the connection so the next attempt reconnects.
		l.mu.Lock()
		if l.inner == inner {
			l.inner = nil
		}
		l.mu.Unlock()
	}
	return id, err
}

func (l *lazyStore) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.inner != nil {
		err := l.inner.Close()
		l.inner = nil
		return err
	}
	return nil
}

/* ------------------------------------------------------------ validation */

// validateEntry checks a submitted run and returns the row to store, or a
// message describing what is wrong with it.
func validateEntry(name string, level, runSeconds, kills int) (Entry, string) {
	clean := strings.TrimSpace(name)
	if clean == "" {
		return Entry{}, "Hero name must be 1-16 characters"
	}
	var trimmed []rune
	for _, r := range clean {
		if unicode.IsControl(r) {
			continue
		}
		trimmed = append(trimmed, r)
	}
	if len(trimmed) == 0 || len(trimmed) > 16 {
		return Entry{}, "Hero name must be 1-16 characters"
	}

	if level < 1 || level > 99 {
		return Entry{}, "Invalid level"
	}
	if runSeconds < 0 || runSeconds > 86400 {
		return Entry{}, "Invalid run time"
	}
	if kills < 0 || kills > 100000 {
		return Entry{}, "Invalid kill count"
	}

	return Entry{
		HeroName:   html.EscapeString(string(trimmed)),
		Level:      level,
		RunSeconds: runSeconds,
		Kills:      kills,
	}, ""
}

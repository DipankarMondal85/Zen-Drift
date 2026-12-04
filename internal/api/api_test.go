package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

/* ------------------------------------------------------------- fake store */

type fakeStore struct {
	entries []Entry
	nextID  int64
	failOn  string // "top" | "save" | "ping"
	saved   []Entry
}

func (f *fakeStore) Ping(ctx context.Context) error {
	if f.failOn == "ping" {
		return errors.New("db down")
	}
	return nil
}

func (f *fakeStore) Top(ctx context.Context, limit int) ([]Entry, error) {
	if f.failOn == "top" {
		return nil, errors.New("boom")
	}
	if len(f.entries) > limit {
		return f.entries[:limit], nil
	}
	return f.entries, nil
}

func (f *fakeStore) Save(ctx context.Context, entry Entry) (int64, error) {
	if f.failOn == "save" {
		return 0, errors.New("boom")
	}
	f.nextID++
	f.saved = append(f.saved, entry)
	return f.nextID, nil
}

func (f *fakeStore) Close() error { return nil }

/* ---------------------------------------------------------------- helpers */

func testFiles() fstest.MapFS {
	return fstest.MapFS{
		"index.html":     &fstest.MapFile{Data: []byte("<!doctype html><title>Zen Drift</title>")},
		"style.css":      &fstest.MapFile{Data: []byte("body{margin:0}")},
		"main.js":        &fstest.MapFile{Data: []byte("console.log('game')")},
		"engine/game.js": &fstest.MapFile{Data: []byte("export const x = 1;")},
	}
}

func newTestServer(t *testing.T, store Store) http.Handler {
	t.Helper()
	s := &server{
		static:  staticHandler(testFiles()),
		store:   store,
		log:     discardLogger(),
		writes:  newLimiter(3, time.Minute),
		reads:   newLimiter(100, time.Minute),
		started: timeNow(),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/legends", s.handleListLegends)
	mux.HandleFunc("POST /api/legends", s.handleSaveLegend)
	mux.HandleFunc("GET /api/version", s.handleVersion)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found"})
	})
	mux.Handle("/", s.static)
	return mux
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("bad JSON %q: %v", rec.Body.String(), err)
	}
	return out
}

/* ------------------------------------------------------------------ tests */

func TestHealthReportsDatabase(t *testing.T) {
	rec := do(t, newTestServer(t, &fakeStore{}), "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := decode[map[string]any](t, rec)
	if body["ok"] != true || body["db"] != true {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestHealthWithoutDatabaseIs503(t *testing.T) {
	rec := do(t, newTestServer(t, nil), "GET", "/api/health", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestHealthWhenDatabaseIsDown(t *testing.T) {
	rec := do(t, newTestServer(t, &fakeStore{failOn: "ping"}), "GET", "/api/health", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestListLegends(t *testing.T) {
	store := &fakeStore{entries: []Entry{
		{HeroName: "Kiran", Level: 6, RunSeconds: 412, Kills: 37},
		{HeroName: "Babai", Level: 3, RunSeconds: 620, Kills: 12},
	}}
	rec := do(t, newTestServer(t, store), "GET", "/api/legends", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	entries := decode[[]Entry](t, rec)
	if len(entries) != 2 || entries[0].HeroName != "Kiran" || entries[0].RunSeconds != 412 {
		t.Fatalf("unexpected entries %+v", entries)
	}
}

func TestListLegendsWithNoDatabaseReturnsEmptyArray(t *testing.T) {
	rec := do(t, newTestServer(t, nil), "GET", "/api/legends", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("status = %d body = %q, want 200 []", rec.Code, rec.Body.String())
	}
}

func TestSaveLegend(t *testing.T) {
	store := &fakeStore{}
	rec := do(t, newTestServer(t, store), "POST", "/api/legends",
		`{"heroName":"Kiran","level":6,"runSeconds":412,"kills":37}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s, want 200", rec.Code, rec.Body.String())
	}
	body := decode[map[string]any](t, rec)
	if body["success"] != true {
		t.Fatalf("unexpected body %v", body)
	}
	if len(store.saved) != 1 {
		t.Fatalf("store got %d rows, want 1", len(store.saved))
	}
	if got := store.saved[0]; got.HeroName != "Kiran" || got.Level != 6 || got.RunSeconds != 412 || got.Kills != 37 {
		t.Fatalf("stored %+v", got)
	}
}

func TestSaveLegendEscapesMarkup(t *testing.T) {
	store := &fakeStore{}
	rec := do(t, newTestServer(t, store), "POST", "/api/legends",
		`{"heroName":"<script>","level":2,"runSeconds":10,"kills":1}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if store.saved[0].HeroName != "&lt;script&gt;" {
		t.Fatalf("stored %q, want escaped", store.saved[0].HeroName)
	}
}

func TestSaveLegendRejectsBadPayloads(t *testing.T) {
	cases := map[string]string{
		"missing name":     `{"level":2,"runSeconds":10,"kills":1}`,
		"long name":        `{"heroName":"this-name-is-way-too-long","level":2,"runSeconds":10,"kills":1}`,
		"level too low":    `{"heroName":"A","level":0,"runSeconds":10,"kills":1}`,
		"level too high":   `{"heroName":"A","level":100,"runSeconds":10,"kills":1}`,
		"negative time":    `{"heroName":"A","level":2,"runSeconds":-5,"kills":1}`,
		"time too long":    `{"heroName":"A","level":2,"runSeconds":99999,"kills":1}`,
		"negative kills":   `{"heroName":"A","level":2,"runSeconds":10,"kills":-1}`,
		"not json":         `nonsense`,
		"unknown field":    `{"heroName":"A","level":2,"runSeconds":10,"kills":1,"cheat":true}`,
		"fractional level": `{"heroName":"A","level":2.5,"runSeconds":10,"kills":1}`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			store := &fakeStore{}
			rec := do(t, newTestServer(t, store), "POST", "/api/legends", payload)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if len(store.saved) != 0 {
				t.Fatalf("a rejected payload was stored: %+v", store.saved)
			}
		})
	}
}

func TestSaveLegendWithoutDatabaseIs503(t *testing.T) {
	rec := do(t, newTestServer(t, nil), "POST", "/api/legends",
		`{"heroName":"A","level":2,"runSeconds":10,"kills":1}`)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestWrongMethodIsRejected(t *testing.T) {
	rec := do(t, newTestServer(t, &fakeStore{}), "DELETE", "/api/legends", "")
	if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 405 or 404", rec.Code)
	}
}

func TestUnknownAPIPathIsJSON404(t *testing.T) {
	rec := do(t, newTestServer(t, &fakeStore{}), "GET", "/api/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %q, want JSON", ct)
	}
}

func TestRateLimitStopsTheFourthWrite(t *testing.T) {
	handler := newTestServer(t, &fakeStore{})
	payload := `{"heroName":"A","level":2,"runSeconds":10,"kills":1}`
	for i := 0; i < 3; i++ {
		if rec := do(t, handler, "POST", "/api/legends", payload); rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i+1, rec.Code)
		}
	}
	rec := do(t, handler, "POST", "/api/legends", payload)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("fourth request status = %d, want 429", rec.Code)
	}
}

func TestStaticFiles(t *testing.T) {
	handler := newTestServer(t, &fakeStore{})

	rec := do(t, handler, "GET", "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Zen Drift") {
		t.Fatalf("index: status = %d body = %q", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("index cache-control = %q, want no-cache", cc)
	}

	rec = do(t, handler, "GET", "/style.css", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "body{margin:0}") {
		t.Fatalf("css: status = %d", rec.Code)
	}

	rec = do(t, handler, "GET", "/engine/game.js", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "export const") {
		t.Fatalf("nested asset: status = %d body = %q", rec.Code, rec.Body.String())
	}

	rec = do(t, handler, "GET", "/missing.js", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing file: status = %d, want 404", rec.Code)
	}

	// A deep link with no extension boots the game instead of 404-ing.
	rec = do(t, handler, "GET", "/play/now", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Zen Drift") {
		t.Fatalf("deep link: status = %d", rec.Code)
	}
}

func TestVersionReportsGo(t *testing.T) {
	rec := do(t, newTestServer(t, &fakeStore{}), "GET", "/api/version", "")
	body := decode[map[string]string](t, rec)
	if body["server"] != "go" || body["storage"] != "postgres" {
		t.Fatalf("unexpected version body %v", body)
	}
}

/* --------------------------------------------------------------- units */

func TestNormalizeDSN(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"postgres://u:p@h:5432/db", "postgres://u:p@h:5432/db?sslmode=require", false},
		{"postgresql://u:p@h/db?sslmode=disable", "postgresql://u:p@h/db?sslmode=disable", false},
		{"postgres://u:p@h/db?uselibpqcompat=true&sslmode=disable", "postgres://u:p@h/db?sslmode=disable", false},
		{"host=localhost dbname=zen", "host=localhost dbname=zen", false},
		{"", "", true},
	}
	for _, c := range cases {
		got, err := normalizeDSN(c.in)
		if c.wantErr {
			if err == nil {
				t.Fatalf("normalizeDSN(%q) should fail", c.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("normalizeDSN(%q) error: %v", c.in, err)
		}
		if got != c.want {
			t.Fatalf("normalizeDSN(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestClientIPUsesForwardedHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	if got := clientIP(req); got != "203.0.113.9" {
		t.Fatalf("clientIP = %q", got)
	}
	req.Header.Del("X-Forwarded-For")
	req.RemoteAddr = "198.51.100.4:5555"
	if got := clientIP(req); got != "198.51.100.4" {
		t.Fatalf("clientIP = %q", got)
	}
}

func TestLimiterWindowResets(t *testing.T) {
	l := newLimiter(2, 50*time.Millisecond)
	if !l.allow("ip") || !l.allow("ip") {
		t.Fatal("first two requests should pass")
	}
	if l.allow("ip") {
		t.Fatal("third request should be blocked")
	}
	time.Sleep(60 * time.Millisecond)
	if !l.allow("ip") {
		t.Fatal("window should have reset")
	}
	if !l.allow("other-ip") {
		t.Fatal("limits are per client")
	}
}

/* ------------------------------------------------- small test conveniences */

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func timeNow() time.Time { return time.Now() }

package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/rzhbadhon/teamboard/internal/config"
	"github.com/rzhbadhon/teamboard/internal/service"
)

func TestFrontendServing(t *testing.T) {
	env := newTestEnv(t)

	rr := env.do(http.MethodGet, "/", nil, nil, "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Teamboard") {
		t.Fatalf("index: %d %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("content type = %q", ct)
	}

	// Client-side routes fall back to index.html.
	rr = env.do(http.MethodGet, "/people", nil, nil, "")
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), "Teamboard") {
		t.Fatalf("spa fallback: %d %s", rr.Code, rr.Body.String())
	}

	// Static assets are served with cache headers.
	rr = env.do(http.MethodGet, "/assets/app.js", nil, nil, "")
	if rr.Code != http.StatusOK || rr.Body.String() != "console.log('app')" {
		t.Fatalf("asset: %d %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset cache header = %q", rr.Header().Get("Cache-Control"))
	}

	// Unknown API routes stay JSON 404s.
	rr = env.do(http.MethodGet, "/api/v1/does-not-exist", nil, nil, "")
	if rr.Code != http.StatusNotFound || errorCode(t, rr) != "not_found" {
		t.Fatalf("api 404: %d %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("api 404 content type = %q", ct)
	}
}

func TestFrontendNotBuilt(t *testing.T) {
	cfg := config.Default()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	// An empty filesystem simulates a fresh clone without a Vite build.
	engine := New(cfg, &service.Services{Cfg: cfg}, fstest.MapFS{}, logger)

	rr := httptest.NewRecorder()
	engine.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "frontend is not built") {
		t.Fatalf("body = %q", rr.Body.String())
	}
}

package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/config"
)

// newTestServer builds a server with a nil database; the routes under test
// never touch it.
func newTestServer() *Server {
	cfg := config.Load()
	cfg.JWTSecret = "test-secret"
	return NewServer(nil, cfg, []byte(cfg.JWTSecret))
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	newTestServer().Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var body healthResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("status = %q, want %q", body.Status, "ok")
	}
}

func TestUnknownRoute(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/nope", nil)
	rec := httptest.NewRecorder()

	newTestServer().Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestProtectedRoutesRejectMissingToken(t *testing.T) {
	for _, path := range []string{"/api/v1/meshes", "/api/v1/auth/me", "/api/v1/jobs/x/events"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		newTestServer().Router().ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s: status = %d, want %d", path, rec.Code, http.StatusUnauthorized)
		}
	}
}

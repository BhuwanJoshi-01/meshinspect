package httpapi

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/config"
)

// newTestServer builds a server with a nil database; the routes under test
// never touch it.
func newTestServer() *Server {
	cfg := config.Load()
	cfg.JWTSecret = "test-secret"
	return NewServer(nil, cfg, []byte(cfg.JWTSecret))
}

// testToken signs a session token the test server will accept.
func testToken(t *testing.T) string {
	t.Helper()
	token, err := auth.IssueToken([]byte("test-secret"), "user-1", "test@meshinspect.test")
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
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

func TestUploadRejectsOversizedBody(t *testing.T) {
	cfg := config.Load()
	cfg.MaxUploadBytes = 16
	server := NewServer(nil, cfg, []byte("test-secret"))

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "big.stl")
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write(make([]byte, 1024)); err != nil {
		t.Fatalf("write part: %v", err)
	}
	_ = writer.WriteField("unit", "mm")
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/meshes", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+testToken(t))
	rec := httptest.NewRecorder()

	server.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestUploadRejectsWrongExtension(t *testing.T) {
	server := newTestServer()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "notes.txt")
	if err != nil {
		t.Fatalf("form file: %v", err)
	}
	if _, err := part.Write([]byte("hello")); err != nil {
		t.Fatalf("write part: %v", err)
	}
	_ = writer.WriteField("unit", "mm")
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/meshes", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+testToken(t))
	rec := httptest.NewRecorder()

	server.Router().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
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

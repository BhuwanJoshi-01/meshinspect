// Package httpapi wires the HTTP surface of the MeshInspect API.
package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgconn"
)

// Server holds the dependencies every handler needs.
type Server struct {
	DB        *sql.DB
	Cfg       config.Config
	JWTSecret []byte
}

// NewServer builds the API server with its middleware stack and routes.
func NewServer(db *sql.DB, cfg config.Config, jwtSecret []byte) *Server {
	return &Server{DB: db, Cfg: cfg, JWTSecret: jwtSecret}
}

// Router returns the chi router for this server.
func (s *Server) Router() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", s.handleHealthz)

	r.Route("/api/v1", func(v1 chi.Router) {
		v1.Post("/auth/register", s.handleRegister)
		v1.Post("/auth/login", s.handleLogin)

		v1.Group(func(authed chi.Router) {
			authed.Use(auth.Middleware(s.JWTSecret))
			authed.Get("/auth/me", s.handleMe)
			authed.Post("/meshes", s.handleUpload)
			authed.Get("/projects", s.handleListProjects)
			authed.Post("/projects", s.handleCreateProject)
			authed.Patch("/projects/{projectID}", s.handleRenameProject)
			authed.Delete("/projects/{projectID}", s.handleDeleteProject)
			authed.Get("/meshes", s.handleListMeshes)
			authed.Get("/meshes/{meshID}", s.handleGetMesh)
			authed.Get("/meshes/{meshID}/file", s.handleMeshFile)
			authed.Get("/meshes/{meshID}/analysis", s.handleGetAnalysis)
			authed.Get("/meshes/{meshID}/analyses", s.handleListAnalyses)
			authed.Get("/analyses/{analysisID}/report.json", s.handleReportJSON)
			authed.Post("/analyses/{analysisID}/reports", s.handleCreateHTMLReport)
			authed.Get("/reports/{reportID}/download", s.handleDownloadReport)
			authed.Post("/comparisons", s.handleCreateComparison)
			authed.Get("/comparisons/{comparisonID}", s.handleGetComparison)
			authed.Get("/jobs/{jobID}", s.handleGetJob)
			authed.Get("/jobs/{jobID}/events", s.handleJobEvents)
			authed.Post("/jobs/{jobID}/cancel", s.handleCancelJob)
		})
	})

	return r
}

type healthResponse struct {
	Status string `json:"status"`
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// isUniqueViolation reports a postgres unique-constraint violation (23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

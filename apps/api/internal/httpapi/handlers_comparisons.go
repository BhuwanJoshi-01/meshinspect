package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type comparisonResponse struct {
	ID         string          `json:"id"`
	ProjectID  string          `json:"project_id"`
	MeshA      string          `json:"mesh_a"`
	MeshB      string          `json:"mesh_b"`
	Status     string          `json:"status"`
	Error      *string         `json:"error,omitempty"`
	Result     json.RawMessage `json:"result,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	FinishedAt *time.Time      `json:"finished_at,omitempty"`
}

type comparisonRequest struct {
	MeshA string `json:"meshA"`
	MeshB string `json:"meshB"`
}

// handleCreateComparison queues a version comparison between two meshes.
// Both must live in the same project, declare the same unit and differ.
func (s *Server) handleCreateComparison(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req comparisonRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be JSON")
		return
	}

	projectID, unit, err := s.ownedMeshContext(r, req.MeshA, userID)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "first mesh not found for this user")
		return
	}
	projectB, unitB, err := s.ownedMeshContext(r, req.MeshB, userID)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "second mesh not found for this user")
		return
	}
	if projectID != projectB {
		writeError(w, http.StatusUnprocessableEntity, "both meshes must belong to the same project")
		return
	}
	if unit != unitB {
		writeError(w, http.StatusUnprocessableEntity, "both meshes must declare the same unit")
		return
	}
	if req.MeshA == req.MeshB {
		writeError(w, http.StatusUnprocessableEntity, "a mesh cannot be compared with itself")
		return
	}

	var comparison comparisonResponse
	var resultRaw []byte
	err = s.DB.QueryRowContext(r.Context(), `
		INSERT INTO comparisons (project_id, mesh_a, mesh_b)
		VALUES ($1, $2, $3)
		RETURNING id, project_id, mesh_a, mesh_b, status, error, result, created_at, finished_at`,
		projectID, req.MeshA, req.MeshB,
	).Scan(
		&comparison.ID, &comparison.ProjectID, &comparison.MeshA, &comparison.MeshB,
		&comparison.Status, &comparison.Error, &resultRaw,
		&comparison.CreatedAt, &comparison.FinishedAt,
	)
	comparison.Result = json.RawMessage(resultRaw)
	if err != nil {
		slog.Error("could not queue comparison", "error", err)
		writeError(w, http.StatusInternalServerError, "could not queue comparison")
		return
	}
	writeJSON(w, http.StatusCreated, comparison)
}

// handleGetComparison returns one comparison with its result when finished.
func (s *Server) handleGetComparison(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	comparisonID := chi.URLParam(r, "comparisonID")

	var comparison comparisonResponse
	var resultRaw []byte
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT c.id, c.project_id, c.mesh_a, c.mesh_b, c.status, c.error, c.result, c.created_at, c.finished_at
		FROM comparisons c
		JOIN projects p ON p.id = c.project_id
		WHERE c.id = $1 AND p.owner_id = $2`, comparisonID, userID,
	).Scan(
		&comparison.ID, &comparison.ProjectID, &comparison.MeshA, &comparison.MeshB,
		&comparison.Status, &comparison.Error, &resultRaw,
		&comparison.CreatedAt, &comparison.FinishedAt,
	)
	comparison.Result = json.RawMessage(resultRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "comparison not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load comparison")
		return
	}
	writeJSON(w, http.StatusOK, comparison)
}

// ownedMeshContext returns the project and declared unit of a mesh owned by
// the caller, or an error when it is not theirs.
func (s *Server) ownedMeshContext(r *http.Request, meshID, userID string) (projectID, unit string, err error) {
	err = s.DB.QueryRowContext(r.Context(), `
		SELECT m.project_id, m.unit
		FROM meshes m
		JOIN projects p ON p.id = m.project_id
		WHERE m.id = $1 AND p.owner_id = $2`, meshID, userID,
	).Scan(&projectID, &unit)
	return projectID, unit, err
}

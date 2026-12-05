package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const maxProjectNameLen = 120

type projectResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsDefault bool      `json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
}

type projectRequest struct {
	Name string `json:"name"`
}

// handleListProjects returns the caller's projects.
func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT id, name, is_default, created_at
		FROM projects WHERE owner_id = $1
		ORDER BY is_default DESC, created_at ASC`, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list projects")
		return
	}
	defer rows.Close()

	projects := make([]projectResponse, 0, 4)
	for rows.Next() {
		var project projectResponse
		if err := rows.Scan(&project.ID, &project.Name, &project.IsDefault, &project.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read project row")
			return
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read project rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": projects})
}

// handleCreateProject adds a project owned by the caller.
func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var req projectRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > maxProjectNameLen {
		writeError(w, http.StatusUnprocessableEntity, "project name must be 1-120 characters")
		return
	}

	var project projectResponse
	err := s.DB.QueryRowContext(r.Context(), `
		INSERT INTO projects (owner_id, name)
		VALUES ($1, $2)
		RETURNING id, name, is_default, created_at`, userID, name,
	).Scan(&project.ID, &project.Name, &project.IsDefault, &project.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeError(w, http.StatusConflict, "a project with that name already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create project")
		return
	}
	writeJSON(w, http.StatusCreated, project)
}

// handleRenameProject renames one of the caller's projects.
func (s *Server) handleRenameProject(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	projectID := chi.URLParam(r, "projectID")
	var req projectRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be JSON")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > maxProjectNameLen {
		writeError(w, http.StatusUnprocessableEntity, "project name must be 1-120 characters")
		return
	}

	var project projectResponse
	err := s.DB.QueryRowContext(r.Context(), `
		UPDATE projects SET name = $1
		WHERE id = $2 AND owner_id = $3
		RETURNING id, name, is_default, created_at`, name, projectID, userID,
	).Scan(&project.ID, &project.Name, &project.IsDefault, &project.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "project not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not rename project")
		return
	}
	writeJSON(w, http.StatusOK, project)
}

// handleDeleteProject removes a non-default project and everything in it.
func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	projectID := chi.URLParam(r, "projectID")

	tag, err := s.DB.ExecContext(r.Context(), `
		DELETE FROM projects
		WHERE id = $1 AND owner_id = $2 AND is_default = false`, projectID, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete project")
		return
	}
	deleted, err := tag.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not delete project")
		return
	}
	if deleted == 0 {
		writeError(w, http.StatusNotFound, "project not found or is the default project")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

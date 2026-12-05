package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/analysis"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/meshes"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const maxFilenameLen = 255

type meshResponse struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	Format    string    `json:"format"`
	SizeBytes int64     `json:"size_bytes"`
	Unit      string    `json:"unit"`
	CreatedAt time.Time `json:"created_at"`
}

type meshDetailResponse struct {
	Mesh     meshResponse  `json:"mesh"`
	Job      *jobResponse  `json:"job"`
	Analysis *analysisBody `json:"analysis"`
}

// handleUpload accepts one mesh file plus its declared unit, stores it and
// queues an analysis job.
func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.Cfg.MaxUploadBytes+1)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		writeError(w, http.StatusRequestEntityTooLarge,
			"upload exceeds the size limit or is not multipart form data")
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	buf, err := io.ReadAll(io.LimitReader(file, s.Cfg.MaxUploadBytes+1))
	if err != nil || int64(len(buf)) > s.Cfg.MaxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "upload exceeds the size limit")
		return
	}
	if len(buf) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "uploaded file is empty")
		return
	}

	unit := r.FormValue("unit")
	switch unit {
	case "mm", "cm", "m", "in":
	default:
		writeError(w, http.StatusUnprocessableEntity, "unit must be one of mm, cm, m, in")
		return
	}

	format, err := meshes.Sniff(header.Filename, buf)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	meshID := uuid.New().String()
	path, err := meshes.StoragePath(s.Cfg.DataDir, meshID, format)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve storage path")
		return
	}
	if err := meshes.Save(s.Cfg.DataDir, path, bytes.NewReader(buf)); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store upload")
		return
	}

	projectID := strings.TrimSpace(r.FormValue("project_id"))
	if projectID == "" {
		err = s.DB.QueryRowContext(r.Context(), `
			SELECT id FROM projects WHERE owner_id = $1 AND is_default`, userID,
		).Scan(&projectID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusInternalServerError, "no default project for this user")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not resolve project")
			return
		}
	} else {
		err = s.DB.QueryRowContext(r.Context(), `
			SELECT id FROM projects WHERE id = $1 AND owner_id = $2`, projectID, userID,
		).Scan(&projectID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusUnprocessableEntity, "project not found for this user")
				return
			}
			writeError(w, http.StatusInternalServerError, "could not resolve project")
			return
		}
	}

	var mesh meshResponse
	err = s.DB.QueryRowContext(r.Context(), `
		INSERT INTO meshes (project_id, filename, format, size_bytes, unit, storage_path, checksum)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, filename, format, size_bytes, unit, created_at`,
		projectID,
		sanitizeFilename(header.Filename),
		string(format),
		int64(len(buf)),
		unit,
		path,
		meshes.Checksum(buf),
	).Scan(&mesh.ID, &mesh.Filename, &mesh.Format, &mesh.SizeBytes, &mesh.Unit, &mesh.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record mesh")
		return
	}

	job, err := analysis.CreateJob(r.Context(), s.DB, mesh.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not queue analysis")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"mesh": mesh,
		"job":  newJobResponse(job),
	})
}

// handleListMeshes returns the caller's meshes, newest first.
func (s *Server) handleListMeshes(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT m.id, m.filename, m.format, m.size_bytes, m.unit, m.created_at
		FROM meshes m
		JOIN projects p ON p.id = m.project_id
		WHERE p.owner_id = $1
		ORDER BY m.created_at DESC`, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list meshes")
		return
	}
	defer rows.Close()

	meshesOut := make([]meshResponse, 0, 8)
	for rows.Next() {
		var m meshResponse
		if err := rows.Scan(&m.ID, &m.Filename, &m.Format, &m.SizeBytes, &m.Unit, &m.CreatedAt); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read mesh row")
			return
		}
		meshesOut = append(meshesOut, m)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read mesh rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"meshes": meshesOut})
}

// handleGetMesh returns one mesh with its latest job and analysis, if any.
func (s *Server) handleGetMesh(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	meshID := chi.URLParam(r, "meshID")

	var mesh meshResponse
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT m.id, m.filename, m.format, m.size_bytes, m.unit, m.created_at
		FROM meshes m
		JOIN projects p ON p.id = m.project_id
		WHERE m.id = $1 AND p.owner_id = $2`, meshID, userID,
	).Scan(&mesh.ID, &mesh.Filename, &mesh.Format, &mesh.SizeBytes, &mesh.Unit, &mesh.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "mesh not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load mesh")
		return
	}

	job, err := scanJob(s.DB.QueryRowContext(r.Context(), `
		SELECT id, mesh_id, status, worker_id, error, created_at, finished_at
		FROM analysis_jobs WHERE mesh_id = $1
		ORDER BY created_at DESC LIMIT 1`, mesh.ID,
	))
	var jobResp *jobResponse
	switch {
	case errors.Is(err, sql.ErrNoRows):
		jobResp = nil
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load job")
		return
	default:
		found := newJobResponse(job)
		jobResp = &found
	}

	analysisBody, err := s.loadAnalysisBody(r, mesh.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load analysis")
		return
	}

	writeJSON(w, http.StatusOK, meshDetailResponse{Mesh: mesh, Job: jobResp, Analysis: analysisBody})
}

// handleMeshFile streams the stored mesh bytes back to its owner. The
// path comes from the database, never from the request.
func (s *Server) handleMeshFile(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	meshID := chi.URLParam(r, "meshID")

	var storagePath, filename string
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT m.storage_path, m.filename
		FROM meshes m
		JOIN projects p ON p.id = m.project_id
		WHERE m.id = $1 AND p.owner_id = $2`, meshID, userID,
	).Scan(&storagePath, &filename)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "mesh not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not resolve mesh file")
		return
	}

	// sanitizeFilename already strips control characters; quotes would
	// break the header parameter.
	safeName := strings.ReplaceAll(filename, `"`, "")
	w.Header().Set("Content-Disposition", "inline; filename="+safeName)
	http.ServeFile(w, r, storagePath)
}

// handleGetAnalysis returns the stored analysis for a mesh plus the state
// of its newest job, so the client can poll until it is ready.
func (s *Server) handleGetAnalysis(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	meshID := chi.URLParam(r, "meshID")

	var ownerID string
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT p.owner_id FROM meshes m
		JOIN projects p ON p.id = m.project_id
		WHERE m.id = $1`, meshID,
	).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "mesh not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load mesh")
		return
	}
	if ownerID != userID {
		writeError(w, http.StatusNotFound, "mesh not found")
		return
	}

	body, err := s.loadAnalysisBody(r, meshID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load analysis")
		return
	}
	writeJSON(w, http.StatusOK, body)
}

type analysisBody struct {
	JobStatus     string          `json:"job_status"`
	AnalysisID    string          `json:"analysis_id,omitempty"`
	EngineVersion string          `json:"engine_version,omitempty"`
	Stats         json.RawMessage `json:"stats,omitempty"`
	Issues        json.RawMessage `json:"issues,omitempty"`
	DurationMs    int             `json:"duration_ms,omitempty"`
	FinishedAt    *time.Time      `json:"finished_at,omitempty"`
	Error         *string         `json:"error,omitempty"`
}

func (s *Server) loadAnalysisBody(r *http.Request, meshID string) (*analysisBody, error) {
	jobRow := s.DB.QueryRowContext(r.Context(), `
		SELECT id, mesh_id, status, worker_id, error, created_at, finished_at
		FROM analysis_jobs WHERE mesh_id = $1
		ORDER BY created_at DESC LIMIT 1`, meshID,
	)
	job, err := scanJob(jobRow)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	body := &analysisBody{JobStatus: analysis.StatusQueued}
	if err == nil {
		body.JobStatus = job.Status
		body.Error = job.Err
	}

	stored, err := analysis.LatestForMesh(r.Context(), s.DB, meshID)
	if err != nil {
		return nil, err
	}
	if stored != nil {
		body.AnalysisID = stored.ID
		body.EngineVersion = stored.EngineVersion
		body.Stats = stored.Stats
		body.Issues = stored.Issues
		body.DurationMs = stored.DurationMs
		body.FinishedAt = &stored.FinishedAt
	}
	return body, nil
}

// scanJob scans one analysis_jobs row from a QueryRow.
func scanJob(row *sql.Row) (analysis.Job, error) {
	var job analysis.Job
	err := row.Scan(&job.ID, &job.MeshID, &job.Status, &job.WorkerID, &job.Err, &job.CreatedAt, &job.FinishedAt)
	return job, err
}

// sanitizeFilename keeps a display name free of path separators and
// control characters; it is never used for storage.
func sanitizeFilename(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	base = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, base)
	if base == "." || base == "/" || base == "\\" {
		base = "mesh"
	}
	if len(base) > maxFilenameLen {
		ext := filepath.Ext(base)
		base = base[:maxFilenameLen-len(ext)] + ext
	}
	return base
}

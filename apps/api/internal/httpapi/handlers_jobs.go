package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/analysis"
	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/go-chi/chi/v5"
)

type jobResponse struct {
	ID         string     `json:"id"`
	MeshID     string     `json:"mesh_id"`
	Status     string     `json:"status"`
	Error      *string    `json:"error,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

func newJobResponse(job analysis.Job) jobResponse {
	return jobResponse{
		ID:         job.ID,
		MeshID:     job.MeshID,
		Status:     job.Status,
		Error:      job.Err,
		CreatedAt:  job.CreatedAt,
		FinishedAt: job.FinishedAt,
	}
}

// handleGetJob returns one job's state for polling clients.
func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	jobID := chi.URLParam(r, "jobID")

	job, err := s.jobOwnedBy(r, jobID, userID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "job not found")
		default:
			writeError(w, http.StatusInternalServerError, "could not load job")
		}
		return
	}
	writeJSON(w, http.StatusOK, newJobResponse(job))
}

// jobEventsInterval is how often the SSE stream re-checks the job row.
const jobEventsInterval = 500 * time.Millisecond

// handleJobEvents streams job status changes over server-sent events
// until the job reaches a terminal state or the client disconnects.
func (s *Server) handleJobEvents(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	jobID := chi.URLParam(r, "jobID")
	if _, err := s.jobOwnedBy(r, jobID, userID); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "job not found")
		default:
			writeError(w, http.StatusInternalServerError, "could not load job")
		}
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ticker := time.NewTicker(jobEventsInterval)
	defer ticker.Stop()

	previous := ""
	for {
		job, err := analysis.GetJob(r.Context(), s.DB, jobID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				break
			}
			writeSSEEvent(w, flusher, "error", []byte(`{"message":"could not read job"}`))
			return
		}
		current := job.Status
		if current != previous {
			payload, _ := json.Marshal(newJobResponse(job))
			writeSSEEvent(w, flusher, "status", payload)
			previous = current
		}
		if isTerminalStatus(current) {
			break
		}

		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		}
	}
}

// handleCancelJob cancels a queued or running job. The worker checks the
// status before storing results, so a running job stops cleanly.
func (s *Server) handleCancelJob(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	jobID := chi.URLParam(r, "jobID")

	job, err := s.jobOwnedBy(r, jobID, userID)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			writeError(w, http.StatusNotFound, "job not found")
		default:
			writeError(w, http.StatusInternalServerError, "could not load job")
		}
		return
	}
	if isTerminalStatus(job.Status) {
		writeError(w, http.StatusConflict, "job already finished")
		return
	}

	_, err = s.DB.ExecContext(r.Context(), `
		UPDATE analysis_jobs
		SET status = 'cancelled', finished_at = now()
		WHERE id = $1`, jobID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not cancel job")
		return
	}
	writeJSON(w, http.StatusOK, newJobResponse(job))
}

func isTerminalStatus(status string) bool {
	switch status {
	case analysis.StatusSucceeded, analysis.StatusFailed, analysis.StatusCancelled:
		return true
	default:
		return false
	}
}

func writeSSEEvent(w http.ResponseWriter, flusher http.Flusher, event string, payload []byte) {
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload)
	flusher.Flush()
}

// jobOwnedBy loads a job and confirms its mesh belongs to the caller.
func (s *Server) jobOwnedBy(r *http.Request, jobID, userID string) (analysis.Job, error) {
	var job analysis.Job
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT j.id, j.mesh_id, j.status, j.worker_id, j.error, j.created_at, j.finished_at
		FROM analysis_jobs j
		JOIN meshes m ON m.id = j.mesh_id
		JOIN projects p ON p.id = m.project_id
		WHERE j.id = $1 AND p.owner_id = $2`, jobID, userID,
	).Scan(&job.ID, &job.MeshID, &job.Status, &job.WorkerID, &job.Err, &job.CreatedAt, &job.FinishedAt)
	return job, err
}

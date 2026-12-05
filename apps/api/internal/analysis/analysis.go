// Package analysis owns the job queue rows and stored analysis results.
// The worker daemon (workers/mesh-engine) claims jobs from the same
// tables; this package only creates jobs and reads their state.
package analysis

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Job statuses, in the order they occur.
const (
	StatusQueued    = "queued"
	StatusRunning   = "running"
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

// ErrNotFound is returned when a job or mesh lookup matches no row.
var ErrNotFound = errors.New("not found")

// Job is one row of analysis_jobs.
type Job struct {
	ID         string
	MeshID     string
	Status     string
	WorkerID   *string
	Err        *string
	CreatedAt  time.Time
	FinishedAt *time.Time
}

// CreateJob queues an analysis for a mesh.
func CreateJob(ctx context.Context, db *sql.DB, meshID string) (Job, error) {
	var job Job
	err := db.QueryRowContext(ctx, `
		INSERT INTO analysis_jobs (mesh_id)
		VALUES ($1)
		RETURNING id, mesh_id, status, worker_id, error, created_at, finished_at`,
		meshID,
	).Scan(&job.ID, &job.MeshID, &job.Status, &job.WorkerID, &job.Err, &job.CreatedAt, &job.FinishedAt)
	if err != nil {
		return Job{}, fmt.Errorf("create job: %w", err)
	}
	return job, nil
}

// GetJob loads one job by id.
func GetJob(ctx context.Context, db *sql.DB, jobID string) (Job, error) {
	var job Job
	err := db.QueryRowContext(ctx, `
		SELECT id, mesh_id, status, worker_id, error, created_at, finished_at
		FROM analysis_jobs WHERE id = $1`, jobID,
	).Scan(&job.ID, &job.MeshID, &job.Status, &job.WorkerID, &job.Err, &job.CreatedAt, &job.FinishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, ErrNotFound
	}
	if err != nil {
		return Job{}, fmt.Errorf("load job: %w", err)
	}
	return job, nil
}

// Analysis is one stored engine run.
type Analysis struct {
	ID            string
	MeshID        string
	JobID         string
	EngineVersion string
	Stats         json.RawMessage
	Issues        json.RawMessage
	DurationMs    int
	FinishedAt    time.Time
}

// LatestForMesh returns the most recent completed analysis for a mesh,
// or nil when none exists yet.
func LatestForMesh(ctx context.Context, db *sql.DB, meshID string) (*Analysis, error) {
	var a Analysis
	err := db.QueryRowContext(ctx, `
		SELECT id, mesh_id, job_id, engine_version, stats, issues, duration_ms, finished_at
		FROM analyses WHERE mesh_id = $1
		ORDER BY finished_at DESC LIMIT 1`, meshID,
	).Scan(
		&a.ID, &a.MeshID, &a.JobID, &a.EngineVersion,
		&a.Stats, &a.Issues, &a.DurationMs, &a.FinishedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load analysis: %w", err)
	}
	return &a, nil
}

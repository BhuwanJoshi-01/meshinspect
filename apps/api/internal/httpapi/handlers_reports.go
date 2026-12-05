package httpapi

import (
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BhuwanJoshi-01/meshinspect/apps/api/internal/auth"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type analysisSummary struct {
	ID            string    `json:"id"`
	JobID         string    `json:"job_id"`
	EngineVersion string    `json:"engine_version"`
	DurationMs    int       `json:"duration_ms"`
	IssueCount    int       `json:"issue_count"`
	FinishedAt    time.Time `json:"finished_at"`
}

// handleListAnalyses returns the inspection history of one mesh.
func (s *Server) handleListAnalyses(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	meshID := chi.URLParam(r, "meshID")

	rows, err := s.DB.QueryContext(r.Context(), `
		SELECT a.id, a.job_id, a.engine_version, a.duration_ms, a.issues, a.finished_at
		FROM analyses a
		JOIN meshes m ON m.id = a.mesh_id
		JOIN projects p ON p.id = m.project_id
		WHERE m.id = $1 AND p.owner_id = $2
		ORDER BY a.finished_at DESC`, meshID, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list analyses")
		return
	}
	defer rows.Close()

	summaries := make([]analysisSummary, 0, 4)
	for rows.Next() {
		var summary analysisSummary
		var issues json.RawMessage
		err := rows.Scan(
			&summary.ID, &summary.JobID, &summary.EngineVersion,
			&summary.DurationMs, &issues, &summary.FinishedAt,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not read analysis row")
			return
		}
		summary.IssueCount = countIssues(issues)
		summaries = append(summaries, summary)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read analysis rows")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"analyses": summaries})
}

// countIssues returns the length of an issues JSON array, or -1 when the
// payload is not an array.
func countIssues(issues json.RawMessage) int {
	var list []json.RawMessage
	if err := json.Unmarshal(issues, &list); err != nil {
		return -1
	}
	return len(list)
}

type reportMeshInfo struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Format    string `json:"format"`
	SizeBytes int64  `json:"sizeBytes"`
	Unit      string `json:"unit"`
}

type reportAnalysisBody struct {
	EngineVersion string          `json:"engineVersion"`
	Stats         json.RawMessage `json:"stats"`
	Issues        json.RawMessage `json:"issues"`
	DurationMs    int             `json:"durationMs"`
	FinishedAt    time.Time       `json:"finishedAt"`
}

// reportDocument is the canonical JSON report shape from shared-types.
type reportDocument struct {
	SchemaVersion int                `json:"schemaVersion"`
	GeneratedAt   time.Time          `json:"generatedAt"`
	Mesh          reportMeshInfo     `json:"mesh"`
	Analysis      reportAnalysisBody `json:"analysis"`
}

// handleReportJSON streams the canonical JSON report for one analysis.
func (s *Server) handleReportJSON(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	analysisID := chi.URLParam(r, "analysisID")

	var (
		engineVersion string
		stats         json.RawMessage
		issues        json.RawMessage
		durationMs    int
		finishedAt    time.Time
		meshID        string
		filename      string
		format        string
		sizeBytes     int64
		unit          string
	)
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT a.engine_version, a.stats, a.issues, a.duration_ms, a.finished_at,
		       m.id, m.filename, m.format, m.size_bytes, m.unit
		FROM analyses a
		JOIN meshes m ON m.id = a.mesh_id
		JOIN projects p ON p.id = m.project_id
		WHERE a.id = $1 AND p.owner_id = $2`, analysisID, userID,
	).Scan(
		&engineVersion, &stats, &issues, &durationMs, &finishedAt,
		&meshID, &filename, &format, &sizeBytes, &unit,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "analysis not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load analysis")
		return
	}

	doc := reportDocument{
		SchemaVersion: 1,
		GeneratedAt:   time.Now().UTC(),
		Mesh: reportMeshInfo{
			ID:        meshID,
			Filename:  filename,
			Format:    format,
			SizeBytes: sizeBytes,
			Unit:      unit,
		},
		Analysis: reportAnalysisBody{
			EngineVersion: engineVersion,
			Stats:         stats,
			Issues:        issues,
			DurationMs:    durationMs,
			FinishedAt:    finishedAt,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(
		"Content-Disposition",
		"attachment; filename="+strings.ReplaceAll(meshID, `"`, "")+"-analysis.json",
	)
	_ = json.NewEncoder(w).Encode(doc)
}

const htmlReportTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>MeshInspect report - {{.Mesh.Filename}}</title>
<style>
  body { font-family: system-ui, sans-serif; margin: 2rem auto; max-width: 60rem; color: #1c2430; }
  h1 { font-size: 1.4rem; }
  h2 { font-size: 1rem; margin-top: 2rem; border-bottom: 1px solid #ccd4dd; padding-bottom: .25rem; }
  table { border-collapse: collapse; width: 100%; font-size: .9rem; }
  th, td { text-align: left; padding: .35rem .6rem; border-bottom: 1px solid #e3e8ee; }
  th { background: #f2f5f8; }
  .severity-error { color: #b3261e; font-weight: 600; }
  .severity-warning { color: #8a6d1a; font-weight: 600; }
  .severity-info { color: #1f6f5c; font-weight: 600; }
  .muted { color: #5b6672; font-size: .85rem; }
</style>
</head>
<body>
<h1>MeshInspect report</h1>
<p class="muted">Generated {{.GeneratedAt.Format "2006-01-02 15:04 UTC"}} by engine {{.EngineVersion}} in {{.DurationMs}} ms.</p>

<h2>Mesh</h2>
<table>
  <tr><th>File</th><td>{{.Mesh.Filename}}</td></tr>
  <tr><th>Format</th><td>{{.Mesh.Format}}</td></tr>
  <tr><th>Size</th><td>{{.Mesh.SizeBytes}} bytes</td></tr>
  <tr><th>Declared units</th><td>{{.Mesh.Unit}}</td></tr>
</table>

<h2>Statistics</h2>
<table>
  <tr><th>Vertices</th><td>{{.Stats.VertexCount}}</td></tr>
  <tr><th>Faces</th><td>{{.Stats.FaceCount}}</td></tr>
  <tr><th>Edges</th><td>{{.Stats.EdgeCount}}</td></tr>
  <tr><th>Surface area</th><td>{{printf "%.4f" .Stats.SurfaceArea}} {{.Mesh.Unit}}²</td></tr>
  <tr><th>Volume</th><td>{{if .Stats.HasVolume}}{{printf "%.4f" .Stats.Volume}} {{.Mesh.Unit}}³{{else}}n/a (open mesh){{end}}</td></tr>
  <tr><th>Watertight</th><td>{{if .Stats.IsWatertight}}yes{{else}}no{{end}}</td></tr>
  <tr><th>Winding consistent</th><td>{{if .Stats.IsWindingConsistent}}yes{{else}}no{{end}}</td></tr>
  <tr><th>Connected bodies</th><td>{{.Stats.ComponentCount}}</td></tr>
</table>

<h2>Diagnostics</h2>
{{if .Issues}}
<table>
  <tr><th>Severity</th><th>Code</th><th>Title</th><th>Count</th></tr>
  {{range .Issues}}
  <tr>
    <td class="severity-{{.Severity}}">{{.Severity}}</td>
    <td>{{.Code}}</td>
    <td>{{.Title}}</td>
    <td>{{.Count}}</td>
  </tr>
  {{end}}
</table>
{{else}}
<p>No issues were found by the topology, geometry, normals and complexity analyzers.</p>
{{end}}
</body>
</html>
`

// storedStats mirrors the MeshStats JSON shape from shared-types.
type storedStats struct {
	VertexCount         int      `json:"vertexCount"`
	FaceCount           int      `json:"faceCount"`
	EdgeCount           int      `json:"edgeCount"`
	SurfaceArea         float64  `json:"surfaceArea"`
	Volume              *float64 `json:"volume"`
	IsWatertight        bool     `json:"isWatertight"`
	IsWindingConsistent bool     `json:"isWindingConsistent"`
	ComponentCount      int      `json:"componentCount"`
}

type htmlStats struct {
	VertexCount         int
	FaceCount           int
	EdgeCount           int
	SurfaceArea         float64
	Volume              float64
	HasVolume           bool
	IsWatertight        bool
	IsWindingConsistent bool
	ComponentCount      int
}

type htmlIssue struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Title    string `json:"title"`
	Count    int    `json:"count"`
}

type htmlReportData struct {
	GeneratedAt   time.Time
	Mesh          reportMeshInfo
	Stats         htmlStats
	Issues        []htmlIssue
	EngineVersion string
	DurationMs    int
}

// handleCreateHTMLReport renders a self-contained HTML report for an
// analysis, stores it under data/reports and records a reports row.
func (s *Server) handleCreateHTMLReport(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	analysisID := chi.URLParam(r, "analysisID")

	var (
		engineVersion string
		statsRaw      json.RawMessage
		issuesRaw     json.RawMessage
		durationMs    int
		finishedAt    time.Time
		mesh          reportMeshInfo
	)
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT a.engine_version, a.stats, a.issues, a.duration_ms, a.finished_at,
		       m.id, m.filename, m.format, m.size_bytes, m.unit
		FROM analyses a
		JOIN meshes m ON m.id = a.mesh_id
		JOIN projects p ON p.id = m.project_id
		WHERE a.id = $1 AND p.owner_id = $2`, analysisID, userID,
	).Scan(
		&engineVersion, &statsRaw, &issuesRaw, &durationMs, &finishedAt,
		&mesh.ID, &mesh.Filename, &mesh.Format, &mesh.SizeBytes, &mesh.Unit,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "analysis not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load analysis")
		return
	}

	var stored storedStats
	if err := json.Unmarshal(statsRaw, &stored); err != nil {
		writeError(w, http.StatusInternalServerError, "stored stats are unreadable")
		return
	}
	stats := htmlStats{
		VertexCount:         stored.VertexCount,
		FaceCount:           stored.FaceCount,
		EdgeCount:           stored.EdgeCount,
		SurfaceArea:         stored.SurfaceArea,
		IsWatertight:        stored.IsWatertight,
		IsWindingConsistent: stored.IsWindingConsistent,
		ComponentCount:      stored.ComponentCount,
	}
	if stored.Volume != nil {
		stats.Volume = *stored.Volume
		stats.HasVolume = true
	}

	var issues []htmlIssue
	_ = json.Unmarshal(issuesRaw, &issues)

	tmpl, err := template.New("report").Parse(htmlReportTemplate)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "report template broken")
		return
	}

	reportID := uuid.New().String()
	dir := filepath.Join(s.Cfg.DataDir, "reports")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create report directory")
		return
	}
	path := filepath.Join(dir, reportID+".html")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not write report file")
		return
	}
	data := htmlReportData{
		GeneratedAt:   time.Now().UTC(),
		Mesh:          mesh,
		Stats:         stats,
		Issues:        issues,
		EngineVersion: engineVersion,
		DurationMs:    durationMs,
	}
	if err := tmpl.Execute(f, data); err != nil {
		slog.Error("could not render report", "error", err)
		f.Close()
		_ = os.Remove(path)
		writeError(w, http.StatusInternalServerError, "could not render report")
		return
	}
	f.Close()

	var row struct {
		ID        string
		Format    string
		CreatedAt time.Time
	}
	err = s.DB.QueryRowContext(r.Context(), `
		INSERT INTO reports (analysis_id, format, storage_path)
		VALUES ($1, 'html', $2)
		RETURNING id, format, created_at`, analysisID, path,
	).Scan(&row.ID, &row.Format, &row.CreatedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not record report")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         row.ID,
		"format":     row.Format,
		"created_at": row.CreatedAt,
		"url":        "/api/v1/reports/" + row.ID + "/download",
	})
}

// handleDownloadReport serves a stored HTML report to its owner.
func (s *Server) handleDownloadReport(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	reportID := chi.URLParam(r, "reportID")

	var storagePath, analysisID string
	err := s.DB.QueryRowContext(r.Context(), `
		SELECT rp.storage_path, rp.analysis_id
		FROM reports rp
		JOIN analyses a ON a.id = rp.analysis_id
		JOIN meshes m ON m.id = a.mesh_id
		JOIN projects p ON p.id = m.project_id
		WHERE rp.id = $1 AND p.owner_id = $2`, reportID, userID,
	).Scan(&storagePath, &analysisID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "report not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not resolve report")
		return
	}
	_ = analysisID

	w.Header().Set("Content-Disposition", "attachment; filename="+reportID+".html")
	http.ServeFile(w, r, storagePath)
}

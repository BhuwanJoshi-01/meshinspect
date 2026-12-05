# Architecture

MeshInspect is three programs that share one postgres database and one
wire contract.

```
        browser
           │ fetch + server-sent events
           ▼
     ┌───────────┐         SQL          ┌───────────────┐
     │ apps/api  │◄────────────────────►│ postgres 17   │
     │ Go + chi  │                      └───────▲───────┘
     └─────┬─────┘                              │
           │ writes uploads              claims │ jobs
           ▼                            FOR UPDATE SKIP LOCKED
   data/meshes/<uuid>/source.<ext>              │
           │                                   │
           │ reads mesh files                  │
           ▼                                   │
     ┌─────────────────────┐                   │
     │ workers/mesh-engine │───────────────────┘
     │ Python + trimesh    │
     └─────────────────────┘
```

## The three programs

**apps/api** (Go, chi router) owns everything user-facing: authentication,
uploads, project bookkeeping, the job queue, reports and comparison requests.
It never loads mesh geometry. Uploads are validated (extension plus
magic-byte sniff, size limit) and written to `data/meshes/<mesh-uuid>/`
under a generated name, so a crafted filename can never leave the data
directory. Migrations run at startup through goose.

**workers/mesh-engine** (Python, trimesh) owns geometry. It claims queued
rows from `analysis_jobs` and `comparisons` with
`UPDATE ... FOR UPDATE SKIP LOCKED`, so several workers can share one queue
without double-claiming. Each job loads the stored file, runs the analyzers
and writes back an `analyses` or `comparisons` row. A per-job time limit
arrives as SIGALRM; cancellation is checked before results are stored.

**apps/web** (Vue 3, TypeScript, Three.js) owns the interaction layer. The
viewer parses STL/OBJ/PLY client-side for display, because the browser
already has the bytes at upload time; after a reload it re-downloads them
through the authenticated file endpoint. Job progress arrives over
server-sent events fetched with `fetch` (so the auth header works, unlike
EventSource) with polling as the fallback path.

## The contract

`packages/shared-types` is the single source of truth for the shapes that
cross language boundaries: `MeshIssue`, `MeshStats`, `AnalysisResult` and
the report envelope. The Python engine emits them as JSONB, the Go API
stores and forwards them as `json.RawMessage`, and the web app consumes them
as TypeScript types. There is no runtime code generation; a change to one
side is a change to all three, and the engine tests assert the JSON keys.

Two fields exist because indices cannot cross the language boundary:
trimesh merges duplicate vertices on load while the viewer keeps the file's
own vertex order, so exact-region issues carry world-space coordinates
(`affectedEdgeSegments`, `affectedFaceTriangles`,
`affectedVertexPositions`) alongside the indices.

## The queue

`analysis_jobs` and `comparisons` are plain tables with a partial index on
`created_at` where `status = 'queued'`. Claiming is one statement; the
partial index keeps it cheap as history grows. There is no broker: postgres
is the queue, which keeps the deployment to one database plus one worker.

## Storage layout

```
data/
  meshes/<mesh-uuid>/source.<ext>   uploaded mesh bytes, uuid-named
  reports/<report-uuid>.html        generated HTML reports
```

Both directories are created on demand and are gitignored. The database
volume is the only durable state; `data/` can be rebuilt from it only for
analyses, not for the original uploads, so back it up with the database.

## Ports

| service  | host port | purpose                        |
| -------- | --------- | ------------------------------ |
| web dev  | 5173      | vite dev server (proxies /api) |
| api      | 8080      | HTTP API                       |
| postgres | 54330     | database (54329 is taken here) |

-- +goose Up
-- Core schema: users, their default project, uploaded meshes, the analysis
-- job queue, stored analyses and (later milestones) reports.

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name text NOT NULL,
  is_default boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX projects_owner_idx ON projects (owner_id);

CREATE TABLE meshes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  filename text NOT NULL,
  format text NOT NULL CHECK (format IN ('stl', 'obj', 'ply')),
  size_bytes bigint NOT NULL CHECK (size_bytes > 0),
  unit text NOT NULL CHECK (unit IN ('mm', 'cm', 'm', 'in')),
  storage_path text NOT NULL,
  checksum text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX meshes_project_idx ON meshes (project_id);

CREATE TABLE analysis_jobs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  mesh_id uuid NOT NULL REFERENCES meshes(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'queued'
    CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
  worker_id text,
  claimed_at timestamptz,
  started_at timestamptz,
  finished_at timestamptz,
  error text,
  created_at timestamptz NOT NULL DEFAULT now()
);
-- The worker claim query scans exactly this partial index.
CREATE INDEX analysis_jobs_queued_idx ON analysis_jobs (created_at)
  WHERE status = 'queued';

CREATE TABLE analyses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  mesh_id uuid NOT NULL REFERENCES meshes(id) ON DELETE CASCADE,
  job_id uuid NOT NULL UNIQUE REFERENCES analysis_jobs(id) ON DELETE CASCADE,
  engine_version text NOT NULL,
  stats jsonb NOT NULL,
  issues jsonb NOT NULL DEFAULT '[]',
  duration_ms integer NOT NULL,
  finished_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX analyses_mesh_idx ON analyses (mesh_id, finished_at DESC);

CREATE TABLE reports (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  analysis_id uuid NOT NULL REFERENCES analyses(id) ON DELETE CASCADE,
  format text NOT NULL CHECK (format IN ('json', 'html')),
  storage_path text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS reports;
DROP TABLE IF EXISTS analyses;
DROP TABLE IF EXISTS analysis_jobs;
DROP TABLE IF EXISTS meshes;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS users;
-- +goose Up
-- Version comparison runs are queued like analysis jobs but compare two
-- meshes instead of analysing one.

CREATE TABLE comparisons (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  mesh_a uuid NOT NULL REFERENCES meshes(id) ON DELETE CASCADE,
  mesh_b uuid NOT NULL REFERENCES meshes(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'queued'
    CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'cancelled')),
  worker_id text,
  claimed_at timestamptz,
  started_at timestamptz,
  finished_at timestamptz,
  error text,
  result jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX comparisons_queued_idx ON comparisons (created_at)
  WHERE status = 'queued';
CREATE INDEX comparisons_project_idx ON comparisons (project_id);

-- +goose Down
DROP TABLE IF EXISTS comparisons;
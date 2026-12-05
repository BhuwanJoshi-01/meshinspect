# Changelog

All notable changes to this project are documented in this file.
Versions follow [semver.org](https://semver.org/). Dates are `YYYY-MM-DD`.

## 0.1.0 (2026-12-06)

First public release: the whole roadmap, milestone by milestone.

- Production readiness: GitHub Actions CI with a single `ci-ok` gate,
  gitleaks secret scanning, a release workflow on tags, container resource
  limits, upload-validation tests, and docs for architecture, the API and
  mesh analysis.
- Projects: create, rename and delete non-default projects; uploads choose
  their project, and the workspace shows and manages the list.
- Inspection history: every stored analysis of a mesh is listed with its
  timestamp, issue count and duration.
- Reports: a canonical JSON report (the shared-types envelope with mesh
  metadata) and a self-contained HTML report, both download-linked from the
  inspector and stored under `data/reports` when generated.
- Version comparison: two meshes in one project with one declared unit are
  compared by statistics diff plus sampled vertex deviation in both
  directions, queued like analyses and run by the same worker.

- Geometry and normals analyzers: degenerate zero-area faces, duplicate
  vertices (OBJ/PLY only - STL stores per-facet vertices by design),
  duplicate faces, and inconsistent winding moved into its own normals
  category.
- A normals view mode draws one line per face along its normal, built from
  the position attribute so it works for indexed and unindexed geometry.
- Job guardrails: a per-job time limit (SIGALRM in the worker), a cancel
  endpoint the worker honours before storing results, and a cancel button
  in the inspector while a job is queued or running.

- Visual diagnostics: the inspector lists every issue with its severity and
  count. Clicking one draws the affected edges, faces or vertices on top of
  the model and tweens the camera onto them; checkboxes hide a highlight
  again.
- Exact-region issues now carry world-space coordinates, so highlighting does
  not depend on the engine and the viewer agreeing about vertex order.
- Connected bodies can be isolated from the toolbar when a mesh has more
  than one.

- Analysis pipeline: uploads are stored under uuid directories, queued in
  postgres and claimed by the Python worker with `FOR UPDATE SKIP LOCKED`.
  The topology and complexity analyzers report open boundaries, non-manifold
  edges, inconsistent winding, disconnected bodies and mesh statistics.
- Accounts: registration and login with argon2id password hashing and HS256
  session tokens; uploads and analyses are scoped to the owning user.
- The web app talks to the API: upload with declared units, live job status
  over server-sent events, and an engine statistics panel in the inspector.
- Example meshes (closed cube, open cube, two cubes) and a browser smoke
  test that drives register, upload, analyse and inspect end to end.

- Project scaffold: a pnpm workspace holding the Vue 3 + TypeScript web app,
  the Go (chi) API and the shared-types package, plus a Python analysis
  engine that claims jobs from postgres.
- 3D viewer with orbit controls, grid, axes, bounding box, solid/wireframe/
  x-ray shading and perspective/orthographic projection. STL, OBJ and PLY
  load client-side; the API serves `/healthz` and the engine ships a
  dependency self-check.
- Local stack: docker compose with postgres 17 by default and the api and
  engine services behind a `full` profile.

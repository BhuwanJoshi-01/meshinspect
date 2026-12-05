# Changelog

All notable changes to this project are documented in this file.
Versions follow [semver.org](https://semver.org/). Dates are `YYYY-MM-DD`.

## Unreleased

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

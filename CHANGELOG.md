# Changelog

All notable changes to this project are documented in this file.
Versions follow [semver.org](https://semver.org/). Dates are `YYYY-MM-DD`.

## Unreleased

- Project scaffold: a pnpm workspace holding the Vue 3 + TypeScript web app,
  the Go (chi) API and the shared-types package, plus a Python analysis
  engine that claims jobs from postgres.
- 3D viewer with orbit controls, grid, axes, bounding box, solid/wireframe/
  x-ray shading and perspective/orthographic projection. STL, OBJ and PLY
  load client-side; the API serves `/healthz` and the engine ships a
  dependency self-check.
- Local stack: docker compose with postgres 17 by default and the api and
  engine services behind a `full` profile.

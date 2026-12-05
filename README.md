# MeshInspect

[![ci](https://github.com/BhuwanJoshi-01/meshinspect/actions/workflows/ci.yml/badge.svg)](https://github.com/BhuwanJoshi-01/meshinspect/actions/workflows/ci.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)

**Upload a mesh. See what is wrong with it. Click a problem and the viewer shows you exactly where.**

MeshInspect is an open-source 3D mesh inspection and diagnostics platform. Upload STL, OBJ or PLY models, inspect them in an interactive 3D viewer, and run automated geometry diagnostics that find holes, non-manifold edges, flipped normals, degenerate faces and more. Every finding is linked to the actual geometry: click an issue and the viewer highlights the affected region and focuses the camera on it.

![MeshInspect inspector: an open cube whose boundary edges are highlighted in red, with the diagnostics panel listing the open-boundary issue](docs/images/m3-diagnostics.png)

> **Status: 0.1.0.** The first public release. Import, inspect, diagnose, report and compare all work end to end; the API surface may still change before 1.0, and each tag on this repository marks what a version added.

## What it does

- **Imports meshes.** Drag and drop STL, OBJ or PLY files. MeshInspect never guesses physical units - you say whether the model is millimetres, centimetres, metres or inches.
- **Shows you the model.** A full 3D viewport with orbit, pan and zoom, solid, wireframe and x-ray modes, grid, axes, bounding box and camera controls.
- **Diagnoses the geometry.** Topology checks (watertightness, boundary edges, non-manifold edges, connected components, isolated vertices), geometry checks (degenerate faces, duplicate vertices and faces, area, volume), normals checks (winding consistency, flipped faces) and complexity metrics.
- **Links findings to geometry.** The differentiator. Every issue carries the affected edges, faces or vertices, so clicking it highlights that region in the viewer and moves the camera to it.
- **Exports reports.** Every inspection produces a machine-readable JSON report and a self-contained HTML report you can share.
- **Organises your work.** Projects hold mesh versions and their inspection history, with statistics and diagnostics comparison between versions.

## Try it today

(Coming with the first release - see the milestone tags for what works now.)

```bash
git clone https://github.com/BhuwanJoshi-01/meshinspect.git
cd meshinspect
pnpm install
make up        # postgres            (terminal 1)
make api-dev   # api on :8080        (terminal 2)
make web-dev   # web on :5173        (terminal 3)
```

Then open http://localhost:5173 and drop an STL, OBJ or PLY into the
workspace.

Reference: [architecture](docs/architecture.md) · [api](docs/api.md) · [mesh analysis](docs/mesh-analysis.md) · [contributing](CONTRIBUTING.md) · [changelog](CHANGELOG.md) · [security](SECURITY.md)

## How it works

A Go API handles uploads, projects and jobs; a Python worker claims analysis jobs from a PostgreSQL queue and runs the geometry diagnostics with trimesh; the Vue frontend renders the model with Three.js and maps every issue back to the geometry it came from. See [docs/architecture.md](docs/architecture.md).

## Roadmap

| milestone                | what lands                                          | status  |
| ------------------------ | --------------------------------------------------- | ------- |
| M1 foundation            | scaffold, STL upload, 3D viewer with controls       | done    |
| M2 analysis engine       | trimesh pipeline, watertightness, edges, components | done    |
| M3 visual diagnostics    | issue panel, geometry highlighting, camera focus    | done    |
| M4 geometry intelligence | degenerate faces, duplicates, normals, complexity   | done    |
| M5 reports and projects  | history, JSON/HTML export, version comparison       | done    |
| M6 production readiness  | limits, tests, CI, docs, docker deployment          | pending |

## Changes

See [CHANGELOG.md](CHANGELOG.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Security reports go through [SECURITY.md](SECURITY.md), not public issues.

## License

[Apache-2.0](LICENSE). Copyright 2026 Bhuwan Joshi. See [NOTICE](NOTICE).

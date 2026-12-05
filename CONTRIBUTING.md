# Contributing to MeshInspect

Thanks for wanting to help. MeshInspect is a small, focused project: an honest diagnostics engine, a viewer that shows you where the problems are, and reports you can share. Contributions that keep those three things sharp are welcome.

## Prerequisites

- Node 24 (`.nvmrc`) and pnpm (`corepack enable`)
- Go 1.27+
- Python 3.11+
- Docker with Compose (for the full stack and PostgreSQL)

## Setup

```bash
git clone https://github.com/BhuwanJoshi-01/meshinspect.git
cd meshinspect
pnpm install                                       # frontend and shared packages
cd apps/api && go mod download
cd ../../workers/mesh-engine
uv venv .venv && uv pip install -r pyproject.toml pytest   # or any venv + pip
```

## Everyday commands

| command            | what it does                                          |
| ------------------ | ----------------------------------------------------- |
| `make up`          | start postgres (the default compose profile)          |
| `make up-full`     | also build and run the api and engine containers      |
| `make api-dev`     | run the api on the host against `make up` postgres    |
| `make web-dev`     | frontend dev server with hot reload                   |
| `make down`        | stop all containers, keeping data                     |
| `make check`       | lint, typecheck and vet everything                    |
| `make test`        | run every test suite                                  |
| `make engine-test` | python analysis engine tests only                     |
| `make api-test`    | go api tests only                                     |

## Repository layout

| path                    | what lives there                                                     |
| ----------------------- | -------------------------------------------------------------------- |
| `apps/web`              | Vue 3 + TypeScript frontend (Vite, Pinia, Tailwind, Three.js)        |
| `apps/api`              | Go backend (chi router, PostgreSQL, uploads, jobs, reports)          |
| `workers/mesh-engine`   | Python analysis engine (trimesh, numpy, scipy)                       |
| `packages/shared-types` | the shared issue/analysis/report contract (TypeScript + JSON Schema) |
| `migrations`            | PostgreSQL schema migrations (goose)                                 |
| `examples/meshes`       | synthetic test meshes with known properties                          |
| `docs`                  | user and developer documentation                                     |
| `infrastructure`        | docker files and helper scripts                                      |

## Pull requests

- One feature, fix or doc page per pull request. Keep them small.
- Conventional commit messages: `feat(engine): ...`, `fix(api): ...`, `docs: ...`.
- Add or update tests with every behaviour change.
- Every pull request is reviewed before merging. A CI gate (`ci-ok`) lands with milestone 6.
- Never commit private data, customer meshes or real project files. `data/` and `workspaces/` are gitignored for a reason.

## Testing the engine against real meshes

The engine's unit tests build synthetic meshes with known properties (closed cube, open cube, two disconnected cubes, and so on). The engine also has a dependency self-check: `cd workers/mesh-engine && .venv/bin/python main.py`. A CLI for pointing it at your own mesh lands with the analysis pipeline.

## Low-memory machines

The full stack fits in about 2GB of RAM, but builds can spike. If your machine is struggling:

- build with limited parallelism: `go build -p 2 ./...`, `pnpm build --single-thread`
- run tests with one worker: `pytest -p no:randomly`, `vitest --maxWorkers=1`
- stop the stack when you are not using it: `make down`

## Reporting bugs and ideas

Use the issue templates. For security problems, follow [SECURITY.md](SECURITY.md) instead - those reports go through GitHub private advisories, never public issues.

## License

By contributing to MeshInspect you agree that your contributions are licensed under the Apache License, Version 2.0, as described in section 5 of that license.

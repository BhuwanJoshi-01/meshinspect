# Security policy

MeshInspect processes untrusted 3D files, stores them on disk and runs a Python worker that parses them. We take reports about it seriously.

## Reporting a vulnerability

Please **do not open a public issue** for security problems.

Report it privately through GitHub: **Security → Report a vulnerability** on this repository. Include what you found, how to reproduce it, and the impact you expect. You should get a first reply within 7 days.

## Supported versions

MeshInspect is pre-1.0. Only the latest release gets security fixes.

## What we consider in scope

MeshInspect's server is designed around these guarantees. A way to break any of them is a security bug:

- **Untrusted files are data, never code.** Meshes are parsed by library code (trimesh), never evaluated. The worker does not fetch external resources referenced by a model file, and uploaded files are never served back with a content type that could execute them.
- **No path traversal.** Uploads are stored under generated ids in a fixed data directory. User-supplied filenames never reach the filesystem.
- **Resource limits are real.** Upload size limits, triangle-count caps, per-job timeouts and worker resource limits are enforced in the API, the engine and the container configuration. A single huge or hostile mesh cannot take the stack down.
- **The job queue cannot be forged.** Jobs are created by the API from an authenticated request; the worker only claims rows the API wrote.

## Out of scope

- Attacks that need an already-compromised host or database credentials.
- Denial of service from deliberately uploading every mesh at the documented maximum size, repeatedly.
- Findings in third-party dependencies that do not affect MeshInspect (please report those upstream).

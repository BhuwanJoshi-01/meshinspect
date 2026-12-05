# Mesh analysis

What the engine checks, how an issue is expressed, and what the limits are.

## Issue shape

Every diagnostic is a `MeshIssue` (see `packages/shared-types/src/issue.ts`):

- `id` and `code`: stable identifiers, one issue per code per mesh.
- `category`: `topology`, `geometry`, `normals` or `complexity`.
- `severity`: `error`, `warning` or `info`. Errors mean the surface is broken
  in a way tools downstream will reject; warnings mean suspicious but usable;
  info is context.
- `region`: `exact` (affected geometry is included), `approximate` (roughly
  localised) or `global` (about the whole mesh).
- `count`: how many elements the issue accounts for.
- Affected geometry: indices for readability plus world-space coordinates
  (`affectedEdgeSegments`, `affectedFaceTriangles`,
  `affectedVertexPositions`) for the viewer. Coordinates exist because the
  engine merges duplicate vertices on load while the viewer keeps the file's
  own vertex order; indices alone would not line up.

MeshInspect never repairs a mesh. It reports what it finds and leaves the
fix to you.

## Units

Mesh files other than OBJ/PLY conventions carry no physical units, and
MeshInspect will not guess them. The unit is declared at upload (`mm`, `cm`,
`m`, `in`) and every reported dimension, area and volume is labelled with it.
Volume is only reported for meshes that are watertight and consistently
wound; otherwise it is `null` and the report says so.

## Topology analyzer

- **Open boundaries**: edges used by a single face. The issue carries the
  exact edge pairs and their endpoints, so the viewer can draw the hole.
- **Non-manifold edges**: edges shared by more than two faces; inside and
  outside are not well defined there.
- **Multiple bodies**: more than one disconnected shell, with the face count
  of each component in the statistics.

## Geometry analyzer

- **Degenerate faces**: triangles below an area epsilon of 1e-9 square file
  units. They contribute nothing and break slicers and booleans.
- **Duplicate vertices**: positions stored more than once. Reported for OBJ
  and PLY only; STL stores one vertex triple per facet by design, so
  coincident positions there are the format's nature, not a defect.
- **Duplicate faces**: the same triangle stored more than once, which
  double-counts area.

## Normals analyzer

- **Inconsistent winding**: neighbouring faces whose normals point in
  opposite directions, detected by the dot product of adjacent face normals.
  The affected faces are listed exactly.

## Complexity analyzer

Statistics (vertices, faces, edges, bounding box, surface area, volume,
component counts) plus a warning when a mesh exceeds the soft face-count
limit, because inspection and rendering get slow above it.

## Comparison

Version comparison reports a statistics diff plus sampled vertex deviation:
vertices of one mesh are projected onto the other with
`trimesh.proximity.closest_point` and mean/max/95th-percentile distances are
reported in both directions. It is a surface-distance approximation, not a
corresponding-face measurement, and it is skipped above 200k faces per mesh.

## Limits and guardrails

| limit              | value                            | where enforced                         |
| ------------------ | -------------------------------- | -------------------------------------- |
| upload size        | 100 MB (`MI_MAX_UPLOAD_BYTES`)   | API, before storage                    |
| triangle count     | 5M (`MI_MAX_TRIANGLES`)          | engine, job fails with a clear message |
| job time           | 300 s (`MI_JOB_TIMEOUT_SECONDS`) | worker SIGALRM                         |
| deviation sampling | 10k vertices per direction       | engine                                 |

Cancellation is checked before results are stored, so a cancelled job leaves
no analysis row behind.

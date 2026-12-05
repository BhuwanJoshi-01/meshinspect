"""Geometry diagnostics: degenerate faces, duplicate vertices and faces.

Duplicate detection needs the file's own vertex stream, but the rest of the
pipeline analyses the processed mesh (merged vertices), so this analyzer
loads a second, unprocessed copy of the file when a path is given.
"""

from __future__ import annotations

import numpy as np
import trimesh
from trimesh.grouping import group_rows

from ..models import MeshIssue

# Faces with less area than this (square file units) count as degenerate.
DEGENERATE_AREA_EPS = 1e-9

# Rounding for duplicate detection: vertices closer than this are "the same".
DUPLICATE_DIGITS = 8


def degenerate_faces(mesh: trimesh.Trimesh) -> list[int]:
    areas = mesh.area_faces
    return [int(i) for i in np.nonzero(areas < DEGENERATE_AREA_EPS)[0]]


def _duplicate_groups(values: np.ndarray) -> list[np.ndarray]:
    groups = group_rows(values, digits=DUPLICATE_DIGITS)
    return [g for g in groups if len(g) > 1]


def duplicate_vertices(mesh: trimesh.Trimesh) -> list[np.ndarray]:
    """Groups of raw vertex indices that occupy the same position."""
    return _duplicate_groups(mesh.vertices)


def duplicate_faces(mesh: trimesh.Trimesh) -> list[np.ndarray]:
    """Groups of raw face indices that reference the same corner triple."""
    return _duplicate_groups(mesh.faces)


def analyze(
    mesh: trimesh.Trimesh,
    raw_mesh: trimesh.Trimesh | None = None,
    format: str | None = None,
) -> list[MeshIssue]:
    issues: list[MeshIssue] = []

    degenerate = degenerate_faces(mesh)
    if degenerate:
        issues.append(
            MeshIssue(
                code="geometry.degenerate-faces",
                category="geometry",
                severity="error",
                title="Degenerate (zero-area) faces",
                description=(
                    "These triangles have no area, so they contribute nothing to "
                    "the surface and can break slicers and boolean operations."
                ),
                region="exact",
                count=len(degenerate),
                affected_face_indices=degenerate,
                affected_face_triangles=[
                    tuple(float(c) for c in mesh.triangles[i].ravel()) for i in degenerate
                ],
            )
        )

    if raw_mesh is None:
        return issues

    # STL stores one vertex triple per facet by design, so coincident
    # positions are the format's nature rather than a defect. OBJ and PLY
    # keep indices, where duplicates really are redundant.
    dup_vertices = [] if format == "stl" else duplicate_vertices(raw_mesh)
    if dup_vertices:
        positions = [
            tuple(float(c) for c in raw_mesh.vertices[group[0]]) for group in dup_vertices
        ]
        issues.append(
            MeshIssue(
                code="geometry.duplicate-vertices",
                category="geometry",
                severity="warning",
                title="Duplicate vertices",
                description=(
                    "The file stores the same position more than once. Merging "
                    "these vertices before export usually reduces file size and "
                    "avoids split edges."
                ),
                region="exact",
                count=int(sum(len(group) - 1 for group in dup_vertices)),
                affected_vertex_positions=positions,
            )
        )

    dup_faces = duplicate_faces(raw_mesh)
    if dup_faces:
        issues.append(
            MeshIssue(
                code="geometry.duplicate-faces",
                category="geometry",
                severity="error",
                title="Duplicate faces",
                description=(
                    "The file contains the same triangle more than once, which "
                    "double-counts area and can confuse repair tools."
                ),
                region="exact",
                count=len(dup_faces),
                affected_face_indices=[int(group[0]) for group in dup_faces],
                affected_face_triangles=[
                    tuple(float(c) for c in raw_mesh.triangles[group[0]].ravel())
                    for group in dup_faces
                ],
            )
        )

    return issues
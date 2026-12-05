"""Normals diagnostics: winding consistency and flipped faces."""

from __future__ import annotations

import numpy as np
import trimesh

from ..models import MeshIssue


def flipped_face_indices(mesh: trimesh.Trimesh) -> list[int]:
    """Faces whose normal disagrees with an adjacent face's normal."""
    if len(mesh.face_adjacency) == 0:
        return []
    dots = np.einsum(
        "ij,ij->i",
        mesh.face_normals[mesh.face_adjacency[:, 0]],
        mesh.face_normals[mesh.face_adjacency[:, 1]],
    )
    pairs = mesh.face_adjacency[dots < 0]
    return sorted({int(i) for pair in pairs for i in pair})


def analyze(mesh: trimesh.Trimesh) -> list[MeshIssue]:
    issues: list[MeshIssue] = []
    if mesh.is_winding_consistent:
        return issues

    flipped = flipped_face_indices(mesh)
    issues.append(
        MeshIssue(
            code="normals.inconsistent-winding",
            category="normals",
            severity="error",
            title="Face winding is inconsistent",
            description=(
                "Neighbouring faces point their normals in opposite directions, "
                "so the surface orientation is contradictory."
            ),
            region="exact",
            count=len(flipped),
            affected_face_indices=flipped,
            affected_face_triangles=[
                tuple(float(c) for c in mesh.triangles[i].ravel()) for i in flipped
            ],
        )
    )
    return issues
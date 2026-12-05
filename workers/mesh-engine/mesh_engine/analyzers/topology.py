"""Topology diagnostics: boundaries, manifoldness, winding, bodies."""

from __future__ import annotations

import numpy as np
import trimesh

from ..models import MeshIssue

# How many connected components before we mention it as an issue.
MULTI_BODY_THRESHOLD = 1


def _unique_edges_with_counts(mesh: trimesh.Trimesh) -> tuple[np.ndarray, np.ndarray]:
    unique_edges, _indices, counts = np.unique(
        mesh.edges_sorted,
        axis=0,
        return_index=True,
        return_counts=True,
    )
    return unique_edges, counts


def boundary_edges(mesh: trimesh.Trimesh) -> np.ndarray:
    """Edges that appear exactly once in the sorted edge list."""
    unique_edges, counts = _unique_edges_with_counts(mesh)
    return unique_edges[counts == 1]


def non_manifold_edges(mesh: trimesh.Trimesh) -> np.ndarray:
    """Edges shared by more than two faces."""
    unique_edges, counts = _unique_edges_with_counts(mesh)
    return unique_edges[counts > 2]


def edge_segments(mesh: trimesh.Trimesh, edges: np.ndarray) -> list[tuple[float, ...]]:
    """World-space endpoints (6 floats) of each edge row."""
    return [
        tuple(float(c) for c in mesh.vertices[edge[0]])
        + tuple(float(c) for c in mesh.vertices[edge[1]])
        for edge in edges
    ]


def face_triangles(mesh: trimesh.Trimesh, face_indices: list[int]) -> list[tuple[float, ...]]:
    """World-space corners (9 floats) of each face index."""
    return [tuple(float(c) for c in mesh.triangles[i].ravel()) for i in face_indices]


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

    if not mesh.is_watertight:
        boundary = boundary_edges(mesh)
        issues.append(
            MeshIssue(
                code="topology.open-boundaries",
                category="topology",
                severity="error",
                title="Mesh is not watertight",
                description=(
                    "Some edges are used by a single face, so the surface has an "
                    "open border. The mesh cannot be treated as a closed solid."
                ),
                region="exact",
                count=int(len(boundary)),
                affected_edge_vertex_pairs=[(int(a), int(b)) for a, b in boundary],
                affected_edge_segments=edge_segments(mesh, boundary),
            )
        )

    non_manifold = non_manifold_edges(mesh)
    if len(non_manifold) > 0:
        issues.append(
            MeshIssue(
                code="topology.non-manifold-edges",
                category="topology",
                severity="error",
                title="Edges shared by more than two faces",
                description=(
                    "These edges do not belong to a manifold surface: more than two "
                    "faces meet along them, so 'inside' and 'outside' are not well defined."
                ),
                region="exact",
                count=int(len(non_manifold)),
                affected_edge_vertex_pairs=[(int(a), int(b)) for a, b in non_manifold],
                affected_edge_segments=edge_segments(mesh, non_manifold),
            )
        )

    if not mesh.is_winding_consistent:
        flipped = flipped_face_indices(mesh)
        issues.append(
            MeshIssue(
                code="topology.inconsistent-winding",
                category="topology",
                severity="error",
                title="Face winding is inconsistent",
                description=(
                    "Neighbouring faces point their normals in opposite directions, "
                    "so the surface orientation is contradictory."
                ),
                region="exact",
                count=len(flipped),
                affected_face_indices=flipped,
                affected_face_triangles=face_triangles(mesh, flipped),
            )
        )

    if mesh.body_count > MULTI_BODY_THRESHOLD:
        issues.append(
            MeshIssue(
                code="topology.multiple-bodies",
                category="topology",
                severity="warning",
                title="Mesh contains multiple disconnected bodies",
                description=(
                    "The mesh is made of separate shells that do not touch. "
                    "Check whether they were meant to be one part."
                ),
                region="global",
                count=int(mesh.body_count),
            )
        )

    return issues
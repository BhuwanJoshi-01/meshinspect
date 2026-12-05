"""Complexity diagnostics: statistics plus size guardrails."""

from __future__ import annotations

import numpy as np
import trimesh

from ..models import BoundingBox, MeshIssue, MeshStats

# Face count above which we warn that inspection will feel slow.
SOFT_FACE_COUNT = 100_000


def build_stats(mesh: trimesh.Trimesh) -> MeshStats:
    bounds = mesh.bounds
    volume: float | None = None
    if mesh.is_watertight and mesh.is_winding_consistent:
        volume = float(mesh.volume)
    # Connected components of the face adjacency graph. mesh.split() would
    # also work but pulls in networkx through fill_holes for open meshes.
    components = trimesh.graph.connected_components(
        mesh.face_adjacency,
        nodes=np.arange(len(mesh.faces)),
    )
    component_face_counts = sorted((len(component) for component in components), reverse=True)
    return MeshStats(
        vertex_count=int(len(mesh.vertices)),
        face_count=int(len(mesh.faces)),
        edge_count=int(len(mesh.edges_unique)),
        bounding_box=BoundingBox(
            min=(float(bounds[0][0]), float(bounds[0][1]), float(bounds[0][2])),
            max=(float(bounds[1][0]), float(bounds[1][1]), float(bounds[1][2])),
        ),
        surface_area=float(mesh.area),
        volume=volume,
        is_watertight=bool(mesh.is_watertight),
        is_winding_consistent=bool(mesh.is_winding_consistent),
        component_count=int(mesh.body_count),
        component_face_counts=sorted(component_face_counts, reverse=True),
    )


def analyze(mesh: trimesh.Trimesh, soft_face_count: int = SOFT_FACE_COUNT) -> list[MeshIssue]:
    issues: list[MeshIssue] = []
    face_count = len(mesh.faces)
    if face_count > soft_face_count:
        issues.append(
            MeshIssue(
                code="complexity.high-face-count",
                category="complexity",
                severity="warning",
                title="Mesh is very dense",
                description=(
                    f"The mesh has {face_count:,} faces, more than the soft limit of "
                    f"{soft_face_count:,}. Diagnostics still run, but the viewer and "
                    "reports will be slower."
                ),
                region="global",
                count=face_count,
            )
        )
    return issues
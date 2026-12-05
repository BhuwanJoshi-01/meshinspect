"""Version comparison: statistics diff plus sampled vertex deviation.

The deviation is a best-effort approximation: vertices of one mesh are
sampled and projected onto the other with trimesh.proximity.closest_point.
It says nothing about corresponding faces, only about surface distance, so
it is reported with its sample count and skipped for very dense meshes.
"""

from __future__ import annotations

import numpy as np
import trimesh

from . import complexity

# Above these face counts the r-tree projection dominates the job, so the
# deviation is skipped and the stats diff alone is reported.
DEVIATION_FACE_CAP = 200_000

# How many vertices are sampled per direction.
SAMPLE_CAP = 10_000


def sample_vertices(vertices: np.ndarray, cap: int = SAMPLE_CAP) -> np.ndarray:
    """Evenly spaced vertex sample, deterministic for the same input."""
    if len(vertices) <= cap:
        return vertices
    indices = np.linspace(0, len(vertices) - 1, cap).astype(int)
    return vertices[indices]


def deviation(mesh: trimesh.Trimesh, points: np.ndarray) -> dict:
    """Distance statistics from `points` to the surface of `mesh`."""
    _, distances, _ = trimesh.proximity.closest_point(mesh, points)
    dist = np.asarray(distances, dtype=float)
    if len(dist) == 0:
        return {"samples": 0, "mean": 0.0, "max": 0.0, "p95": 0.0}
    return {
        "samples": int(len(dist)),
        "mean": float(dist.mean()),
        "max": float(dist.max()),
        "p95": float(np.percentile(dist, 95)),
    }


def compare(mesh_a: trimesh.Trimesh, mesh_b: trimesh.Trimesh) -> dict:
    """Statistics diff plus sampled deviation in both directions."""
    result: dict = {
        "statsA": complexity.build_stats(mesh_a).to_dict(),
        "statsB": complexity.build_stats(mesh_b).to_dict(),
        "deviation": None,
        "notes": [],
    }
    if len(mesh_a.faces) > DEVIATION_FACE_CAP or len(mesh_b.faces) > DEVIATION_FACE_CAP:
        result["notes"].append(
            f"sampled deviation skipped: a mesh exceeds {DEVIATION_FACE_CAP:,} faces",
        )
        return result

    result["deviation"] = {
        "a_to_b": deviation(mesh_a, sample_vertices(mesh_b.vertices)),
        "b_to_a": deviation(mesh_b, sample_vertices(mesh_a.vertices)),
    }
    return result
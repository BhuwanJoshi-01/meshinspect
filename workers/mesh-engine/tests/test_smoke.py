"""Smoke tests for the analysis engine skeleton.

These lock in the trimesh API names the analyzers will build on (watertight
check, winding consistency, body count) so a dependency bump that changes
them fails here first.
"""

import numpy as np
import trimesh

# Unit cube as explicit triangles, wound outward, bottom face first and the
# two top-face triangles last so faces[:6] gives an open box.
CUBE_VERTICES = np.array(
    [
        [0.0, 0.0, 0.0],  # 0
        [1.0, 0.0, 0.0],  # 1
        [1.0, 1.0, 0.0],  # 2
        [0.0, 1.0, 0.0],  # 3
        [0.0, 0.0, 1.0],  # 4
        [1.0, 0.0, 1.0],  # 5
        [1.0, 1.0, 1.0],  # 6
        [0.0, 1.0, 1.0],  # 7
    ]
)
CUBE_FACES = np.array(
    [
        [0, 2, 1],  # -Z
        [0, 3, 2],  # -Z
        [1, 6, 5],  # +X
        [1, 2, 6],  # +X
        [0, 4, 7],  # -X
        [0, 7, 3],  # -X
        [2, 7, 6],  # +Y
        [2, 3, 7],  # +Y
        [0, 1, 5],  # -Y
        [0, 5, 4],  # -Y
        [4, 5, 6],  # +Z
        [4, 6, 7],  # +Z
    ]
)


def test_dependencies_import() -> None:
    assert trimesh.__version__
    assert np.__version__


def test_closed_cube_is_watertight() -> None:
    cube = trimesh.creation.box(extents=(1.0, 1.0, 1.0))
    assert cube.is_watertight
    assert cube.is_winding_consistent
    assert cube.body_count == 1


def test_explicit_cube_matches_creation() -> None:
    cube = trimesh.Trimesh(vertices=CUBE_VERTICES, faces=CUBE_FACES, process=False)
    assert cube.is_watertight
    assert cube.is_winding_consistent


def test_open_box_reports_boundary_edges() -> None:
    # Ten of the twelve cube triangles with the top (+Z) face removed: an
    # open mesh whose rim leaves four boundary edges.
    open_box = trimesh.Trimesh(
        vertices=CUBE_VERTICES,
        faces=CUBE_FACES[:10],
        process=False,
    )
    assert not open_box.is_watertight
    # Boundary edges appear exactly once in the sorted edge list.
    _, counts = np.unique(open_box.edges_sorted, axis=0, return_counts=True)
    assert (counts == 1).sum() == 4
"""Analyzer tests against synthetic meshes with known properties."""

import numpy as np
import trimesh

from main import analyze_mesh
from mesh_engine.analyzers import complexity, geometry, normals, topology
from mesh_engine.models import AnalysisResult

CUBE_VERTICES = np.array(
    [
        [0.0, 0.0, 0.0],
        [1.0, 0.0, 0.0],
        [1.0, 1.0, 0.0],
        [0.0, 1.0, 0.0],
        [0.0, 0.0, 1.0],
        [1.0, 0.0, 1.0],
        [1.0, 1.0, 1.0],
        [0.0, 1.0, 1.0],
    ]
)
# Twelve outward-wound triangles; the last two form the +Z face.
CUBE_FACES = np.array(
    [
        [0, 2, 1], [0, 3, 2],
        [1, 6, 5], [1, 2, 6],
        [0, 4, 7], [0, 7, 3],
        [2, 7, 6], [2, 3, 7],
        [0, 1, 5], [0, 5, 4],
        [4, 5, 6], [4, 6, 7],
    ]
)


def closed_cube() -> trimesh.Trimesh:
    return trimesh.Trimesh(vertices=CUBE_VERTICES, faces=CUBE_FACES, process=False)


def open_box() -> trimesh.Trimesh:
    # Top face removed: an open mesh with a four-edge rim.
    return trimesh.Trimesh(vertices=CUBE_VERTICES, faces=CUBE_FACES[:10], process=False)


def two_cubes() -> trimesh.Trimesh:
    shifted = CUBE_VERTICES + np.array([3.0, 0.0, 0.0])
    return trimesh.Trimesh(
        vertices=np.vstack([CUBE_VERTICES, shifted]),
        faces=np.vstack([CUBE_FACES, CUBE_FACES + len(CUBE_VERTICES)]),
        process=False,
    )


def test_closed_cube_is_clean() -> None:
    mesh = closed_cube()
    issues = topology.analyze(mesh) + complexity.analyze(mesh)
    assert issues == []
    stats = complexity.build_stats(mesh)
    assert stats.is_watertight
    assert stats.is_winding_consistent
    assert stats.component_count == 1
    assert stats.volume is not None
    assert abs(stats.volume - 1.0) < 1e-9
    assert abs(stats.surface_area - 6.0) < 1e-9


def test_open_box_reports_boundary_edges() -> None:
    issues = topology.analyze(open_box())
    codes = [issue.code for issue in issues]
    assert "topology.open-boundaries" in codes
    boundary = next(issue for issue in issues if issue.code == "topology.open-boundaries")
    assert boundary.count == 4
    assert boundary.region == "exact"
    assert len(boundary.affected_edge_vertex_pairs) == 4
    # the viewer draws from coordinates, not indices
    assert len(boundary.affected_edge_segments) == 4
    assert all(len(seg) == 6 for seg in boundary.affected_edge_segments)


def test_two_cubes_report_multiple_bodies() -> None:
    issues = topology.analyze(two_cubes())
    codes = [issue.code for issue in issues]
    assert "topology.multiple-bodies" in codes
    stats = complexity.build_stats(two_cubes())
    assert stats.component_count == 2
    assert stats.component_face_counts == [12, 12]


def test_flipped_face_reports_inconsistent_winding() -> None:
    mesh = closed_cube()
    faces = mesh.faces.copy()
    faces[0] = [faces[0][1], faces[0][0], faces[0][2]]  # reverse one triangle
    mesh.faces = faces
    assert not mesh.is_winding_consistent
    issues = normals.analyze(mesh)
    codes = [issue.code for issue in issues]
    assert "normals.inconsistent-winding" in codes
    winding = next(issue for issue in issues if issue.code == "normals.inconsistent-winding")
    assert winding.count > 0
    assert winding.category == "normals"
    assert winding.affected_face_indices
    assert len(winding.affected_face_triangles) == winding.count
    assert all(len(tri) == 9 for tri in winding.affected_face_triangles)


def test_degenerate_face_detected() -> None:
    vertices = np.array(
        [
            [0.0, 0.0, 0.0],
            [0.5, 0.0, 0.0],  # collinear with neighbours: zero-area face
            [1.0, 0.0, 0.0],
            [0.0, 1.0, 0.0],
            [1.0, 1.0, 0.0],
            [0.0, 2.0, 0.0],
        ]
    )
    faces = np.array([[0, 1, 2], [3, 4, 5]])
    mesh = trimesh.Trimesh(vertices=vertices, faces=faces, process=False)
    issues = geometry.analyze(mesh)
    degenerate = next((i for i in issues if i.code == "geometry.degenerate-faces"), None)
    assert degenerate is not None
    assert degenerate.count == 1


def test_duplicate_vertices_and_faces_detected() -> None:
    vertices = np.vstack([CUBE_VERTICES, CUBE_VERTICES[0]])
    faces = np.vstack([CUBE_FACES, [[0, 2, 1]]])
    raw = trimesh.Trimesh(vertices=vertices, faces=faces, process=False)
    processed = trimesh.Trimesh(vertices=vertices, faces=faces, process=True)
    issues = geometry.analyze(processed, raw)
    codes = [issue.code for issue in issues]
    assert "geometry.duplicate-vertices" in codes
    assert "geometry.duplicate-faces" in codes
    duplicates = next(i for i in issues if i.code == "geometry.duplicate-vertices")
    assert duplicates.count == 1

    # STL stores per-facet vertices by design; the check must not fire there
    stl_issues = geometry.analyze(processed, raw, "stl")
    assert "geometry.duplicate-vertices" not in [i.code for i in stl_issues]


def test_non_manifold_edge_detected() -> None:
    # Four triangles fanned around one shared edge (0,1): that edge carries
    # four faces, which is more than a manifold surface allows.
    vertices = np.array(
        [
            [0.0, 0.0, 0.0],
            [1.0, 0.0, 0.0],
            [0.5, 1.0, 0.0],
            [0.5, 0.0, 1.0],
            [0.5, -1.0, 0.0],
            [0.5, 0.0, -1.0],
        ]
    )
    faces = np.array([[0, 1, 2], [0, 1, 3], [0, 1, 4], [0, 1, 5]])
    mesh = trimesh.Trimesh(vertices=vertices, faces=faces, process=False)
    issues = topology.analyze(mesh)
    non_manifold = next(
        (issue for issue in issues if issue.code == "topology.non-manifold-edges"), None
    )
    assert non_manifold is not None
    assert non_manifold.count == 1
    assert non_manifold.affected_edge_vertex_pairs == [(0, 1)]


def test_result_json_matches_shared_contract() -> None:
    result = analyze_mesh(closed_cube(), max_triangles=1_000_000)
    assert isinstance(result, AnalysisResult)
    payload = result.to_dict()
    assert payload["engineVersion"]
    assert payload["durationMs"] >= 0
    stats = payload["stats"]
    for key in (
        "vertexCount", "faceCount", "edgeCount", "boundingBox", "surfaceArea",
        "volume", "isWatertight", "isWindingConsistent", "componentCount",
        "componentFaceCounts",
    ):
        assert key in stats, f"stats missing {key}"
    assert set(stats["boundingBox"]) == {"min", "max", "size"}
    issue_keys = {"id", "code", "category", "severity", "title", "description", "region", "count"}
    for issue in payload["issues"]:
        assert issue_keys <= set(issue)


def test_compare_reports_stats_and_deviation() -> None:
    import trimesh as tm

    from mesh_engine.analyzers import compare

    a = tm.creation.box(extents=(1.0, 1.0, 1.0))
    b = tm.creation.box(
        extents=(1.0, 1.0, 1.0),
        transform=tm.transformations.translation_matrix([0.1, 0.0, 0.0]),
    )
    result = compare.compare(a, b)
    assert result["statsA"]["faceCount"] == 12
    assert result["statsB"]["faceCount"] == 12
    assert result["deviation"] is not None
    # vertices of b sit 0.1 away from a's surface on one axis
    assert result["deviation"]["b_to_a"]["max"] < 0.15
    assert result["deviation"]["a_to_b"]["max"] < 0.15


def test_compare_identical_meshes_have_zero_deviation() -> None:
    from mesh_engine.analyzers import compare

    a = trimesh.creation.box(extents=(1.0, 1.0, 1.0))
    result = compare.compare(a, a)
    assert result["deviation"]["a_to_b"]["max"] == 0.0
    assert result["deviation"]["b_to_a"]["max"] == 0.0


def test_triangle_limit_rejects_huge_mesh() -> None:
    import pytest

    with pytest.raises(ValueError, match="triangle limit"):
        analyze_mesh(closed_cube(), max_triangles=3)
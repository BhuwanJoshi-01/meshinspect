"""Result types matching packages/shared-types.

The field names and shapes here are the wire contract between the engine
and the API/web app. Any change must be mirrored in the TypeScript
package and checked by the schema tests.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Literal

Severity = Literal["error", "warning", "info"]
IssueCategory = Literal["topology", "geometry", "normals", "complexity"]
IssueRegion = Literal["exact", "approximate", "global"]


@dataclass(frozen=True)
class BoundingBox:
    min: tuple[float, float, float]
    max: tuple[float, float, float]

    def to_dict(self) -> dict:
        return {"min": list(self.min), "max": list(self.max), "size": self.size()}

    def size(self) -> tuple[float, float, float]:
        return tuple(hi - lo for lo, hi in zip(self.min, self.max, strict=True))  # type: ignore[return-value]


@dataclass(frozen=True)
class MeshStats:
    vertex_count: int
    face_count: int
    edge_count: int
    bounding_box: BoundingBox
    surface_area: float
    volume: float | None
    is_watertight: bool
    is_winding_consistent: bool
    component_count: int
    component_face_counts: list[int]

    def to_dict(self) -> dict:
        return {
            "vertexCount": self.vertex_count,
            "faceCount": self.face_count,
            "edgeCount": self.edge_count,
            "boundingBox": self.bounding_box.to_dict(),
            "surfaceArea": self.surface_area,
            "volume": self.volume,
            "isWatertight": self.is_watertight,
            "isWindingConsistent": self.is_winding_consistent,
            "componentCount": self.component_count,
            "componentFaceCounts": list(self.component_face_counts),
        }


@dataclass(frozen=True)
class MeshIssue:
    code: str
    category: IssueCategory
    severity: Severity
    title: str
    description: str
    region: IssueRegion
    count: int
    affected_face_indices: list[int] = field(default_factory=list)
    affected_edge_vertex_pairs: list[tuple[int, int]] = field(default_factory=list)
    affected_vertex_indices: list[int] = field(default_factory=list)
    # World-space geometry for exact regions. Indices alone cannot cross the
    # boundary between the engine (merged vertices) and the viewer (file
    # vertex order), so exact issues carry coordinates.
    affected_edge_segments: list[tuple[float, ...]] = field(default_factory=list)
    affected_face_triangles: list[tuple[float, ...]] = field(default_factory=list)
    affected_vertex_positions: list[tuple[float, ...]] = field(default_factory=list)

    def to_dict(self) -> dict:
        payload: dict = {
            "id": self.code,
            "code": self.code,
            "category": self.category,
            "severity": self.severity,
            "title": self.title,
            "description": self.description,
            "region": self.region,
            "count": self.count,
        }
        if self.affected_face_indices:
            payload["affectedFaceIndices"] = list(self.affected_face_indices)
        if self.affected_edge_vertex_pairs:
            payload["affectedEdgeVertexPairs"] = [list(pair) for pair in self.affected_edge_vertex_pairs]
        if self.affected_vertex_indices:
            payload["affectedVertexIndices"] = list(self.affected_vertex_indices)
        if self.affected_edge_segments:
            payload["affectedEdgeSegments"] = [list(seg) for seg in self.affected_edge_segments]
        if self.affected_face_triangles:
            payload["affectedFaceTriangles"] = [list(tri) for tri in self.affected_face_triangles]
        if self.affected_vertex_positions:
            payload["affectedVertexPositions"] = [list(pos) for pos in self.affected_vertex_positions]
        return payload


@dataclass(frozen=True)
class AnalysisResult:
    engine_version: str
    stats: MeshStats
    issues: list[MeshIssue]
    duration_ms: int
    finished_at: str

    def to_dict(self) -> dict:
        return {
            "engineVersion": self.engine_version,
            "stats": self.stats.to_dict(),
            "issues": [issue.to_dict() for issue in self.issues],
            "durationMs": self.duration_ms,
            "finishedAt": self.finished_at,
        }
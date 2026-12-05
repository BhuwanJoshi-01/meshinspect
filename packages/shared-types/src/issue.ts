/**
 * The shared issue contract.
 *
 * Every diagnostic the engine produces is expressed as a MeshIssue. The
 * frontend renders issues as a list and, when the issue carries geometry
 * references, highlights them in the 3D viewer.
 */

export type Severity = 'error' | 'warning' | 'info';

export type IssueCategory = 'topology' | 'geometry' | 'normals' | 'complexity';

/**
 * How precisely an issue maps back to geometry.
 *
 * - `exact` - the affected indices reference real faces, edges and vertices
 *   of the uploaded mesh, so the viewer can highlight them directly.
 * - `approximate` - the indices approximate the affected region (for example
 *   a bounding box of an expensive check that only roughly localises it).
 * - `global` - no geometry references; the finding is about the mesh as a
 *   whole (for example watertightness or total face count).
 *
 * Not every algorithm can return exact affected geometry. The region field
 * makes that distinction explicit instead of hiding it.
 */
export type IssueRegion = 'exact' | 'approximate' | 'global';

export interface MeshIssue {
  /** stable id, unique within one analysis run */
  id: string;
  /** machine-readable code, for example `TOPO_BOUNDARY_EDGES` */
  code: string;
  category: IssueCategory;
  severity: Severity;
  title: string;
  /** explains what was found and what it may imply */
  description: string;
  region: IssueRegion;
  /** how many geometry elements this issue accounts for */
  count: number;
  affectedFaceIndices?: number[];
  affectedEdgeIndices?: number[];
  /**
   * Vertex index pairs for affected edges. The viewer needs positions, not
   * edge ids, so the engine reports the pairs alongside the indices whenever
   * it can. Edge indices alone are only meaningful for meshes parsed the same
   * way on both sides.
   */
  affectedEdgeVertexPairs?: Array<[number, number]>;
  affectedVertexIndices?: number[];

  /**
   * World-space endpoints of each affected edge, as six floats per edge:
   * x1, y1, z1, x2, y2, z2. Indices alone cannot cross the boundary between
   * the engine (which merges duplicate vertices) and the viewer (which keeps
   * the file's own vertex order), so exact-region issues carry coordinates.
   */
  affectedEdgeSegments?: Array<[number, number, number, number, number, number]>;
  /**
   * World-space corners of each affected triangle, as nine floats per
   * triangle: x1..z3. Same reasoning as affectedEdgeSegments.
   */
  affectedFaceTriangles?: Array<
    [number, number, number, number, number, number, number, number, number]
  >;
  /** World-space positions of affected vertices, three floats each. */
  affectedVertexPositions?: Array<[number, number, number]>;
}

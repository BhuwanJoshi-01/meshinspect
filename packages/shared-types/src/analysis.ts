import type { MeshIssue } from './issue.ts';

export interface BoundingBox {
  min: [number, number, number];
  max: [number, number, number];
  /** max - min, in the mesh's declared units */
  size: [number, number, number];
}

export interface MeshStats {
  vertexCount: number;
  faceCount: number;
  edgeCount: number;
  boundingBox: BoundingBox;
  /** total surface area, in squared units */
  surfaceArea: number;
  /** null when the mesh is not watertight with consistent winding: volume is undefined */
  volume: number | null;
  isWatertight: boolean;
  isWindingConsistent: boolean;
  componentCount: number;
  /** face count per connected component, sorted largest first; used for component isolation */
  componentFaceCounts: number[];
}

/**
 * What the analysis engine returns for one mesh. This object is stored as
 * JSONB in PostgreSQL and embedded verbatim in exported reports.
 */
export interface AnalysisResult {
  /** version of the mesh-engine that produced this result */
  engineVersion: string;
  stats: MeshStats;
  issues: MeshIssue[];
  /** wall-clock time the engine spent analysing, in milliseconds */
  durationMs: number;
  /** ISO 8601 timestamp */
  finishedAt: string;
}

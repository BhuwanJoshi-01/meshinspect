import type { AnalysisResult } from './analysis.ts';

/**
 * Physical units a model can be declared in. MeshInspect never infers units
 * from coordinates: STL carries none, and OBJ/PLY conventions vary. The user
 * picks the unit at upload time and every derived measurement follows it.
 */
export type Unit = 'mm' | 'cm' | 'm' | 'in';

export interface MeshInfo {
  id: string;
  /** the original filename as uploaded (stored for display, never for paths) */
  filename: string;
  /** lowercase file extension: `stl`, `obj` or `ply` */
  format: string;
  sizeBytes: number;
  unit: Unit;
}

/**
 * The envelope of an exported report. JSON is the canonical format; the HTML
 * report is rendered from the same object.
 */
export interface Report {
  schemaVersion: 1;
  generatedAt: string;
  mesh: MeshInfo;
  analysis: AnalysisResult;
}

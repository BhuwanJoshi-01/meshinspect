import type { Unit } from '@meshinspect/shared-types';
import { defineStore } from 'pinia';
import { ref } from 'vue';

export type MeshFormat = 'stl' | 'obj' | 'ply';

export interface UploadedMesh {
  id: string;
  file: File;
  name: string;
  format: MeshFormat;
  /**
   * Declared by the user at upload time. MeshInspect never infers units from
   * coordinates: STL stores none and OBJ/PLY conventions vary.
   */
  unit: Unit;
  sizeBytes: number;
  addedAt: string;
}

const FORMATS: ReadonlySet<string> = new Set(['stl', 'obj', 'ply']);

export function formatOf(filename: string): MeshFormat | null {
  const ext = filename.split('.').pop()?.toLowerCase();
  if (!ext) return null;
  return FORMATS.has(ext) ? (ext as MeshFormat) : null;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/**
 * M1 keeps uploaded meshes in memory for the session. Phase 2 persists them
 * through the API (projects, uploads, jobs) and this store becomes a cache.
 */
export const useMeshStore = defineStore('meshes', () => {
  const meshes = ref<UploadedMesh[]>([]);

  function add(file: File, unit: Unit): { mesh: UploadedMesh } | { error: string } {
    const format = formatOf(file.name);
    if (!format) {
      return { error: `"${file.name}" is not an STL, OBJ or PLY file.` };
    }
    const mesh: UploadedMesh = {
      id: crypto.randomUUID(),
      file,
      name: file.name,
      format,
      unit,
      sizeBytes: file.size,
      addedAt: new Date().toISOString(),
    };
    meshes.value.push(mesh);
    return { mesh };
  }

  function remove(id: string): void {
    const index = meshes.value.findIndex((m) => m.id === id);
    if (index >= 0) meshes.value.splice(index, 1);
  }

  function get(id: string | undefined): UploadedMesh | undefined {
    return meshes.value.find((m) => m.id === id);
  }

  return { meshes, add, remove, get };
});

import type { Unit } from '@meshinspect/shared-types';
import { defineStore } from 'pinia';
import { ref } from 'vue';
import {
  type AnalysisResponse,
  cancelJob as apiCancelJob,
  createProject,
  fetchMeshBytes,
  getAnalysis,
  type JobRecord,
  listMeshes,
  listProjects,
  type MeshRecord,
  type ProjectRecord,
  subscribeJobEvents,
  uploadMesh,
} from '../services/api.ts';

export type MeshFormat = 'stl' | 'obj' | 'ply';

export interface MeshEntry {
  id: string;
  name: string;
  format: MeshFormat;
  /**
   * Declared by the user at upload time. MeshInspect never infers units from
   * coordinates: STL stores none and OBJ/PLY conventions vary.
   */
  unit: Unit;
  sizeBytes: number;
  addedAt: string;
  /** Local copy kept for this session so the viewer renders instantly. */
  file: File | null;
  job: JobRecord | null;
  analysis: AnalysisResponse | null;
  loadError: string | null;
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

function entryFrom(record: MeshRecord, file: File | null): MeshEntry {
  return {
    id: record.id,
    name: record.filename,
    format: record.format,
    unit: record.unit,
    sizeBytes: record.size_bytes,
    addedAt: record.created_at,
    file,
    job: null,
    analysis: null,
    loadError: null,
  };
}

/**
 * The server is the source of truth for meshes; this store caches the list,
 * the job state and the analysis results, and keeps the uploaded File around
 * for the session so the viewer does not re-download bytes.
 */
export const useMeshStore = defineStore('meshes', () => {
  const meshes = ref<MeshEntry[]>([]);
  const projects = ref<ProjectRecord[]>([]);
  const loading = ref(false);
  const error = ref<string | null>(null);
  const unsubscribers = new Map<string, () => void>();

  async function refreshProjects(): Promise<void> {
    try {
      const { projects: records } = await listProjects();
      projects.value = records;
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
    }
  }

  async function addProject(name: string): Promise<ProjectRecord | null> {
    try {
      const project = await createProject(name);
      projects.value = [...projects.value, project];
      return project;
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
      return null;
    }
  }

  async function refresh(): Promise<void> {
    loading.value = true;
    error.value = null;
    try {
      const { meshes: records } = await listMeshes();
      const previous = new Map(meshes.value.map((entry) => [entry.id, entry]));
      meshes.value = records.map((record) => {
        const cached = previous.get(record.id);
        return entryFrom(record, cached?.file ?? null);
      });
      for (const entry of meshes.value) {
        if (entry.job !== null && isTerminal(entry.job.status)) {
          if (entry.analysis === null) void loadAnalysis(entry);
        } else {
          watchJob(entry);
        }
      }
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
    } finally {
      loading.value = false;
    }
  }

  /**
   * Follows a job to completion and stores the analysis when it succeeds.
   * Active jobs get an event subscription; terminal ones are left alone.
   */
  function watchJob(entry: MeshEntry): void {
    if (entry.job === null) return;
    if (isTerminal(entry.job.status)) return;
    if (unsubscribers.has(entry.id)) return;

    if (entry.job.status !== 'queued' && entry.job.status !== 'running') return;
    const unsubscribe = subscribeJobEvents(
      entry.job.id,
      (job) => {
        entry.job = job;
        if (isTerminal(job.status)) {
          unsubscribe();
          unsubscribers.delete(entry.id);
          void loadAnalysis(entry);
        }
      },
      (message) => {
        entry.loadError = message;
      },
    );
    unsubscribers.set(entry.id, unsubscribe);
  }

  async function loadAnalysis(entry: MeshEntry): Promise<void> {
    try {
      entry.analysis = await getAnalysis(entry.id);
    } catch {
      // the polling loop will retry on the next refresh
    }
  }

  function isTerminal(status: JobRecord['status']): boolean {
    return status === 'succeeded' || status === 'failed' || status === 'cancelled';
  }

  async function upload(file: File, unit: Unit, projectId?: string): Promise<MeshEntry | null> {
    const format = formatOf(file.name);
    if (!format) {
      error.value = `"${file.name}" is not an STL, OBJ or PLY file.`;
      return null;
    }
    try {
      const { mesh, job } = await uploadMesh(file, unit, projectId);
      meshes.value.unshift(entryFrom(mesh, file));
      // unshift stores a reactive proxy; watch through that, not the raw object
      const entry = meshes.value.find((m) => m.id === mesh.id);
      if (!entry) return null;
      entry.job = job;
      watchJob(entry);
      return entry;
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
      return null;
    }
  }

  /** Returns the bytes for a mesh, downloading them once per session. */
  async function loadBytes(entry: MeshEntry): Promise<ArrayBuffer> {
    if (entry.file !== null) return entry.file.arrayBuffer();
    const buffer = await fetchMeshBytes(entry.id);
    entry.file = new File([buffer], entry.name, { type: 'application/octet-stream' });
    return buffer;
  }

  function get(id: string | undefined): MeshEntry | undefined {
    return meshes.value.find((mesh) => mesh.id === id);
  }

  async function cancelJob(jobId: string): Promise<void> {
    error.value = null;
    try {
      await apiCancelJob(jobId);
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
    }
  }

  return {
    meshes,
    projects,
    loading,
    error,
    refresh,
    refreshProjects,
    addProject,
    upload,
    loadBytes,
    get,
    cancelJob,
  };
});

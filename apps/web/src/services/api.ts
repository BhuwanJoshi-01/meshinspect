import type { MeshIssue, MeshStats, Unit } from '@meshinspect/shared-types';

const TOKEN_KEY = 'meshinspect.token';

export class ApiError extends Error {
  readonly status: number;

  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string | null): void {
  if (token === null) localStorage.removeItem(TOKEN_KEY);
  else localStorage.setItem(TOKEN_KEY, token);
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  const token = getToken();
  if (token !== null) headers.set('Authorization', `Bearer ${token}`);
  // FormData bodies set their own boundary; only string bodies need this.
  if (typeof init.body === 'string') headers.set('Content-Type', 'application/json');

  const response = await fetch(`/api/v1${path}`, { ...init, headers });
  if (!response.ok) {
    let message = `Request failed with status ${response.status}`;
    try {
      const body: unknown = await response.json();
      if (typeof body === 'object' && body !== null && 'error' in body) {
        const error = (body as { error: unknown }).error;
        if (typeof error === 'string') message = error;
      }
    } catch {
      // keep the default message
    }
    throw new ApiError(message, response.status);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}

// --- wire types mirroring the Go API responses ---

export interface UserRecord {
  id: string;
  email: string;
  created_at: string;
}

export interface TokenResponse {
  token: string;
  user: UserRecord;
}

export interface MeshRecord {
  id: string;
  filename: string;
  format: 'stl' | 'obj' | 'ply';
  size_bytes: number;
  unit: Unit;
  created_at: string;
}

export interface JobRecord {
  id: string;
  mesh_id: string;
  status: 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled';
  error?: string;
  created_at: string;
  finished_at?: string;
}

export interface AnalysisResponse {
  job_status: JobRecord['status'];
  analysis_id?: string;
  engine_version?: string;
  stats?: MeshStats;
  issues?: MeshIssue[];
  duration_ms?: number;
  finished_at?: string;
  error?: string;
}

export interface MeshDetailResponse {
  mesh: MeshRecord;
  job: JobRecord | null;
  analysis: AnalysisResponse | null;
}

// --- auth ---

export function register(email: string, password: string): Promise<TokenResponse> {
  return request('/auth/register', { method: 'POST', body: JSON.stringify({ email, password }) });
}

export function login(email: string, password: string): Promise<TokenResponse> {
  return request('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) });
}

export function me(): Promise<UserRecord> {
  return request('/auth/me');
}

// --- meshes and jobs ---

export function listMeshes(): Promise<{ meshes: MeshRecord[] }> {
  return request('/meshes');
}

export function getMesh(meshId: string): Promise<MeshDetailResponse> {
  return request(`/meshes/${meshId}`);
}

export function uploadMesh(
  file: File,
  unit: Unit,
  projectId?: string,
): Promise<{ mesh: MeshRecord; job: JobRecord }> {
  const form = new FormData();
  form.append('file', file);
  form.append('unit', unit);
  if (projectId !== undefined) form.append('project_id', projectId);
  return request('/meshes', { method: 'POST', body: form });
}

export async function fetchMeshBytes(meshId: string): Promise<ArrayBuffer> {
  const response = await fetch(`/api/v1/meshes/${meshId}/file`, {
    headers: { Authorization: `Bearer ${getToken() ?? ''}` },
  });
  if (!response.ok) throw new ApiError('Could not download mesh bytes', response.status);
  return response.arrayBuffer();
}

export function getJob(jobId: string): Promise<JobRecord> {
  return request(`/jobs/${jobId}`);
}

export function cancelJob(jobId: string): Promise<JobRecord> {
  return request(`/jobs/${jobId}/cancel`, { method: 'POST' });
}

export function getAnalysis(meshId: string): Promise<AnalysisResponse> {
  return request(`/meshes/${meshId}/analysis`);
}

// --- projects ---

export interface ProjectRecord {
  id: string;
  name: string;
  is_default: boolean;
  created_at: string;
}

export function listProjects(): Promise<{ projects: ProjectRecord[] }> {
  return request('/projects');
}

export function createProject(name: string): Promise<ProjectRecord> {
  return request('/projects', { method: 'POST', body: JSON.stringify({ name }) });
}

// --- history and reports ---

export interface AnalysisSummary {
  id: string;
  job_id: string;
  engine_version: string;
  duration_ms: number;
  issue_count: number;
  finished_at: string;
}

export function listAnalyses(meshId: string): Promise<{ analyses: AnalysisSummary[] }> {
  return request(`/meshes/${meshId}/analyses`);
}

export interface HtmlReportRecord {
  id: string;
  format: string;
  created_at: string;
  url: string;
}

export function createHtmlReport(analysisId: string): Promise<HtmlReportRecord> {
  return request(`/analyses/${analysisId}/reports`, {
    method: 'POST',
    body: JSON.stringify({ format: 'html' }),
  });
}

/**
 * Downloads a report through the authenticated fetch layer and hands it to
 * the browser as a file; a plain link cannot carry the auth header.
 */
export async function downloadReport(url: string, filename: string): Promise<void> {
  const response = await fetch(url, {
    headers: { Authorization: `Bearer ${getToken() ?? ''}` },
  });
  if (!response.ok) throw new ApiError('Report download failed', response.status);
  const blob = await response.blob();
  const objectUrl = URL.createObjectURL(blob);
  const anchor = document.createElement('a');
  anchor.href = objectUrl;
  anchor.download = filename;
  anchor.click();
  URL.revokeObjectURL(objectUrl);
}

// --- comparisons ---

export interface ComparisonRecord {
  id: string;
  project_id: string;
  mesh_a: string;
  mesh_b: string;
  status: 'queued' | 'running' | 'succeeded' | 'failed' | 'cancelled';
  error?: string;
  result?: ComparisonResult;
  created_at: string;
  finished_at?: string;
}

export interface ComparisonResult {
  statsA: MeshStats;
  statsB: MeshStats;
  deviation: {
    a_to_b: { samples: number; mean: number; max: number; p95: number };
    b_to_a: { samples: number; mean: number; max: number; p95: number };
  } | null;
  notes: string[];
}

export function createComparison(meshA: string, meshB: string): Promise<ComparisonRecord> {
  return request('/comparisons', {
    method: 'POST',
    body: JSON.stringify({ meshA, meshB }),
  });
}

export function getComparison(comparisonId: string): Promise<ComparisonRecord> {
  return request(`/comparisons/${comparisonId}`);
}

/**
 * Streams job status changes over server-sent events using fetch, so the
 * Authorization header works (EventSource cannot send one).
 */
export function subscribeJobEvents(
  jobId: string,
  onStatus: (job: JobRecord) => void,
  onError: (message: string) => void,
): () => void {
  const controller = new AbortController();
  void (async () => {
    try {
      const response = await fetch(`/api/v1/jobs/${jobId}/events`, {
        headers: { Authorization: `Bearer ${getToken() ?? ''}`, Accept: 'text/event-stream' },
        signal: controller.signal,
      });
      if (!response.ok || response.body === null) {
        onError(`Job events failed with status ${response.status}`);
        return;
      }
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';
      for (;;) {
        const { done, value } = await reader.read();
        if (done) return;
        buffer += decoder.decode(value, { stream: true });
        let separator = buffer.indexOf('\n\n');
        while (separator !== -1) {
          const event = buffer.slice(0, separator);
          buffer = buffer.slice(separator + 2);
          separator = buffer.indexOf('\n\n');
          const dataLine = event.split('\n').find((line) => line.startsWith('data: '));
          if (dataLine === undefined) continue;
          try {
            onStatus(JSON.parse(dataLine.slice('data: '.length)) as JobRecord);
          } catch {
            // ignore malformed frames
          }
        }
      }
    } catch (err) {
      if (!controller.signal.aborted) onError(err instanceof Error ? err.message : String(err));
    }
  })();
  return () => controller.abort();
}

<script setup lang="ts">
import type { MeshIssue } from '@meshinspect/shared-types';
import { computed, onMounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import {
  type AnalysisSummary,
  createHtmlReport,
  downloadReport,
  listAnalyses,
} from '../../services/api.ts';
import { formatBytes, useMeshStore } from '../../stores/meshes.ts';
import DiagnosticsPanel from '../diagnostics/DiagnosticsPanel.vue';
import type { GeometryInfo, Projection, ViewMode } from '../mesh-viewer/MeshViewer.ts';
import MeshViewport from '../mesh-viewer/MeshViewport.vue';

const route = useRoute();
const store = useMeshStore();

const entry = computed(() => store.get(route.params.id as string | undefined));

const mode = ref<ViewMode>('solid');
const projection = ref<Projection>('perspective');
const showGrid = ref(true);
const showAxes = ref(false);
const showBoundingBox = ref(false);
const panelOpen = ref(true);
const info = ref<GeometryInfo | null>(null);
const loadError = ref<string | null>(null);
const buffer = ref<ArrayBuffer | null>(null);

const viewport = ref<InstanceType<typeof MeshViewport> | null>(null);

async function loadSource(): Promise<void> {
  const current = entry.value;
  if (current === undefined) return;
  loadError.value = null;
  try {
    buffer.value = await store.loadBytes(current);
  } catch (err) {
    loadError.value = err instanceof Error ? err.message : String(err);
  }
}

onMounted(() => {
  void loadSource();
  void loadHistory();
  // a direct link after a reload lands before the store has the mesh
  if (entry.value === undefined) void store.refresh();
});
// reload the bytes and history whenever the inspected mesh changes
watch(
  () => entry.value?.id,
  () => {
    void loadSource();
    void loadHistory();
  },
);

const componentTotal = ref(0);

function onLoaded(loaded: GeometryInfo): void {
  info.value = loaded;
  loadError.value = null;
  componentTotal.value = viewport.value?.componentCount() ?? 0;
}

function onError(message: string): void {
  loadError.value = message;
}

/** Click an issue: draw its geometry and tween the camera onto it. */
function onSelectIssue(issue: MeshIssue): void {
  viewport.value?.showIssue(issue);
  viewport.value?.focusIssue(issue.id);
}

function onToggleIssue(issueId: string, visible: boolean): void {
  viewport.value?.setIssueVisible(issueId, visible);
}

function onIsolate(event: Event): void {
  const value = Number((event.target as HTMLSelectElement).value);
  viewport.value?.setIsolatedComponent(value >= 0 ? value : null);
}

function onCancelJob(): void {
  const jobId = entry.value?.job?.id;
  if (jobId !== undefined) void store.cancelJob(jobId);
}

const history = ref<AnalysisSummary[]>([]);
const reportBusy = ref(false);

async function loadHistory(): Promise<void> {
  const current = entry.value;
  if (current === undefined) return;
  try {
    const { analyses } = await listAnalyses(current.id);
    history.value = analyses;
  } catch {
    history.value = [];
  }
}

const latestAnalysisId = computed(() => entry.value?.analysis?.analysis_id ?? '');

async function onDownloadJson(): Promise<void> {
  const current = entry.value;
  if (current === undefined || latestAnalysisId.value === '' || reportBusy.value) return;
  reportBusy.value = true;
  try {
    await downloadReport(
      `/api/v1/analyses/${latestAnalysisId.value}/report.json`,
      `${current.name}-analysis.json`,
    );
  } finally {
    reportBusy.value = false;
  }
}

async function onDownloadHtml(): Promise<void> {
  const current = entry.value;
  if (current === undefined || latestAnalysisId.value === '' || reportBusy.value) return;
  reportBusy.value = true;
  try {
    const record = await createHtmlReport(latestAnalysisId.value);
    await downloadReport(record.url, `${current.name}-report.html`);
  } finally {
    reportBusy.value = false;
  }
}

const sizeRows = computed(() => {
  const geometry = info.value;
  const current = entry.value;
  if (!geometry || !current) return [];
  const axes = ['X', 'Y', 'Z'] as const;
  return axes.map((axis, i) => ({
    axis,
    value: `${geometry.boundingBox.size[i]?.toFixed(2) ?? '-'} ${current.unit}`,
  }));
});

const engineStats = computed(() => entry.value?.analysis?.stats ?? null);
const engineIssues = computed(() => entry.value?.analysis?.issues ?? []);
const jobStatus = computed(() => entry.value?.job?.status ?? null);

function statsRow(label: string, value: string): { label: string; value: string } {
  return { label, value };
}

const engineRows = computed(() => {
  const stats = engineStats.value;
  const current = entry.value;
  if (!stats || !current) return [];
  const rows = [
    statsRow('Watertight', stats.isWatertight ? 'yes' : 'no'),
    statsRow('Winding consistent', stats.isWindingConsistent ? 'yes' : 'no'),
    statsRow('Bodies', String(stats.componentCount)),
    statsRow('Surface area', `${stats.surfaceArea.toFixed(2)} ${current.unit}²`),
  ];
  rows.push(
    statsRow(
      'Volume',
      stats.volume === null ? 'n/a (open mesh)' : `${stats.volume.toFixed(2)} ${current.unit}³`,
    ),
  );
  return rows;
});

function statusText(): string {
  switch (jobStatus.value) {
    case 'queued':
      return 'queued for analysis';
    case 'running':
      return 'analysis running';
    case 'succeeded':
      return 'analysis complete';
    case 'failed':
      return `analysis failed: ${entry.value?.job?.error ?? 'unknown error'}`;
    default:
      return 'no analysis yet';
  }
}
</script>

<template>
  <div v-if="!entry" class="flex h-full items-center justify-center">
    <div class="text-center">
      <p class="text-sm text-ink-muted">No mesh with that id is loaded.</p>
      <RouterLink to="/" class="text-sm text-accent underline">Back to workspace</RouterLink>
    </div>
  </div>

  <div v-else class="flex h-full flex-col">
    <!-- toolbar -->
    <div
      class="flex h-11 shrink-0 flex-wrap items-center gap-3 border-b border-surface-border bg-surface px-3 text-xs"
    >
      <div class="seg" role="group" aria-label="Shading mode">
        <button
          v-for="m in (['solid', 'wireframe', 'xray', 'normals'] as const)"
          :key="m"
          class="seg-item"
          :aria-pressed="mode === m"
          @click="mode = m"
        >
          {{ m }}
        </button>
      </div>

      <div class="seg" role="group" aria-label="Overlays">
        <button
          class="seg-item"
          :aria-pressed="showGrid"
          title="Toggle the ground grid"
          @click="showGrid = !showGrid"
        >
          grid
        </button>
        <button
          class="seg-item"
          :aria-pressed="showAxes"
          title="Toggle the axis helper"
          @click="showAxes = !showAxes"
        >
          axes
        </button>
        <button
          class="seg-item"
          :aria-pressed="showBoundingBox"
          title="Toggle the bounding box"
          @click="showBoundingBox = !showBoundingBox"
        >
          bbox
        </button>
      </div>

      <div class="seg" role="group" aria-label="Projection">
        <button
          v-for="p in (['perspective', 'orthographic'] as const)"
          :key="p"
          class="seg-item"
          :aria-pressed="projection === p"
          @click="projection = p"
        >
          {{ p === 'perspective' ? 'persp' : 'ortho' }}
        </button>
      </div>

      <button class="btn btn-ghost text-xs" @click="viewport?.resetCamera()">Reset camera</button>

      <select
        v-if="componentTotal > 1"
        class="input w-auto py-0.5 text-xs"
        aria-label="Isolate connected body"
        @change="onIsolate"
      >
        <option :value="-1">all bodies</option>
        <option v-for="i in componentTotal" :key="i" :value="i - 1">body {{ i }}</option>
      </select>

      <button
        class="btn btn-ghost ml-auto text-xs"
        :aria-expanded="panelOpen"
        @click="panelOpen = !panelOpen"
      >
        {{ panelOpen ? 'Hide panel' : 'Show panel' }}
      </button>
    </div>

    <div class="flex min-h-0 flex-1">
      <!-- viewport: the star of the show -->
      <div class="relative min-h-0 flex-[7]">
        <MeshViewport
          ref="viewport"
          :buffer="buffer"
          :format="entry.format"
          :mode="mode"
          :projection="projection"
          :show-grid="showGrid"
          :show-axes="showAxes"
          :show-bounding-box="showBoundingBox"
          @loaded="onLoaded"
          @error="onError"
        />
        <p
          v-if="loadError !== null"
          class="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 rounded-md border border-error/40 bg-canvas/90 px-4 py-2 text-sm text-error"
          role="alert"
        >
          Could not load mesh: {{ loadError }}
        </p>
      </div>

      <!-- inspector panel -->
      <aside
        v-if="panelOpen"
        class="flex w-80 shrink-0 flex-col overflow-y-auto border-l border-surface-border bg-surface text-sm"
      >
        <section class="border-b border-surface-border/60 px-4 py-3">
          <h2 class="section-title">Engine statistics</h2>
          <template v-if="engineStats !== null">
            <dl class="mt-2">
              <div v-for="row in engineRows" :key="row.label" class="stat-row">
                <dt>{{ row.label }}</dt>
                <dd>{{ row.value }}</dd>
              </div>
            </dl>
            <p class="mt-3 text-xs text-ink-muted">
              <span v-if="engineIssues.length > 0" class="text-warning">
                {{ engineIssues.length }} diagnostic issue{{ engineIssues.length === 1 ? '' : 's' }}
                found
              </span>
              <span v-else class="text-info">No issues found.</span>
              Click an issue below to see it in the viewer.
            </p>
            <p class="mt-1 font-mono text-2xs text-ink-faint">
              engine {{ entry.analysis?.engine_version }} ·
              {{ entry.analysis?.duration_ms ?? '-' }} ms
            </p>
          </template>
          <p v-else class="mt-2 text-xs text-ink-muted">
            {{ statusText() }}
            <span v-if="jobStatus === 'running'">…</span>
          </p>
        </section>

        <section v-if="engineIssues.length > 0" class="border-b border-surface-border/60 px-4 py-3">
          <h2 class="section-title">Diagnostics</h2>
          <div class="mt-2">
            <DiagnosticsPanel
              :issues="engineIssues"
              @select="onSelectIssue"
              @toggle="onToggleIssue"
            />
          </div>
        </section>

        <section v-if="info !== null" class="border-b border-surface-border/60 px-4 py-3">
          <h2 class="section-title">Mesh statistics</h2>
          <dl class="mt-2">
            <div class="stat-row">
              <dt>Vertices</dt>
              <dd>{{ info.vertexCount.toLocaleString() }}</dd>
            </div>
            <div class="stat-row">
              <dt>Faces</dt>
              <dd>{{ info.faceCount.toLocaleString() }}</dd>
            </div>
            <div v-for="row in sizeRows" :key="row.axis" class="stat-row">
              <dt>Size {{ row.axis }}</dt>
              <dd>{{ row.value }}</dd>
            </div>
          </dl>
        </section>

        <section class="border-b border-surface-border/60 px-4 py-3">
          <h2 class="section-title">File</h2>
          <dl class="mt-2">
            <div class="stat-row">
              <dt>Name</dt>
              <dd class="truncate font-sans" :title="entry.name">{{ entry.name }}</dd>
            </div>
            <div class="stat-row">
              <dt>Format</dt>
              <dd>{{ entry.format.toUpperCase() }}</dd>
            </div>
            <div class="stat-row">
              <dt>Size</dt>
              <dd>{{ formatBytes(entry.sizeBytes) }}</dd>
            </div>
            <div class="stat-row">
              <dt>Units</dt>
              <dd>{{ entry.unit }}</dd>
            </div>
          </dl>
        </section>

        <section v-if="latestAnalysisId !== ''" class="border-b border-surface-border/60 px-4 py-3">
          <h2 class="section-title">Reports</h2>
          <div class="mt-2 flex gap-2">
            <button class="btn btn-ghost text-xs" :disabled="reportBusy" @click="onDownloadJson">
              JSON report
            </button>
            <button class="btn btn-ghost text-xs" :disabled="reportBusy" @click="onDownloadHtml">
              HTML report
            </button>
          </div>
        </section>

        <section v-if="history.length > 0" class="px-4 py-3">
          <h2 class="section-title">Inspection history</h2>
          <ul class="mt-2 flex flex-col gap-1.5">
            <li
              v-for="item in history"
              :key="item.id"
              class="flex items-baseline justify-between gap-2 text-xs"
            >
              <span class="font-mono text-ink-faint">
                {{ new Date(item.finished_at).toLocaleString() }}
              </span>
              <span class="font-mono text-ink-muted">
                {{ item.issue_count >= 0 ? `${item.issue_count} issues` : 'issues n/a' }} ·
                {{ item.duration_ms }} ms
              </span>
            </li>
          </ul>
        </section>
      </aside>
    </div>

    <!-- status bar -->
    <footer
      class="flex h-9 shrink-0 items-center gap-4 border-t border-surface-border bg-surface px-3 font-mono text-2xs text-ink-faint"
    >
      <span>{{ entry.name }}</span>
      <span v-if="info">faces {{ info.faceCount.toLocaleString() }}</span>
      <span>units {{ entry.unit }}</span>
      <span class="ml-auto flex items-center gap-3">
        <button
          v-if="jobStatus === 'queued' || jobStatus === 'running'"
          class="btn btn-danger-ghost text-2xs"
          @click="onCancelJob"
        >
          Cancel analysis
        </button>
        <span :class="jobStatus === 'failed' ? 'text-error' : ''">{{ statusText() }}</span>
      </span>
    </footer>
  </div>
</template>
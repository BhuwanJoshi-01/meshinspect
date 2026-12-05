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
      class="flex flex-wrap items-center gap-2 border-b border-surface-border bg-surface-raised px-3 py-2 text-xs"
    >
      <div class="flex items-center gap-1" role="group" aria-label="Shading mode">
        <button
          v-for="m in (['solid', 'wireframe', 'xray', 'normals'] as const)"
          :key="m"
          class="rounded px-2 py-1 capitalize"
          :class="mode === m ? 'bg-accent/15 text-accent' : 'text-ink-muted hover:text-ink'"
          :aria-pressed="mode === m"
          @click="mode = m"
        >
          {{ m }}
        </button>
      </div>
      <span class="text-surface-border">|</span>
      <label class="flex items-center gap-1 text-ink-muted">
        <input v-model="showGrid" type="checkbox" class="accent-accent" /> grid
      </label>
      <label class="flex items-center gap-1 text-ink-muted">
        <input v-model="showAxes" type="checkbox" class="accent-accent" /> axes
      </label>
      <label class="flex items-center gap-1 text-ink-muted">
        <input v-model="showBoundingBox" type="checkbox" class="accent-accent" /> bounding box
      </label>
      <span class="text-surface-border">|</span>
      <button
        class="rounded px-2 py-1"
        :class="
          projection === 'orthographic' ? 'bg-accent/15 text-accent' : 'text-ink-muted hover:text-ink'
        "
        :aria-pressed="projection === 'orthographic'"
        @click="projection = projection === 'perspective' ? 'orthographic' : 'perspective'"
      >
        {{ projection }}
      </button>
      <button
        class="rounded px-2 py-1 text-ink-muted hover:text-ink"
        @click="viewport?.resetCamera()"
      >
        reset camera
      </button>
      <select
        v-if="componentTotal > 1"
        class="rounded border border-surface-border bg-surface px-1 py-0.5 text-xs"
        aria-label="Isolate connected body"
        @change="onIsolate"
      >
        <option :value="-1">all bodies</option>
        <option v-for="i in componentTotal" :key="i" :value="i - 1">body {{ i }}</option>
      </select>
      <button
        class="ml-auto rounded px-2 py-1 text-ink-muted hover:text-ink"
        :aria-expanded="panelOpen"
        @click="panelOpen = !panelOpen"
      >
        {{ panelOpen ? 'hide panel ›' : '‹ show panel' }}
      </button>
    </div>

    <div class="flex min-h-0 flex-1">
      <!-- viewport: ~70% of the workspace -->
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
          class="absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 rounded bg-error/15 px-4 py-2 text-sm text-error"
          role="alert"
        >
          Could not load mesh: {{ loadError }}
        </p>
      </div>

      <!-- right panel -->
      <aside
        v-if="panelOpen"
        class="flex w-80 shrink-0 flex-col gap-4 overflow-y-auto border-l border-surface-border bg-surface-raised p-4 text-sm"
      >
        <section v-if="engineStats !== null">
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">
            Engine statistics
          </h2>
          <dl class="mt-2 grid grid-cols-2 gap-y-1.5">
            <template v-for="row in engineRows" :key="row.label">
              <dt class="text-ink-muted">{{ row.label }}</dt>
              <dd class="text-right font-mono text-xs">{{ row.value }}</dd>
            </template>
          </dl>
          <div class="mt-3">
            <h3 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">
              Diagnostics
            </h3>
            <p class="mb-2 mt-1 text-xs text-ink-muted">
              Click an issue to highlight its geometry; uncheck to hide the highlight.
            </p>
            <DiagnosticsPanel
              v-if="engineIssues.length > 0"
              :issues="engineIssues"
              @select="onSelectIssue"
              @toggle="onToggleIssue"
            />
            <p v-else class="text-xs text-info">
              No issues found by the topology and complexity analyzers.
            </p>
          </div>
          <p class="mt-1 text-[11px] text-ink-muted/70">
            engine {{ entry.analysis?.engine_version }} in
            {{ entry.analysis?.duration_ms ?? '-' }} ms
          </p>
        </section>
        <section v-else>
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">
            Engine statistics
          </h2>
          <p class="mt-2 text-xs text-ink-muted">
            {{ statusText() }}
            <span v-if="jobStatus === 'running'">…</span>
          </p>
        </section>

        <section>
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">Mesh statistics</h2>
          <dl v-if="info" class="mt-2 grid grid-cols-2 gap-y-1.5">
            <dt class="text-ink-muted">Vertices</dt>
            <dd class="text-right font-mono text-xs">{{ info.vertexCount.toLocaleString() }}</dd>
            <dt class="text-ink-muted">Faces</dt>
            <dd class="text-right font-mono text-xs">{{ info.faceCount.toLocaleString() }}</dd>
            <template v-for="row in sizeRows" :key="row.axis">
              <dt class="text-ink-muted">Size {{ row.axis }}</dt>
              <dd class="text-right font-mono text-xs">{{ row.value }}</dd>
            </template>
          </dl>
          <p v-else class="mt-2 text-xs text-ink-muted">
            {{ loadError !== null ? 'Load failed.' : 'Loading geometry…' }}
          </p>
        </section>

        <section>
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">File</h2>
          <dl class="mt-2 grid grid-cols-2 gap-y-1.5">
            <dt class="text-ink-muted">Name</dt>
            <dd class="truncate text-right font-mono text-xs" :title="entry.name">
              {{ entry.name }}
            </dd>
            <dt class="text-ink-muted">Format</dt>
            <dd class="text-right uppercase">{{ entry.format }}</dd>
            <dt class="text-ink-muted">Size</dt>
            <dd class="text-right">{{ formatBytes(entry.sizeBytes) }}</dd>
            <dt class="text-ink-muted">Units</dt>
            <dd class="text-right">{{ entry.unit }}</dd>
          </dl>
        </section>

        <section v-if="latestAnalysisId !== ''">
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">Reports</h2>
          <div class="mt-2 flex gap-2">
            <button
              class="rounded border border-surface-border px-2 py-1 text-xs hover:border-accent hover:text-accent disabled:opacity-50"
              :disabled="reportBusy"
              @click="onDownloadJson"
            >
              JSON report
            </button>
            <button
              class="rounded border border-surface-border px-2 py-1 text-xs hover:border-accent hover:text-accent disabled:opacity-50"
              :disabled="reportBusy"
              @click="onDownloadHtml"
            >
              HTML report
            </button>
          </div>
        </section>

        <section v-if="history.length > 0">
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">
            Inspection history
          </h2>
          <ul class="mt-2 flex flex-col gap-1">
            <li v-for="item in history" :key="item.id" class="flex justify-between gap-2 text-xs">
              <span class="text-ink-muted">{{ new Date(item.finished_at).toLocaleString() }}</span>
              <span class="font-mono">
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
      class="flex items-center gap-4 border-t border-surface-border bg-surface-raised px-3 py-1.5 text-xs text-ink-muted"
    >
      <span class="font-mono">{{ entry.name }}</span>
      <span v-if="info">Faces: {{ info.faceCount.toLocaleString() }}</span>
      <span>Units: {{ entry.unit }}</span>
      <button
        v-if="jobStatus === 'queued' || jobStatus === 'running'"
        class="rounded border border-surface-border px-2 py-0.5 text-ink-muted hover:border-error hover:text-error"
        @click="onCancelJob"
      >
        cancel analysis
      </button>
      <span class="ml-auto">{{ statusText() }}</span>
    </footer>
  </div>
</template>
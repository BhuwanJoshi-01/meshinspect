<script setup lang="ts">
import type { Unit } from '@meshinspect/shared-types';
import { onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { type ComparisonRecord, createComparison, getComparison } from '../../services/api.ts';
import { useAuthStore } from '../../stores/auth.ts';
import { formatBytes, type MeshEntry, useMeshStore } from '../../stores/meshes.ts';
import AuthView from '../auth/AuthView.vue';
import UploadDropzone from './UploadDropzone.vue';

const auth = useAuthStore();
const store = useMeshStore();
const router = useRouter();

const unit = ref<Unit>('mm');
const errors = ref<string[]>([]);

const selectedProject = ref('');
const newProjectName = ref('');
const compareA = ref('');
const compareB = ref('');
const comparison = ref<ComparisonRecord | null>(null);
const compareBusy = ref(false);

onMounted(() => {
  void auth.restore();
});

// restore() resolves asynchronously; load the lists once the session is back.
watch(
  () => auth.authenticated,
  (authed) => {
    if (authed) {
      void store.refresh();
      void store.refreshProjects();
    }
  },
);

watch(
  () => store.projects,
  (projects) => {
    if (selectedProject.value !== '' || projects.length === 0) return;
    const fallback = projects.find((project) => project.is_default) ?? projects[0];
    selectedProject.value = fallback?.id ?? '';
  },
);

function onFiles(files: File[]): void {
  errors.value = [];
  for (const file of files) {
    void store.upload(file, unit.value, selectedProject.value).then((entry) => {
      if (entry === null && store.error !== null) errors.value.push(store.error);
    });
  }
}

async function onNewProject(): Promise<void> {
  const name = newProjectName.value.trim();
  if (name === '') return;
  const project = await store.addProject(name);
  if (project !== null) {
    selectedProject.value = project.id;
    newProjectName.value = '';
  }
}

function open(id: string): void {
  router.push({ name: 'inspection', params: { id } });
}

function statusLabel(entry: MeshEntry): string {
  if (entry.job === null) return 'not queued';
  switch (entry.job.status) {
    case 'queued':
      return 'queued';
    case 'running':
      return 'analyzing';
    case 'succeeded': {
      const count = entry.analysis?.issues?.length ?? 0;
      return count > 0 ? `${count} issue${count === 1 ? '' : 's'}` : 'clean';
    }
    case 'failed':
      return 'failed';
    default:
      return entry.job.status;
  }
}

function statusDotClass(entry: MeshEntry): string {
  if (entry.job?.status === 'failed') return 'bg-error';
  if (entry.job?.status === 'running') return 'bg-accent animate-pulse';
  if (entry.job?.status === 'queued') return 'bg-ink-faint';
  if (entry.job?.status === 'succeeded' && (entry.analysis?.issues?.length ?? 0) > 0) {
    return 'bg-warning';
  }
  if (entry.job?.status === 'succeeded') return 'bg-info';
  return 'bg-ink-faint';
}

function isTerminal(status: ComparisonRecord['status']): boolean {
  return status === 'succeeded' || status === 'failed' || status === 'cancelled';
}

async function onCompare(): Promise<void> {
  if (
    compareBusy.value ||
    compareA.value === '' ||
    compareB.value === '' ||
    compareA.value === compareB.value
  ) {
    return;
  }
  compareBusy.value = true;
  comparison.value = null;
  try {
    let current = await createComparison(compareA.value, compareB.value);
    comparison.value = current;
    for (let i = 0; i < 60 && !isTerminal(current.status); i += 1) {
      await new Promise((resolve) => setTimeout(resolve, 500));
      current = await getComparison(current.id);
      comparison.value = current;
    }
  } catch (err) {
    store.error = err instanceof Error ? err.message : String(err);
  } finally {
    compareBusy.value = false;
  }
}

const comparisonName = (id: string): string =>
  store.meshes.find((mesh) => mesh.id === id)?.name ?? id.slice(0, 8);

const deviationRows = (): { label: string; value: string }[] => {
  const deviation = comparison.value?.result?.deviation;
  if (deviation === null || deviation === undefined) return [];
  const fmt = (n: number): string => n.toFixed(3);
  return [
    { label: 'mean a→b', value: `${fmt(deviation.a_to_b.mean)} ${unit.value}` },
    { label: 'max a→b', value: `${fmt(deviation.a_to_b.max)} ${unit.value}` },
    { label: 'mean b→a', value: `${fmt(deviation.b_to_a.mean)} ${unit.value}` },
    { label: 'max b→a', value: `${fmt(deviation.b_to_a.max)} ${unit.value}` },
  ];
};
</script>

<template>
  <div v-if="!auth.authenticated" class="h-full overflow-y-auto">
    <div v-if="auth.checking" class="flex h-full items-center justify-center text-sm text-ink-muted">
      Checking session…
    </div>
    <AuthView v-else />
  </div>

  <div v-else class="mx-auto flex h-full max-w-5xl flex-col gap-5 overflow-y-auto p-6">
    <section class="flex items-end justify-between gap-4">
      <div>
        <h1 class="text-xl font-semibold tracking-tight">Workspace</h1>
        <p class="mt-1 text-sm text-ink-muted">
          Upload a mesh and its analysis runs on the engine automatically.
        </p>
      </div>
      <button class="btn btn-ghost" @click="store.refresh()">
        <svg
          class="h-3.5 w-3.5"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          aria-hidden="true"
        >
          <path d="M20 11a8 8 0 1 0-2.3 6.3" />
          <path d="M20 5v6h-6" />
        </svg>
        Refresh
      </button>
    </section>

    <section class="panel p-4">
      <div class="flex flex-wrap items-center gap-x-4 gap-y-3">
        <div class="flex items-center gap-2">
          <label class="text-xs text-ink-muted" for="project-select">Project</label>
          <select
            id="project-select"
            v-model="selectedProject"
            class="input w-auto py-1 text-xs"
          >
            <option v-for="project in store.projects" :key="project.id" :value="project.id">
              {{ project.name }}{{ project.is_default ? ' (default)' : '' }}
            </option>
          </select>
        </div>
        <div class="flex items-center gap-2">
          <label class="text-xs text-ink-muted" for="unit-select">Units</label>
          <select id="unit-select" v-model="unit" class="input w-auto py-1 text-xs">
            <option value="mm">millimetres (mm)</option>
            <option value="cm">centimetres (cm)</option>
            <option value="m">metres (m)</option>
            <option value="in">inches (in)</option>
          </select>
        </div>
        <div class="flex items-center gap-2">
          <input
            v-model="newProjectName"
            type="text"
            placeholder="new project name"
            class="input w-44 py-1 text-xs"
            @keydown.enter="onNewProject"
          />
          <button class="btn btn-ghost text-xs" @click="onNewProject">Add project</button>
        </div>
      </div>
      <p class="mt-2 text-xs text-ink-faint">
        STL files carry no units, so MeshInspect never guesses. Pick the unit your model is in.
      </p>

      <div class="mt-4">
        <UploadDropzone @files="onFiles" />
      </div>

      <ul v-if="errors.length > 0" class="mt-3 flex flex-col gap-1 text-sm text-error" role="alert">
        <li v-for="error in errors" :key="error">{{ error }}</li>
        <li>
          <button class="text-xs text-ink-muted underline" @click="errors = []">dismiss</button>
        </li>
      </ul>
      <p v-if="store.error !== null" class="mt-3 text-sm text-error" role="alert">
        {{ store.error }}
      </p>
    </section>

    <section v-if="store.meshes.length > 0" class="panel overflow-hidden">
      <div class="flex items-center justify-between border-b border-surface-border px-3 py-2.5">
        <h2 class="text-sm font-semibold">Your meshes</h2>
        <span class="font-mono text-xs text-ink-faint">{{ store.meshes.length }} total</span>
      </div>
      <table class="w-full">
        <thead>
          <tr class="border-b border-surface-border bg-canvas/60">
            <th class="table-h">File</th>
            <th class="table-h">Format</th>
            <th class="table-h">Size</th>
            <th class="table-h">Units</th>
            <th class="table-h">Analysis</th>
            <th class="table-h"><span class="sr-only">Actions</span></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="mesh in store.meshes"
            :key="mesh.id"
            class="row-sep transition-colors hover:bg-surface-raised/40"
          >
            <td class="table-cell font-mono text-xs">{{ mesh.name }}</td>
            <td class="table-cell text-xs text-ink-muted">{{ mesh.format.toUpperCase() }}</td>
            <td class="table-cell font-mono text-xs text-ink-muted">
              {{ formatBytes(mesh.sizeBytes) }}
            </td>
            <td class="table-cell text-xs text-ink-muted">{{ mesh.unit }}</td>
            <td class="table-cell">
              <span class="pill">
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="statusDotClass(mesh)"
                  aria-hidden="true"
                ></span>
                {{ statusLabel(mesh) }}
              </span>
            </td>
            <td class="table-cell text-right">
              <button class="btn btn-ghost text-xs" @click="open(mesh.id)">Inspect</button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <section v-if="store.meshes.length > 1" class="panel p-4">
      <h2 class="text-sm font-semibold">Compare two versions</h2>
      <p class="mt-1 text-xs text-ink-muted">
        Both meshes must belong to the same project and declare the same unit. Deviation is a
        sampled surface-distance approximation, not a corresponding-face measurement.
      </p>
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <select
          v-model="compareA"
          aria-label="first mesh"
          class="input w-auto py-1 text-xs"
        >
          <option value="">mesh a</option>
          <option v-for="mesh in store.meshes" :key="mesh.id" :value="mesh.id">
            {{ mesh.name }}
          </option>
        </select>
        <span class="text-xs text-ink-faint">vs</span>
        <select
          v-model="compareB"
          aria-label="second mesh"
          class="input w-auto py-1 text-xs"
        >
          <option value="">mesh b</option>
          <option v-for="mesh in store.meshes" :key="mesh.id" :value="mesh.id">
            {{ mesh.name }}
          </option>
        </select>
        <button class="btn btn-primary text-xs" :disabled="compareBusy" @click="onCompare">
          {{ compareBusy ? 'Comparing…' : 'Compare' }}
        </button>
      </div>

      <div
        v-if="comparison !== null"
        class="mt-4 rounded-md border border-surface-border bg-canvas p-3"
      >
        <p class="text-xs text-ink-muted">
          <span class="font-mono text-ink">{{ comparisonName(comparison.mesh_a) }}</span>
          vs
          <span class="font-mono text-ink">{{ comparisonName(comparison.mesh_b) }}</span>
          — {{ comparison.status }}
          <span v-if="comparison.error !== undefined" class="text-error">
            ({{ comparison.error }})</span
          >
        </p>

        <table v-if="comparison.result !== undefined" class="mt-3 w-full">
          <thead>
            <tr class="border-b border-surface-border/60">
              <th class="table-h px-0 py-1">Measure</th>
              <th class="table-h px-0 py-1">a</th>
              <th class="table-h px-0 py-1">b</th>
            </tr>
          </thead>
          <tbody>
            <tr class="row-sep">
              <td class="table-cell px-0 py-1 text-xs text-ink-muted">vertices</td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsA.vertexCount.toLocaleString() }}
              </td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsB.vertexCount.toLocaleString() }}
              </td>
            </tr>
            <tr class="row-sep">
              <td class="table-cell px-0 py-1 text-xs text-ink-muted">faces</td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsA.faceCount.toLocaleString() }}
              </td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsB.faceCount.toLocaleString() }}
              </td>
            </tr>
            <tr class="row-sep">
              <td class="table-cell px-0 py-1 text-xs text-ink-muted">surface area</td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsA.surfaceArea.toFixed(2) }}
              </td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsB.surfaceArea.toFixed(2) }}
              </td>
            </tr>
            <tr class="row-sep">
              <td class="table-cell px-0 py-1 text-xs text-ink-muted">volume</td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsA.volume?.toFixed(2) ?? 'n/a' }}
              </td>
              <td class="table-cell px-0 py-1 font-mono text-xs">
                {{ comparison.result.statsB.volume?.toFixed(2) ?? 'n/a' }}
              </td>
            </tr>
          </tbody>
        </table>

        <dl v-if="deviationRows().length > 0" class="mt-3 grid grid-cols-2 gap-x-6">
          <div v-for="row in deviationRows()" :key="row.label" class="stat-row">
            <dt>{{ row.label }}</dt>
            <dd>{{ row.value }}</dd>
          </div>
        </dl>
        <ul v-for="note in comparison.result?.notes ?? []" :key="note" class="mt-2 text-xs text-warning">
          {{ note }}
        </ul>
      </div>
    </section>
  </div>
</template>
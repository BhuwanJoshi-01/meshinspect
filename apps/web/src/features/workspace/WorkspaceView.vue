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

function statusClass(entry: MeshEntry): string {
  if (entry.job?.status === 'failed') return 'text-error';
  if (entry.job?.status === 'succeeded' && (entry.analysis?.issues?.length ?? 0) > 0) {
    return 'text-warning';
  }
  if (entry.job?.status === 'succeeded') return 'text-info';
  return 'text-ink-muted';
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

  <div v-else class="mx-auto flex h-full max-w-4xl flex-col gap-6 overflow-y-auto p-6">
    <section>
      <h1 class="text-xl font-semibold tracking-tight">Workspace</h1>
      <p class="mt-1 text-sm text-ink-muted">
        Signed in as {{ auth.user?.email }}. Upload a mesh and its analysis runs
        on the engine automatically.
      </p>
    </section>

    <section class="flex flex-col gap-3">
      <div class="flex flex-wrap items-center gap-3">
        <label class="text-sm text-ink-muted" for="project-select">Project:</label>
        <select
          id="project-select"
          v-model="selectedProject"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5 text-sm"
        >
          <option v-for="project in store.projects" :key="project.id" :value="project.id">
            {{ project.name }}{{ project.is_default ? ' (default)' : '' }}
          </option>
        </select>
        <input
          v-model="newProjectName"
          type="text"
          placeholder="new project name"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5 text-sm"
          @keydown.enter="onNewProject"
        />
        <button
          class="rounded border border-surface-border px-2 py-1.5 text-xs hover:border-accent hover:text-accent"
          @click="onNewProject"
        >
          add project
        </button>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <label class="text-sm text-ink-muted" for="unit-select">Model units:</label>
        <select
          id="unit-select"
          v-model="unit"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5 text-sm"
        >
          <option value="mm">millimetres (mm)</option>
          <option value="cm">centimetres (cm)</option>
          <option value="m">metres (m)</option>
          <option value="in">inches (in)</option>
        </select>
        <p class="text-xs text-ink-muted">
          STL files carry no units, so MeshInspect never guesses. Pick the unit
          your model is in.
        </p>
      </div>
      <UploadDropzone @files="onFiles" />
      <ul v-if="errors.length > 0" class="text-sm text-error" role="alert">
        <li v-for="error in errors" :key="error">{{ error }}</li>
        <button class="text-xs text-ink-muted underline" @click="errors = []">dismiss</button>
      </ul>
      <p v-if="store.error !== null" class="text-sm text-error" role="alert">{{ store.error }}</p>
    </section>

    <section v-if="store.meshes.length > 0" class="flex flex-col gap-2">
      <h2 class="text-sm font-medium text-ink-muted">Your meshes</h2>
      <table class="w-full text-left text-sm">
        <thead class="text-xs uppercase text-ink-muted">
          <tr class="border-b border-surface-border">
            <th class="py-2 pr-4 font-medium">File</th>
            <th class="py-2 pr-4 font-medium">Format</th>
            <th class="py-2 pr-4 font-medium">Size</th>
            <th class="py-2 pr-4 font-medium">Units</th>
            <th class="py-2 pr-4 font-medium">Analysis</th>
            <th class="py-2"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="mesh in store.meshes" :key="mesh.id" class="border-b border-surface-border/50">
            <td class="py-2 pr-4 font-mono text-xs">{{ mesh.name }}</td>
            <td class="py-2 pr-4 uppercase text-ink-muted">{{ mesh.format }}</td>
            <td class="py-2 pr-4 text-ink-muted">{{ formatBytes(mesh.sizeBytes) }}</td>
            <td class="py-2 pr-4 text-ink-muted">{{ mesh.unit }}</td>
            <td class="py-2 pr-4" :class="statusClass(mesh)">{{ statusLabel(mesh) }}</td>
            <td class="py-2 text-right">
              <button
                class="rounded border border-surface-border px-2 py-1 text-xs hover:border-accent hover:text-accent"
                @click="open(mesh.id)"
              >
                Inspect
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      <button class="self-start text-xs text-ink-muted underline" @click="store.refresh()">
        refresh list
      </button>
    </section>

    <section v-if="store.meshes.length > 1" class="flex flex-col gap-2">
      <h2 class="text-sm font-medium text-ink-muted">Compare two versions</h2>
      <div class="flex flex-wrap items-center gap-2">
        <select
          v-model="compareA"
          aria-label="first mesh"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5 text-sm"
        >
          <option value="">mesh A</option>
          <option v-for="mesh in store.meshes" :key="mesh.id" :value="mesh.id">
            {{ mesh.name }}
          </option>
        </select>
        <select
          v-model="compareB"
          aria-label="second mesh"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5 text-sm"
        >
          <option value="">mesh B</option>
          <option v-for="mesh in store.meshes" :key="mesh.id" :value="mesh.id">
            {{ mesh.name }}
          </option>
        </select>
        <button
          class="rounded bg-accent/15 px-3 py-1.5 text-xs font-medium text-accent disabled:opacity-50"
          :disabled="compareBusy"
          @click="onCompare"
        >
          {{ compareBusy ? 'comparing…' : 'compare' }}
        </button>
      </div>
      <p class="text-xs text-ink-muted">
        Both meshes must belong to the same project and declare the same unit.
        Deviation is a sampled surface-distance approximation, not a
        corresponding-face measurement.
      </p>

      <div v-if="comparison !== null" class="flex flex-col gap-2 rounded border border-surface-border/60 bg-surface p-3">
        <p class="text-xs text-ink-muted">
          {{ comparisonName(comparison.mesh_a) }} vs {{ comparisonName(comparison.mesh_b) }} -
          {{ comparison.status }}
          <span v-if="comparison.error !== undefined">: {{ comparison.error }}</span>
        </p>
        <table v-if="comparison.result !== undefined" class="w-full text-left text-xs">
          <thead class="uppercase text-ink-muted">
            <tr class="border-b border-surface-border/50">
              <th class="py-1 pr-3 font-medium">measure</th>
              <th class="py-1 pr-3 font-medium">a</th>
              <th class="py-1 pr-3 font-medium">b</th>
            </tr>
          </thead>
          <tbody>
            <tr class="border-b border-surface-border/30">
              <td class="py-1 pr-3 text-ink-muted">vertices</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsA.vertexCount }}</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsB.vertexCount }}</td>
            </tr>
            <tr class="border-b border-surface-border/30">
              <td class="py-1 pr-3 text-ink-muted">faces</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsA.faceCount }}</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsB.faceCount }}</td>
            </tr>
            <tr class="border-b border-surface-border/30">
              <td class="py-1 pr-3 text-ink-muted">surface area</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsA.surfaceArea.toFixed(2) }}</td>
              <td class="py-1 pr-3 font-mono">{{ comparison.result.statsB.surfaceArea.toFixed(2) }}</td>
            </tr>
            <tr class="border-b border-surface-border/30">
              <td class="py-1 pr-3 text-ink-muted">volume</td>
              <td class="py-1 pr-3 font-mono">
                {{ comparison.result.statsA.volume?.toFixed(2) ?? 'n/a' }}
              </td>
              <td class="py-1 pr-3 font-mono">
                {{ comparison.result.statsB.volume?.toFixed(2) ?? 'n/a' }}
              </td>
            </tr>
          </tbody>
        </table>
        <dl v-if="deviationRows().length > 0" class="grid grid-cols-2 gap-y-1 text-xs">
          <template v-for="row in deviationRows()" :key="row.label">
            <dt class="text-ink-muted">{{ row.label }}</dt>
            <dd class="text-right font-mono">{{ row.value }}</dd>
          </template>
        </dl>
        <ul v-for="note in comparison.result?.notes ?? []" :key="note" class="text-xs text-warning">
          {{ note }}
        </ul>
      </div>
    </section>
  </div>
</template>
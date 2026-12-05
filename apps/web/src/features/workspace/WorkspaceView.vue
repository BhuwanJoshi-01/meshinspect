<script setup lang="ts">
import type { Unit } from '@meshinspect/shared-types';
import { onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '../../stores/auth.ts';
import { formatBytes, type MeshEntry, useMeshStore } from '../../stores/meshes.ts';
import AuthView from '../auth/AuthView.vue';
import UploadDropzone from './UploadDropzone.vue';

const auth = useAuthStore();
const store = useMeshStore();
const router = useRouter();

const unit = ref<Unit>('mm');
const errors = ref<string[]>([]);

onMounted(() => {
  void auth.restore();
});

// restore() resolves asynchronously; load the list once the session is back.
watch(
  () => auth.authenticated,
  (authed) => {
    if (authed) void store.refresh();
  },
);

function onFiles(files: File[]): void {
  errors.value = [];
  for (const file of files) {
    void store.upload(file, unit.value).then((entry) => {
      if (entry === null && store.error !== null) errors.value.push(store.error);
    });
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
  </div>
</template>
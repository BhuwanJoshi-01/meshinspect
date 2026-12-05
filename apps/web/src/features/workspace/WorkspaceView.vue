<script setup lang="ts">
import type { Unit } from '@meshinspect/shared-types';
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { formatBytes, useMeshStore } from '../../stores/meshes.ts';
import UploadDropzone from './UploadDropzone.vue';

const store = useMeshStore();
const router = useRouter();

const unit = ref<Unit>('mm');
const errors = ref<string[]>([]);

function onFiles(files: File[]): void {
  for (const file of files) {
    const result = store.add(file, unit.value);
    if ('error' in result) errors.value.push(result.error);
  }
}

function open(id: string): void {
  router.push({ name: 'inspection', params: { id } });
}
</script>

<template>
  <div class="mx-auto flex h-full max-w-4xl flex-col gap-6 overflow-y-auto p-6">
    <section>
      <h1 class="text-xl font-semibold tracking-tight">Workspace</h1>
      <p class="mt-1 text-sm text-ink-muted">
        Upload mesh files to inspect them. Files stay in your browser for now;
        accounts and projects arrive with milestone 5.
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
        <button class="text-xs text-ink-muted underline" @click="errors = []">
          dismiss
        </button>
      </ul>
    </section>

    <section v-if="store.meshes.length > 0" class="flex flex-col gap-2">
      <h2 class="text-sm font-medium text-ink-muted">Uploaded meshes</h2>
      <table class="w-full text-left text-sm">
        <thead class="text-xs uppercase text-ink-muted">
          <tr class="border-b border-surface-border">
            <th class="py-2 pr-4 font-medium">File</th>
            <th class="py-2 pr-4 font-medium">Format</th>
            <th class="py-2 pr-4 font-medium">Size</th>
            <th class="py-2 pr-4 font-medium">Units</th>
            <th class="py-2 font-medium">Added</th>
            <th class="py-2"></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="mesh in store.meshes"
            :key="mesh.id"
            class="border-b border-surface-border/50"
          >
            <td class="py-2 pr-4 font-mono text-xs">{{ mesh.name }}</td>
            <td class="py-2 pr-4 uppercase text-ink-muted">{{ mesh.format }}</td>
            <td class="py-2 pr-4 text-ink-muted">{{ formatBytes(mesh.sizeBytes) }}</td>
            <td class="py-2 pr-4 text-ink-muted">{{ mesh.unit }}</td>
            <td class="py-2 text-ink-muted">
              {{ new Date(mesh.addedAt).toLocaleTimeString() }}
            </td>
            <td class="py-2 text-right">
              <button
                class="rounded border border-surface-border px-2 py-1 text-xs hover:border-accent hover:text-accent"
                @click="open(mesh.id)"
              >
                Inspect
              </button>
              <button
                class="ml-2 rounded border border-surface-border px-2 py-1 text-xs text-ink-muted hover:border-error hover:text-error"
                @click="store.remove(mesh.id)"
              >
                Remove
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>
  </div>
</template>
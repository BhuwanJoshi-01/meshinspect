<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRoute } from 'vue-router';
import { formatBytes, useMeshStore } from '../../stores/meshes.ts';
import type { GeometryInfo, Projection, ViewMode } from '../mesh-viewer/MeshViewer.ts';
import MeshViewport from '../mesh-viewer/MeshViewport.vue';

const route = useRoute();
const store = useMeshStore();

const mesh = computed(() => store.get(route.params.id as string | undefined));

const mode = ref<ViewMode>('solid');
const projection = ref<Projection>('perspective');
const showGrid = ref(true);
const showAxes = ref(false);
const showBoundingBox = ref(false);
const panelOpen = ref(true);
const info = ref<GeometryInfo | null>(null);
const loadError = ref<string | null>(null);

const viewport = ref<InstanceType<typeof MeshViewport> | null>(null);

function onLoaded(loaded: GeometryInfo): void {
  info.value = loaded;
  loadError.value = null;
}

function onError(message: string): void {
  loadError.value = message;
}

const sizeRows = computed(() => {
  const geometry = info.value;
  const m = mesh.value;
  if (!geometry || !m) return [];
  const axes = ['X', 'Y', 'Z'] as const;
  return axes.map((axis, i) => ({
    axis,
    value: `${geometry.boundingBox.size[i]?.toFixed(2) ?? '-'} ${m.unit}`,
  }));
});
</script>

<template>
  <div v-if="!mesh" class="flex h-full items-center justify-center">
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
          v-for="m in (['solid', 'wireframe', 'xray'] as const)"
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
      <button class="rounded px-2 py-1 text-ink-muted hover:text-ink" @click="viewport?.resetCamera()">
        reset camera
      </button>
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
          :file="mesh.file"
          :format="mesh.format"
          :mode="mode"
          :projection="projection"
          :show-grid="showGrid"
          :show-axes="showAxes"
          :show-bounding-box="showBoundingBox"
          @loaded="onLoaded"
          @error="onError"
        />
        <p
          v-if="loadError"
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
        <section>
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">
            Mesh statistics
          </h2>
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
            {{ loadError ? 'Load failed.' : 'Loading geometry…' }}
          </p>
          <p class="mt-2 text-[11px] leading-snug text-ink-muted/70">
            Counts are as stored in the file. The analysis engine reports
            deduplicated statistics once it runs (milestone 2).
          </p>
        </section>

        <section>
          <h2 class="text-xs font-semibold uppercase tracking-wide text-ink-muted">File</h2>
          <dl class="mt-2 grid grid-cols-2 gap-y-1.5">
            <dt class="text-ink-muted">Name</dt>
            <dd class="truncate text-right font-mono text-xs" :title="mesh.name">
              {{ mesh.name }}
            </dd>
            <dt class="text-ink-muted">Format</dt>
            <dd class="text-right uppercase">{{ mesh.format }}</dd>
            <dt class="text-ink-muted">Size</dt>
            <dd class="text-right">{{ formatBytes(mesh.sizeBytes) }}</dd>
            <dt class="text-ink-muted">Units</dt>
            <dd class="text-right">{{ mesh.unit }}</dd>
          </dl>
        </section>
      </aside>
    </div>

    <!-- status bar -->
    <footer
      class="flex items-center gap-4 border-t border-surface-border bg-surface-raised px-3 py-1.5 text-xs text-ink-muted"
    >
      <span class="font-mono">{{ mesh.name }}</span>
      <span v-if="info">Faces: {{ info.faceCount.toLocaleString() }}</span>
      <span>Units: {{ mesh.unit }}</span>
      <span class="ml-auto">diagnostics arrive with milestone 2</span>
    </footer>
  </div>
</template>
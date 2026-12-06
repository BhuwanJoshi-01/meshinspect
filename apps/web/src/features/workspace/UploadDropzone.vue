<script setup lang="ts">
import { ref } from 'vue';

const emit = defineEmits<{ files: [File[]] }>();

const dragging = ref(false);
const input = ref<HTMLInputElement | null>(null);

function onDrop(event: DragEvent): void {
  dragging.value = false;
  const files = Array.from(event.dataTransfer?.files ?? []);
  if (files.length > 0) emit('files', files);
}

function onPick(event: Event): void {
  const files = Array.from((event.target as HTMLInputElement).files ?? []);
  if (files.length > 0) emit('files', files);
  // allow picking the same file twice in a row
  (event.target as HTMLInputElement).value = '';
}
</script>

<template>
  <div
    class="flex cursor-pointer flex-col items-center justify-center gap-3 rounded-lg border border-dashed px-6 py-10 text-center transition-colors"
    :class="
      dragging
        ? 'border-accent bg-accent/5'
        : 'border-surface-border-strong bg-canvas hover:border-ink-faint'
    "
    @dragover.prevent="dragging = true"
    @dragleave="dragging = false"
    @drop.prevent="onDrop"
    @click="input?.click()"
    role="button"
    tabindex="0"
    @keydown.enter="input?.click()"
  >
    <svg
      class="h-8 w-8"
      :class="dragging ? 'text-accent' : 'text-ink-faint'"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M12 16V4m0 0 4 4m-4-4-4 4" />
      <path d="M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3" />
    </svg>
    <div>
      <p class="text-sm font-medium text-ink">Drop a mesh file here</p>
      <p class="mt-1 text-xs text-ink-muted">or click to browse</p>
    </div>
    <p class="font-mono text-2xs text-ink-faint">.stl .obj .ply</p>
    <input
      ref="input"
      type="file"
      accept=".stl,.obj,.ply"
      multiple
      class="hidden"
      aria-label="Choose mesh files"
      @change="onPick"
    />
  </div>
</template>
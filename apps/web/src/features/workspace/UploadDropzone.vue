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
    class="flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-surface-border px-6 py-10 text-center transition-colors"
    :class="dragging ? 'border-accent bg-accent/5' : 'bg-surface-raised'"
    @dragover.prevent="dragging = true"
    @dragleave="dragging = false"
    @drop.prevent="onDrop"
    @click="input?.click()"
    role="button"
    tabindex="0"
    @keydown.enter="input?.click()"
  >
    <p class="text-sm font-medium">Drag &amp; drop mesh files here</p>
    <p class="text-xs text-ink-muted">or click to browse - STL, OBJ and PLY supported</p>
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
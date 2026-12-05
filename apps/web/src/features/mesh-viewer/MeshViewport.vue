<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { MeshFormat } from '../../stores/meshes.ts';
import { type GeometryInfo, MeshViewer, type Projection, type ViewMode } from './MeshViewer.ts';

const props = defineProps<{
  file: File;
  format: MeshFormat;
  mode: ViewMode;
  projection: Projection;
  showGrid: boolean;
  showAxes: boolean;
  showBoundingBox: boolean;
}>();

const emit = defineEmits<{
  loaded: [info: GeometryInfo];
  error: [message: string];
}>();

const container = ref<HTMLElement | null>(null);
let viewer: MeshViewer | null = null;

/** Lets the parent frame the whole model (toolbar "reset camera"). */
function resetCamera(): void {
  viewer?.fitCamera();
}

defineExpose({ resetCamera });

async function load(): Promise<void> {
  if (!container.value) return;
  try {
    if (!viewer) viewer = new MeshViewer(container.value);
    const buffer = await props.file.arrayBuffer();
    const info = viewer.load(buffer, props.format);
    emit('loaded', info);
  } catch (err) {
    emit('error', err instanceof Error ? err.message : String(err));
  }
}

onMounted(load);
onBeforeUnmount(() => {
  viewer?.dispose();
  viewer = null;
});

watch(() => props.file, load);
watch(
  () => props.mode,
  (mode) => viewer?.setMode(mode),
);
watch(
  () => props.projection,
  (projection) => viewer?.setProjection(projection),
);
watch(
  () => props.showGrid,
  (show) => viewer?.setShowGrid(show),
);
watch(
  () => props.showAxes,
  (show) => viewer?.setShowAxes(show),
);
watch(
  () => props.showBoundingBox,
  (show) => viewer?.setShowBoundingBox(show),
);
</script>

<template>
  <div ref="container" class="h-full w-full" aria-label="3D viewport" />
</template>
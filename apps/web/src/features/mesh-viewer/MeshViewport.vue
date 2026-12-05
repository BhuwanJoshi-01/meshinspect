<script setup lang="ts">
import type { MeshIssue } from '@meshinspect/shared-types';
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import type { MeshFormat } from '../../stores/meshes.ts';
import { type GeometryInfo, MeshViewer, type Projection, type ViewMode } from './MeshViewer.ts';

const props = defineProps<{
  buffer: ArrayBuffer | null;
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

function load(): void {
  if (!container.value || props.buffer === null) return;
  try {
    if (!viewer) viewer = new MeshViewer(container.value);
    const info = viewer.load(props.buffer, props.format);
    emit('loaded', info);
  } catch (err) {
    emit('error', err instanceof Error ? err.message : String(err));
  }
}

/** Lets the parent frame the whole model (toolbar "reset camera"). */
function resetCamera(): void {
  viewer?.fitCamera();
}

function showIssue(issue: MeshIssue): void {
  viewer?.showIssue(issue);
}

function setIssueVisible(issueId: string, visible: boolean): void {
  viewer?.setIssueVisible(issueId, visible);
}

function focusIssue(issueId: string): void {
  viewer?.focusIssue(issueId);
}

function componentCount(): number {
  return viewer?.componentCount() ?? 0;
}

function setIsolatedComponent(index: number | null): void {
  viewer?.setIsolatedComponent(index);
}

defineExpose({
  resetCamera,
  showIssue,
  setIssueVisible,
  focusIssue,
  componentCount,
  setIsolatedComponent,
});

onMounted(load);
onBeforeUnmount(() => {
  viewer?.dispose();
  viewer = null;
});

watch(() => props.buffer, load);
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
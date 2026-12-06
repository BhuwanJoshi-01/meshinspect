<script setup lang="ts">
import type { MeshIssue, Severity } from '@meshinspect/shared-types';
import { reactive } from 'vue';

const props = defineProps<{ issues: MeshIssue[] }>();

const emit = defineEmits<{
  select: [issue: MeshIssue];
  toggle: [issueId: string, visible: boolean];
}>();

const visible = reactive<Record<string, boolean>>({});

function isVisible(issue: MeshIssue): boolean {
  return visible[issue.id] ?? true;
}

function barClass(severity: Severity): string {
  switch (severity) {
    case 'error':
      return 'bg-error';
    case 'warning':
      return 'bg-warning';
    default:
      return 'bg-info';
  }
}

function onToggle(issue: MeshIssue, event: Event): void {
  const checked = (event.target as HTMLInputElement).checked;
  visible[issue.id] = checked;
  emit('toggle', issue.id, checked);
  // checking the box for an issue that was never drawn should draw it
  if (checked) emit('select', issue);
}
</script>

<template>
  <ul class="flex flex-col gap-2">
    <li
      v-for="issue in props.issues"
      :key="issue.id"
      class="overflow-hidden rounded-md border border-surface-border bg-canvas"
    >
      <button
        type="button"
        class="flex w-full cursor-pointer items-stretch gap-2.5 px-2.5 py-2 text-left transition-colors hover:bg-surface-raised/60"
        :title="issue.description"
        @click="emit('select', issue)"
      >
        <span
          class="w-0.5 shrink-0 self-stretch rounded-full"
          :class="barClass(issue.severity)"
          aria-hidden="true"
        ></span>
        <span class="min-w-0 flex-1">
          <span class="block truncate text-sm text-ink">{{ issue.title }}</span>
          <span class="mt-0.5 block font-mono text-2xs text-ink-faint">{{ issue.code }}</span>
        </span>
        <span class="pill self-center">
          <span class="font-mono tabular-nums">{{ issue.count }}</span>
        </span>
      </button>
      <div class="flex items-center justify-between border-t border-surface-border/50 px-2.5 py-1.5">
        <span class="text-2xs text-ink-faint">{{ issue.region }}</span>
        <label class="flex cursor-pointer items-center gap-1.5 text-2xs text-ink-muted">
          <input
            type="checkbox"
            class="accent-accent"
            :checked="isVisible(issue)"
            @change="onToggle(issue, $event)"
          />
          show highlight
        </label>
      </div>
    </li>
  </ul>
</template>
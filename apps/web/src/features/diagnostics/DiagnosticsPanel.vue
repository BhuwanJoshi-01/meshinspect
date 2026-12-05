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

function dotClass(severity: Severity): string {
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
  <ul class="flex flex-col gap-1.5">
    <li
      v-for="issue in props.issues"
      :key="issue.id"
      class="rounded border border-surface-border/60 bg-surface"
    >
      <button
        type="button"
        class="flex w-full items-center gap-2 px-2 py-1.5 text-left hover:bg-surface-raised"
        :title="issue.description"
        @click="emit('select', issue)"
      >
        <span class="h-2 w-2 shrink-0 rounded-full" :class="dotClass(issue.severity)"></span>
        <span class="min-w-0 flex-1 truncate text-xs">{{ issue.title }}</span>
        <span class="shrink-0 font-mono text-[11px] text-ink-muted">{{ issue.count }}</span>
      </button>
      <div class="flex items-center justify-between border-t border-surface-border/40 px-2 py-1">
        <code class="text-[11px] text-ink-muted">{{ issue.code }}</code>
        <label class="flex items-center gap-1 text-[11px] text-ink-muted">
          <input
            type="checkbox"
            class="accent-accent"
            :checked="isVisible(issue)"
            @change="onToggle(issue, $event)"
          />
          show
        </label>
      </div>
    </li>
  </ul>
</template>
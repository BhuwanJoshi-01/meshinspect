<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router';
</script>

<template>
  <div class="flex h-full flex-col">
    <header
      class="flex items-center gap-6 border-b border-surface-border bg-surface-raised px-4 py-2"
    >
      <RouterLink to="/" class="flex items-center gap-2 font-semibold tracking-tight">
        <span class="inline-block h-3 w-3 rounded-sm bg-accent" aria-hidden="true"></span>
        MeshInspect
      </RouterLink>
      <nav class="flex items-center gap-1 text-sm" aria-label="Main">
        <RouterLink
          to="/"
          class="rounded px-3 py-1.5 text-ink-muted hover:bg-surface hover:text-ink"
          active-class="bg-surface text-ink"
          >Workspace</RouterLink
        >
        <span
          class="cursor-default rounded px-3 py-1.5 text-ink-muted/60"
          title="Reports arrive with milestone 5"
          >Reports</span
        >
        <span
          class="cursor-default rounded px-3 py-1.5 text-ink-muted/60"
          title="Settings arrive with milestone 5"
          >Settings</span
        >
      </nav>
      <div class="ml-auto text-xs text-ink-muted">
        open-source 3D mesh diagnostics
      </div>
    </header>
    <main class="min-h-0 flex-1">
      <RouterView />
    </main>
  </div>
</template>
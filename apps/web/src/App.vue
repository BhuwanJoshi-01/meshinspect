<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router';
import { useAuthStore } from './stores/auth.ts';

const auth = useAuthStore();
</script>

<template>
  <div class="flex h-full flex-col">
    <header
      class="flex h-12 shrink-0 items-center gap-6 border-b border-surface-border bg-surface px-4"
    >
      <RouterLink to="/" class="flex items-center gap-2 text-ink">
        <svg
          class="h-5 w-5 text-accent"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path d="M12 2.5 20.5 7v10L12 21.5 3.5 17V7L12 2.5Z" />
          <path d="M12 21.5V12M12 12 3.5 7M12 12l8.5-5" />
        </svg>
        <span class="text-sm font-semibold tracking-tight">MeshInspect</span>
      </RouterLink>

      <nav class="flex items-center gap-1 text-sm" aria-label="Main">
        <RouterLink
          to="/"
          class="rounded-md px-2.5 py-1.5 text-ink-muted transition-colors hover:text-ink"
          active-class="bg-surface-raised text-ink"
        >
          Workspace
        </RouterLink>
      </nav>

      <div v-if="auth.authenticated" class="ml-auto flex items-center gap-3">
        <span class="font-mono text-xs text-ink-faint">{{ auth.user?.email }}</span>
        <button class="btn btn-ghost" @click="auth.logout()">Sign out</button>
      </div>
    </header>

    <main class="min-h-0 flex-1">
      <RouterView />
    </main>
  </div>
</template>
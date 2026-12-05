<script setup lang="ts">
import { ref } from 'vue';
import { useAuthStore } from '../../stores/auth.ts';

const auth = useAuthStore();

const mode = ref<'login' | 'register'>('login');
const email = ref('');
const password = ref('');
const busy = ref(false);

async function submit(): Promise<void> {
  if (busy.value) return;
  busy.value = true;
  const ok =
    mode.value === 'register'
      ? await auth.register(email.value, password.value)
      : await auth.login(email.value, password.value);
  busy.value = false;
  if (ok) {
    email.value = '';
    password.value = '';
  }
}
</script>

<template>
  <div class="mx-auto flex h-full max-w-sm flex-col justify-center gap-4 p-6">
    <header>
      <h1 class="text-lg font-semibold tracking-tight">
        {{ mode === 'register' ? 'Create an account' : 'Sign in' }}
      </h1>
      <p class="mt-1 text-sm text-ink-muted">
        {{
          mode === 'register'
            ? 'MeshInspect stores your uploads and analysis history against your account.'
            : 'Sign in to reach your uploads and analysis history.'
        }}
      </p>
    </header>

    <form class="flex flex-col gap-3" @submit.prevent="submit">
      <label class="flex flex-col gap-1 text-sm">
        <span class="text-ink-muted">Email</span>
        <input
          v-model="email"
          type="email"
          required
          autocomplete="email"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5"
        />
      </label>
      <label class="flex flex-col gap-1 text-sm">
        <span class="text-ink-muted">Password</span>
        <input
          v-model="password"
          type="password"
          required
          minlength="8"
          autocomplete="current-password"
          class="rounded border border-surface-border bg-surface-raised px-2 py-1.5"
        />
      </label>
      <p v-if="auth.error !== null" class="text-sm text-error" role="alert">{{ auth.error }}</p>
      <button
        type="submit"
        class="rounded bg-accent/15 px-3 py-1.5 text-sm font-medium text-accent disabled:opacity-50"
        :disabled="busy"
      >
        {{ busy ? 'Working…' : mode === 'register' ? 'Create account' : 'Sign in' }}
      </button>
    </form>

    <button class="self-start text-xs text-ink-muted underline" @click="mode = mode === 'login' ? 'register' : 'login'">
      {{ mode === 'login' ? 'Need an account? Register' : 'Have an account? Sign in' }}
    </button>
  </div>
</template>
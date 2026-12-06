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
  <div class="flex h-full items-center justify-center overflow-y-auto p-6">
    <div class="panel w-full max-w-sm p-6">
      <div class="mb-5 flex items-center gap-2">
        <svg
          class="h-6 w-6 text-accent"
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
        <span class="text-base font-semibold tracking-tight">MeshInspect</span>
      </div>

      <h1 class="text-lg font-semibold tracking-tight">
        {{ mode === 'register' ? 'Create an account' : 'Sign in' }}
      </h1>
      <p class="mt-1 text-sm text-ink-muted">
        {{
          mode === 'register'
            ? 'Your uploads and inspection history are stored against this account.'
            : 'Sign in to reach your uploads and inspection history.'
        }}
      </p>

      <form class="mt-5 flex flex-col gap-3" @submit.prevent="submit">
        <label class="flex flex-col gap-1.5">
          <span class="text-xs text-ink-muted">Email</span>
          <input
            v-model="email"
            type="email"
            required
            autocomplete="email"
            placeholder="you@example.com"
            class="input"
          />
        </label>
        <label class="flex flex-col gap-1.5">
          <span class="text-xs text-ink-muted">Password</span>
          <input
            v-model="password"
            type="password"
            required
            minlength="8"
            autocomplete="current-password"
            placeholder="at least 8 characters"
            class="input"
          />
        </label>
        <p v-if="auth.error !== null" class="text-sm text-error" role="alert">{{ auth.error }}</p>
        <button type="submit" class="btn btn-primary w-full" :disabled="busy">
          {{ busy ? 'Working…' : mode === 'register' ? 'Create account' : 'Sign in' }}
        </button>
      </form>

      <button
        class="mt-4 text-xs text-ink-muted underline decoration-surface-border-strong underline-offset-2 hover:text-ink"
        @click="mode = mode === 'login' ? 'register' : 'login'"
      >
        {{ mode === 'login' ? 'Need an account? Register' : 'Have an account? Sign in' }}
      </button>
    </div>
  </div>
</template>
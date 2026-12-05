import { defineStore } from 'pinia';
import { computed, ref } from 'vue';
import {
  ApiError,
  login as apiLogin,
  me as apiMe,
  register as apiRegister,
  getToken,
  setToken,
  type UserRecord,
} from '../services/api.ts';

/**
 * Session state for the API. The token lives in localStorage so a page
 * reload keeps the session; logging out clears it.
 */
export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserRecord | null>(null);
  const checking = ref(false);
  const error = ref<string | null>(null);

  const authenticated = computed(() => user.value !== null);

  async function restore(): Promise<void> {
    if (getToken() === null) return;
    checking.value = true;
    try {
      user.value = await apiMe();
    } catch (err) {
      setToken(null);
      user.value = null;
      if (err instanceof ApiError && err.status === 401) {
        // token expired or unknown: fall back to the login form silently
      } else {
        error.value = err instanceof Error ? err.message : String(err);
      }
    } finally {
      checking.value = false;
    }
  }

  async function register(email: string, password: string): Promise<boolean> {
    error.value = null;
    try {
      const result = await apiRegister(email, password);
      setToken(result.token);
      user.value = result.user;
      return true;
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
      return false;
    }
  }

  async function login(email: string, password: string): Promise<boolean> {
    error.value = null;
    try {
      const result = await apiLogin(email, password);
      setToken(result.token);
      user.value = result.user;
      return true;
    } catch (err) {
      error.value = err instanceof Error ? err.message : String(err);
      return false;
    }
  }

  function logout(): void {
    setToken(null);
    user.value = null;
  }

  return { user, checking, error, authenticated, restore, register, login, logout };
});

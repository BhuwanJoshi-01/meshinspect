import tailwindcss from '@tailwindcss/vite';
import vue from '@vitejs/plugin-vue';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      // the Go api serves everything under /api; dev requests are forwarded
      '/api': { target: 'http://localhost:8080', changeOrigin: true },
    },
  },
});

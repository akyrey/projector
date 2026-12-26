import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';

// In development run `projector serve` and `npm run dev`, then open the link
// that serve prints with port 5173 instead of 7070.
export default defineConfig({
  plugins: [svelte()],
  // The page's content security policy forbids data: URLs, so inline nothing.
  build: { outDir: 'build', emptyOutDir: true, assetsInlineLimit: 0 },
  server: {
    port: 5173,
    proxy: { '/api': { target: 'http://127.0.0.1:7070', changeOrigin: true } },
  },
  test: { include: ['src/**/*.test.ts'], environment: 'node' },
});

import { defineConfig, devices } from '@playwright/test';

export const PORT = 7979;

// The tests start the real binary (`make build`) themselves: every one gets
// its own projects and a fresh token (see e2e/fixture.ts).
export default defineConfig({
  testDir: './e2e',
  timeout: 20_000,
  workers: 1, // they share PORT
  reporter: [['list']],
  use: { trace: 'retain-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 820 } } }],
});

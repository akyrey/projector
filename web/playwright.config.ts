import { defineConfig, devices } from '@playwright/test';

// The tests start the real binary (`make build`) themselves: every one gets
// its own projects, port and token (see e2e/fixture.ts).
export default defineConfig({
  testDir: './e2e',
  timeout: 20_000,
  fullyParallel: true,
  reporter: [['list']],
  use: { trace: 'retain-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 820 } } }],
});

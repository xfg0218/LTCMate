import { defineConfig, devices } from '@playwright/test';
import { fileURLToPath } from 'node:url';

const baseURL = process.env.E2E_BASE_URL || 'http://127.0.0.1:5175';
const port = new URL(baseURL).port;
const artifactsDir = fileURLToPath(new URL(`../.run/e2e-${port}`, import.meta.url));

export default defineConfig({
  testDir: './e2e',
  outputDir: `${artifactsDir}/test-results`,
  testMatch: '**/*.spec.cjs',
  timeout: 30 * 1000,
  expect: { timeout: 5000 },
  fullyParallel: true,
  forbidOnly: true,
  retries: 0,
  workers: process.env.CI ? 1 : 2,
  reporter: [['html', { open: 'never', outputFolder: `${artifactsDir}/playwright-report` }], ['list']],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
  ],
  webServer: {
    command: 'node ../scripts/e2e-isolated.cjs',
    url: baseURL,
    env: { E2E_BASE_URL: baseURL },
    reuseExistingServer: false,
    timeout: 600 * 1000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 20000 },
  },
});

import { defineConfig, devices } from '@playwright/test'

// These two suites intercept API calls explicitly. Integration suites must use
// playwright.config.js and its real, disposable PostgreSQL + API server.
export default defineConfig({
  testDir: './e2e',
  testMatch: ['common-foundation.spec.cjs', 'i18n.spec.cjs'],
  outputDir: './test-results/ui',
  timeout: 30000,
  expect: { timeout: 5000 },
  forbidOnly: true,
  retries: 0,
  workers: 1,
  reporter: 'list',
  use: { baseURL: 'http://127.0.0.1:5177', trace: 'retain-on-failure', screenshot: 'only-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: {
    command: `node --input-type=module -e "import { createServer } from 'vite'; const server = await createServer({ envFile: false, server: { host: '127.0.0.1', port: 5177, strictPort: true } }); await server.listen();"`,
    url: 'http://127.0.0.1:5177',
    reuseExistingServer: false,
    timeout: 60000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 10000 },
  },
})

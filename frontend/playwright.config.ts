import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

const port = 4180;

export default defineConfig({
  testDir: "./e2e",
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? "github" : "list",
  use: {
    baseURL: `http://localhost:${port}`,
    // В CI trace и скриншот пишутся для каждого теста: артефакт браузерной
    // проверки показывает и успешный прогон, а не только падения
    trace: process.env.CI ? "on" : "on-first-retry",
    screenshot: process.env.CI ? "on" : "off",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  // Сервер — собранный бинарник с встроенным SPA, как в продакшене (mise run build).
  webServer: {
    command: "../bin/server",
    url: `http://localhost:${port}/api/health`,
    env: { PORT: String(port), DATABASE_PATH: join(tmpdir(), "call-calendar-e2e.db") },
    reuseExistingServer: false,
  },
});

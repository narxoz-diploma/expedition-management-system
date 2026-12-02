import { defineConfig, devices } from "@playwright/test";

/**
 * E2E против поднятой системы: `docker compose up` в корне репозитория
 * (или бэкэнд в Docker и `npm run dev`). Сайт ждём по E2E_BASE_URL.
 */
export default defineConfig({
  testDir: "./e2e",
  timeout: 60_000,
  retries: 0,
  reporter: [["list"]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000",
    locale: "ru-RU",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});

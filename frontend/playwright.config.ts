import { defineConfig, devices } from '@playwright/test';

// End-to-End-Tests (docs/ERLEDIGT.md, Schritt 7). Gestartet über ../scripts/e2e.sh: Das Skript
// legt eine Wegwerf-Datenbank an, startet das Backend mit dem gebauten Frontend und setzt
// E2E_BASE_URL. Direkt mit `pnpm exec playwright test` nur gegen einen schon laufenden Stand.
export default defineConfig({
    testDir: './e2e',
    timeout: 30_000,
    expect: { timeout: 5_000 },
    // Die Tests teilen sich eine Datenbank und bauen aufeinander auf, deshalb nacheinander.
    fullyParallel: false,
    workers: 1,
    retries: 0,
    // Ein vergessenes test.only ließe in der CI alle anderen Tests still ausfallen.
    forbidOnly: !!process.env.CI,
    reporter: [['list']],
    use: {
        // Fehlt ein Knopf, sagt der Test nach zehn Sekunden welcher, statt bis zu seiner Frist zu warten.
        actionTimeout: 10_000,
        baseURL: process.env.E2E_BASE_URL || 'http://localhost:8090',
        locale: 'de-DE',
        timezoneId: 'Europe/Berlin',
        trace: 'retain-on-failure',
        screenshot: 'only-on-failure',
    },
    projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
});

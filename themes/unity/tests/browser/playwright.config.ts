import { createHash } from "node:crypto";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

// Playwright deletes the output directory at the start of a run. So each
// checkout has its own, and suites in two worktrees can run at the same time.
const checkout = createHash("sha256").update(import.meta.dirname).digest("hex").slice(0, 8);

// Runs the browser suite in Chromium. global-setup.ts builds the example
// site and serves it, and `npm run test:browser` runs this config. Install the browser with `npx playwright install chromium`.
export default defineConfig({
  testDir: ".",
  globalSetup: "./global-setup.ts",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  reporter: "list",
  // The suite writes no screenshots or traces, so nothing lands in the
  // theme's directory.
  outputDir: join(tmpdir(), `unity-browser-results-${checkout}`),
  expect: { timeout: 10_000 },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});

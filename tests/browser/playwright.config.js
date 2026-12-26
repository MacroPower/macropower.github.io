import { createHash } from "node:crypto";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

// Playwright deletes the output directory at the start of a run. So each
// checkout has its own, and suites in two worktrees can run at the same time.
const checkout = createHash("sha256").update(import.meta.dirname).digest("hex").slice(0, 8);

// Runs the browser tests of the site's own pages in Chromium. The theme's
// suite under themes/unity/tests/browser covers the theme's pages.
export default defineConfig({
  testDir: ".",
  forbidOnly: !!process.env.CI,
  reporter: "list",
  outputDir: join(tmpdir(), `site-browser-results-${checkout}`),
  expect: { timeout: 10_000 },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});

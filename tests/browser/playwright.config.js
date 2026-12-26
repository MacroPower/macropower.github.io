import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

// Runs the browser tests of the site's own pages in Chromium. The theme's
// suite under themes/unity/tests/browser covers the theme's pages.
export default defineConfig({
  testDir: ".",
  forbidOnly: !!process.env.CI,
  reporter: "list",
  outputDir: join(tmpdir(), "site-browser-results"),
  expect: { timeout: 10_000 },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
});

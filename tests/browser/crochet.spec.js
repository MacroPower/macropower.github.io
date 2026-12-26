// Builds the site and drives the crochet page in Chromium. The theme's
// test server sends the Content Security Policy that the theme's README
// documents, so an inline script or style on the page fails the tests.
import { spawnSync } from "node:child_process";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

import { expect, test as base } from "@playwright/test";

import { patternToHash } from "../../assets/js/crochet/link.js";
import { listen } from "../../themes/unity/tests/browser/server";

const site = resolve(import.meta.dirname, "../..");

let out = "";
/** @type {Awaited<ReturnType<typeof listen>> | undefined} */
let server;

/** Fails each test whose page reports an error. */
const test = base.extend({
  page: async ({ page }, use) => {
    /** @type {string[]} */
    const errors = [];
    page.on("pageerror", (err) => errors.push(`uncaught ${err.name}: ${err.message}`));
    page.on("console", (msg) => {
      if (msg.type() === "error") errors.push(`console error: ${msg.text()}`);
    });
    await use(page);
    expect(errors, "the page reported errors").toEqual([]);
  },
});

test.beforeAll(async () => {
  out = mkdtempSync(join(tmpdir(), "site-browser-"));
  server = await listen();
  // Another build of the site can hold the build lock at the same time.
  const build = spawnSync("hugo", [
    "--source", site, "--destination", out, "--baseURL", server.url, "--minify", "--quiet", "--noBuildLock",
  ], { encoding: "utf8" });
  if (build.status !== 0) {
    throw new Error(`hugo failed to build the site\n${build.error?.message ?? ""}${build.stdout}${build.stderr}`);
  }
  server.serve(out);
});

test.afterAll(async () => {
  await server?.close();
  if (out) rmSync(out, { recursive: true, force: true });
});

const address = () => new URL("crochet/", server?.url).href;

test("the page checks its example and leaves the address alone", async ({ page }) => {
  await page.goto(address());
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
  await expect(page.getByRole("region", { name: "Stitch check" }).getByRole("row")).toHaveCount(4);
  await expect(page.locator("[data-crochet-problems]")).toBeHidden();
  expect(page.url()).toBe(address());
});

test("the guide scrolls inside the window", async ({ page }) => {
  await page.goto(address());
  const last = page.locator(".cro-guide > :last-child");
  await expect(last).not.toBeInViewport();
  await page.getByRole("region", { name: "Stitch check" }).hover();
  await page.mouse.wheel(0, 20_000);
  await expect(last).toBeInViewport();
  await expect(page.getByRole("navigation", { name: "Path" })).toBeInViewport();
});

test("a copied link opens the same pattern", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto(address());
  const pattern = "piece Ball @#3366cc stuff 70%\n1: 6 sc in mc\n2: inc x6\n3-5: sc around\n6: dec x6\n";
  await page.getByLabel("Pattern").fill(pattern);
  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByText("Link copied")).toBeVisible();
  const link = await page.evaluate(() => navigator.clipboard.readText());
  expect(link).toMatch(/\/crochet\/#p=[\w-]+$/);

  const other = await context.newPage();
  await other.goto(link);
  await expect(other.getByLabel("Pattern")).toHaveValue(pattern);
  await expect(other.locator("[data-crochet-summary]")).toHaveText("Every round fits. 1 piece, 60 stitches.");
});

test("an edit reaches the address, and a second link replaces the pattern", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece One\n1: 6 sc in mc");
  await expect(page).toHaveURL(/#p=/);
  const first = page.url();
  await page.getByLabel("Pattern").fill("piece Two\n1: 8 sc in mc");
  await expect(page).not.toHaveURL(first);
  await page.goto(first);
  await expect(page.getByLabel("Pattern")).toHaveValue("piece One\n1: 6 sc in mc");
});

test("Back returns from a shared pattern to the example", async ({ page }) => {
  await page.goto(address());
  const link = await patternToHash("piece One\n1: 6 sc in mc");
  await page.evaluate((hash) => { location.href = hash; }, link);
  await expect(page.getByLabel("Pattern")).toHaveValue("piece One\n1: 6 sc in mc");
  await page.goBack();
  await expect(page.getByLabel("Pattern")).toHaveValue(/^\/\/ A toadstool/);
  expect(page.url()).toBe(address());
});

test("a pattern that is too long for a link leaves no old link in the address", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece One\n1: 6 sc in mc");
  await expect(page).toHaveURL(/#p=/);
  await page.getByLabel("Pattern").fill(`piece Two\n1: 6 sc in mc\n// ${"x".repeat(20_000)}`);
  await expect(page.getByText("The pattern is too long for a link.")).toBeVisible();
  expect(page.url()).toBe(address());
});

test("a refused copy points to the address, which holds the pattern", async ({ page }) => {
  await page.goto(address());
  await page.evaluate(() => {
    navigator.clipboard.writeText = () => Promise.reject(new DOMException("denied", "NotAllowedError"));
  });
  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByText("The browser blocked the copy.")).toBeVisible();
  await expect(page).toHaveURL(/#p=/);
});

test("the page limits the list of problems", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("hello\n".repeat(60));
  await expect(page.locator("[data-crochet-summary]")).toHaveText("60 problems in the pattern.");
  const items = page.locator("[data-crochet-problems] > li");
  await expect(items).toHaveCount(51);
  await expect(items.last()).toHaveText("The page lists the first 50 problems.");
});

test("the skip link does not lose the pattern", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece One\n1: 6 sc in mc");
  await expect(page).toHaveURL(/#p=/);
  const link = page.url();
  await page.evaluate(() => { location.hash = "up-main"; });
  await expect(page).toHaveURL(link);
});

test("a problem leads to its line", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece Ball\n1: 6 sc in mc\n2: 7 sc\n3: sc around");
  const problem = page.getByRole("button", { name: "Line 3" });
  await expect(problem).toContainText("Round 2 works into 7 stitches, but round 1 has 6.");
  await problem.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByLabel("Pattern")).toBeFocused();
  await expect.poll(() => page.evaluate(() => String(getSelection()))).toBe("2: 7 sc");
});

test("a damaged link and markup in a pattern do no harm", async ({ page }) => {
  await page.goto(`${address()}#p=AAAA`);
  await expect(page.getByText("This link is damaged")).toBeVisible();
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
  await page.getByLabel("Pattern").fill('</textarea><img src="x">');
  await expect(page.locator("[data-crochet-summary]")).toHaveText("1 problem in the pattern.");
  await expect(page.locator("[data-crochet] img")).toHaveCount(0);
});

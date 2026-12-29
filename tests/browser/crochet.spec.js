// Builds the site and drives the crochet page in Chromium. The theme's
// test server sends the Content Security Policy that the theme's README
// documents, so an inline script or style on the page fails the tests.
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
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

test("the panes scroll inside a short window", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 480 });
  await page.goto(address());
  const check = page.getByRole("region", { name: "Stitch check" });
  const last = check.getByRole("row").last();
  await expect(last).not.toBeInViewport();
  await page.locator(".cro-model .cro-bar").hover();
  await page.mouse.wheel(0, 20_000);
  await expect.poll(() => scrollTop(page)).toBeGreaterThan(50);
  await check.getByText("Every round fits.").hover();
  await page.mouse.wheel(0, 20_000);
  await expect(last).toBeInViewport({ ratio: 1 });
  await expect(page.getByRole("navigation", { name: "Path" })).toBeInViewport();
});

test("the whole model remains in view while a short window scrolls", async ({ page }) => {
  // A phone in landscape is wide enough for the panes side by side.
  await page.setViewportSize({ width: 844, height: 390 });
  await page.goto(address());
  const scroll = page.locator(".cro-scroll");
  const stage = page.locator(".cro-stage");
  const canvas = page.getByRole("application");
  await expect(canvas).toBeInViewport({ ratio: 1 });
  const height = await stage.evaluate((el) => el.clientHeight);
  expect(height).toBeGreaterThan(200);
  expect(height).toBeLessThanOrEqual(await scroll.evaluate((el) => el.clientHeight));
  await scroll.evaluate((el) => el.scrollTo(0, el.scrollHeight));
  await expect.poll(() => scrollTop(page)).toBeGreaterThan(50);
  await expect(canvas).toBeInViewport({ ratio: 1 });
});

/** Waits until the model, the pattern, and the stitch check fill the
 *  window, and the canvas and its drawing buffer fill the pane.
 *  @param {import("@playwright/test").Page} page */
async function expectPanesFillWindow(page) {
  await expect.poll(() => page.evaluate(() => {
    /** @param {string} selector */
    const box = (selector) => {
      const el = /** @type {HTMLElement} */ (document.querySelector(selector));
      const { top, bottom, width, height } = el.getBoundingClientRect();
      return { el, top, bottom, width, height };
    };
    /** @param {number} a @param {number} b */
    const near = (a, b) => Math.abs(a - b) <= 1;
    const scroll = box(".cro-scroll");
    const stage = box(".cro-stage");
    const canvas = box("[data-crochet-canvas]");
    const buffer = /** @type {HTMLCanvasElement} */ (canvas.el);
    const editor = box(".cro-editor");
    const result = box(".cro-result");
    /** @type {Record<string, boolean>} */
    const checks = {
      "the page scrolls": scroll.el.scrollHeight > scroll.el.clientHeight,
      "the model does not end at the bottom of the window": !near(stage.bottom, scroll.bottom),
      "the stitch check does not end at the bottom of the window": !near(result.bottom, scroll.bottom),
      "the pattern does not end at the stitch check": !near(editor.bottom, result.top),
      "the canvas does not fill its pane":
        !near(canvas.top, stage.top) || !near(canvas.height, stage.height) || !near(canvas.width, stage.width),
      "the drawing buffer has another size than the canvas":
        !near(buffer.width, canvas.width) || !near(buffer.height, canvas.height),
    };
    return Object.keys(checks).filter((name) => checks[name]);
  })).toEqual([]);
}

test("the panes fill the window in every size, and the whole toy fits its pane", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto(address());
  // The cone stands on the ball, so the toy is taller than it is wide.
  await page.getByLabel("Pattern").fill(
    "piece Ball @#e01010\n1: 6 sc in mc\n2: inc x6\n3-8: sc around\npiece Cone @#1010e0\n1: 6 sc in mc\n2: inc x6\n3-8: sc around\nsew Cone to Ball 1 up",
  );
  const stage = page.locator(".cro-stage");
  const height = () => stage.evaluate((el) => el.clientHeight);
  const fits = async () => {
    await expectPanesFillWindow(page);
    await expect.poll(async () => {
      const { red, blue, edge } = await modelPixels(page);
      return red > 1000 && blue > 1000 && edge === 0;
    }).toBe(true);
  };
  await fits();
  const restored = await height();

  const maximize = page.locator("[data-page-window] .up-tl-max");
  await maximize.click();
  await expect.poll(height).toBeGreaterThan(900);
  await fits();
  for (const viewport of [{ width: 1100, height: 700 }, { width: 1920, height: 1200 }, { width: 1920, height: 1080 }]) {
    await page.setViewportSize(viewport);
    await fits();
  }
  await maximize.click();
  await expect.poll(height).toBe(restored);
  await fits();
});

/** The splitters of the page and the sizes that they change.
 *  @param {import("@playwright/test").Page} page */
function splitters(page) {
  const size = (/** @type {string} */ selector) => async () => {
    const box = await page.locator(selector).boundingBox();
    if (!box) throw new Error(`${selector} has no box.`);
    return box;
  };
  return {
    columns: page.getByRole("separator", { name: "Model" }),
    rows: page.getByRole("separator", { name: "Editor" }),
    model: async () => (await size(".cro-model")()).width,
    editor: async () => (await size(".cro-editor")()).height,
    tool: size(".cro-tool"),
  };
}

/** Presses the mouse on a point of a splitter, moves it, and holds it.
 *  @param {import("@playwright/test").Page} page
 *  @param {import("@playwright/test").Locator} splitter
 *  @param {number} dx @param {number} dy */
async function hold(page, splitter, dx, dy) {
  const box = await splitter.boundingBox();
  if (!box) throw new Error("The splitter has no box.");
  expect(Math.min(box.width, box.height)).toBeGreaterThanOrEqual(24);
  // An off-center grab must not move the splitter by itself.
  const x = box.x + box.width / 2 + (dx ? 5 : 0);
  const y = box.y + box.height / 2 + (dy ? 5 : 0);
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x + dx, y + dy, { steps: 4 });
}

test("the mouse drags the splitters, and a double click returns to the default", async ({ page }) => {
  await page.goto(address());
  const { columns, rows, model, editor, tool } = splitters(page);
  const start = { model: await model(), editor: await editor() };

  await hold(page, columns, -90, 0);
  await expect.poll(model).toBeCloseTo(start.model - 90, 0);
  // The model fits its pane before the drag ends.
  await expectPanesFillWindow(page);
  await page.mouse.up();
  await page.mouse.move(700, 300);
  expect(await model()).toBeCloseTo(start.model - 90, 0);
  expect(await editor()).toBeCloseTo(start.editor, 0);

  await hold(page, rows, 0, 60);
  await page.mouse.up();
  await expect.poll(editor).toBeCloseTo(start.editor + 60, 0);
  expect(await model()).toBeCloseTo(start.model - 90, 0);
  await expectPanesFillWindow(page);

  // A drag past the edge leaves the least size of each pane.
  const { width, height } = await tool();
  await hold(page, columns, -2000, 0);
  await page.mouse.up();
  await expect.poll(model).toBeCloseTo(300, 0);
  await hold(page, columns, 2000, 0);
  await page.mouse.up();
  await expect.poll(model).toBeCloseTo(width - 300, 0);
  await hold(page, rows, 0, 2000);
  await page.mouse.up();
  await expect.poll(editor).toBeCloseTo(height - 120, 0);
  await hold(page, rows, 0, -2000);
  await page.mouse.up();
  await expect.poll(editor).toBeCloseTo(150, 0);
  await expectPanesFillWindow(page);

  await columns.dblclick();
  await expect.poll(model).toBeCloseTo(start.model, 0);
  expect(await editor()).toBeCloseTo(150, 0);
  await rows.dblclick();
  await expect.poll(editor).toBeCloseTo(start.editor, 0);
  // The link holds only the pattern and the yarn.
  expect(page.url()).toBe(address());
});

test("the keyboard moves the splitters, and they report their positions", async ({ page }) => {
  await page.goto(address());
  const { columns, rows, model, editor, tool } = splitters(page);
  const { width, height } = await tool();
  await expect(columns).toHaveAttribute("aria-controls", "cro-model-pane");
  await expect(rows).toHaveAttribute("aria-controls", "cro-editor-pane");
  for (const { splitter, size, total, first, second, less, more, other } of [
    { splitter: columns, size: model, total: width, first: 300, second: 300, less: "ArrowLeft", more: "ArrowRight", other: "ArrowDown" },
    { splitter: rows, size: editor, total: height, first: 150, second: 120, less: "ArrowUp", more: "ArrowDown", other: "ArrowRight" },
  ]) {
    const percent = (/** @type {number} */ px) => String(Math.round((100 * px) / total));
    const start = await size();
    await expect(splitter).toHaveAttribute("aria-valuenow", percent(start));
    await expect(splitter).toHaveAttribute("aria-valuemin", percent(first));
    await expect(splitter).toHaveAttribute("aria-valuemax", percent(total - second));
    await splitter.focus();
    await page.keyboard.press(more);
    await expect.poll(size).toBeCloseTo(start + 0.02 * total, 0);
    await page.keyboard.press(less);
    await page.keyboard.press(less);
    await page.keyboard.press(other);
    await expect.poll(size).toBeCloseTo(start - 0.02 * total, 0);
    await expect(splitter).toHaveAttribute("aria-valuenow", percent(start - 0.02 * total));
    // Enter swaps the least size and the last one.
    await page.keyboard.press("Enter");
    await expect.poll(size).toBeCloseTo(first, 0);
    await page.keyboard.press("Enter");
    await expect.poll(size).toBeCloseTo(start - 0.02 * total, 0);
    await page.keyboard.press("End");
    await expect.poll(size).toBeCloseTo(total - second, 0);
    await expect(splitter).toHaveAttribute("aria-valuenow", percent(total - second));
    await page.keyboard.press("Home");
    await expect.poll(size).toBeCloseTo(first, 0);
    await expectPanesFillWindow(page);
    await page.keyboard.press("0");
    await expect.poll(size).toBeCloseTo(start, 0);
  }
});

test("Enter returns a splitter from the least size to its last position", async ({ page }) => {
  await page.goto(address());
  const { columns, rows, model, editor } = splitters(page);
  for (const { splitter, size, least, dx, dy } of [
    { splitter: columns, size: model, least: 300, dx: -1, dy: 0 },
    { splitter: rows, size: editor, least: 150, dx: 0, dy: -1 },
  ]) {
    const start = await size();
    const drag = async (/** @type {number} */ by) => {
      await hold(page, splitter, by * dx, by * dy);
      await page.mouse.up();
    };
    const press = async (/** @type {string} */ key, /** @type {number} */ expected) => {
      await splitter.press(key);
      await expect.poll(size).toBeCloseTo(expected, 0);
    };
    await drag(40);
    await expect.poll(size).toBeCloseTo(start - 40, 0);
    await press("Home", least);
    await press("Enter", start - 40);
    await drag(2000);
    await expect.poll(size).toBeCloseTo(least, 0);
    // A move that starts at the least size does not replace the position.
    await press("Home", least);
    await press("Enter", start - 40);
    // The position after a reset replaces the one from before it.
    await press("Enter", least);
    await press("0", start);
    await press("Home", least);
    await press("Enter", start);
  }
});

test("a drag of a splitter selects no text and keeps the focus on the splitter", async ({ page }) => {
  await page.goto(address());
  const { columns, rows, model, editor } = splitters(page);
  const text = page.getByLabel("Pattern");
  const pattern = await text.inputValue();
  for (const { splitter, size, least, dx, dy } of [
    { splitter: columns, size: model, least: 300, dx: -90, dy: 0 },
    { splitter: rows, size: editor, least: 150, dx: 0, dy: 90 },
  ]) {
    // WebKit starts a selection unless the page cancels this event. Chromium
    // starts none here, so the test checks the cancel itself.
    const pass = await splitter.evaluate((el) => el.dispatchEvent(
      new MouseEvent("mousedown", { button: 0, bubbles: true, cancelable: true }),
    ));
    expect(pass).toBe(false);
    await text.focus();
    await hold(page, splitter, dx, dy);
    await page.mouse.up();
    await expect(splitter).toBeFocused();
    expect(await page.evaluate(() => String(getSelection()))).toBe("");
    // The focus ring shows only after a key.
    const ring = () => splitter.evaluate((el) => getComputedStyle(el, "::before").outlineStyle);
    expect(await ring()).toBe("none");
    await page.keyboard.press("Enter");
    await expect.poll(size).toBeCloseTo(least, 0);
    expect(await ring()).toBe("solid");
    await expect(splitter).toBeFocused();
    expect(await text.inputValue()).toBe(pattern);
  }
});

test("a click, a right button, and a browser shortcut do not move a splitter", async ({ page }) => {
  await page.goto(address());
  const { columns, rows, model, editor } = splitters(page);
  const area = page.locator(".cro-tool");
  const start = { model: await model(), editor: await editor() };
  const unmoved = async () => {
    expect(await area.getAttribute("style") ?? "").not.toContain("--cro-");
    expect({ model: await model(), editor: await editor() }).toEqual(start);
  };
  for (const splitter of [columns, rows]) {
    await hold(page, splitter, 0, 0);
    await page.mouse.up();
    await unmoved();

    const box = await splitter.boundingBox();
    if (!box) throw new Error("The splitter has no box.");
    const x = box.x + box.width / 2;
    const y = box.y + box.height / 2;
    await page.mouse.move(x, y);
    await page.mouse.down({ button: "right" });
    await page.mouse.move(x - 50, y - 50, { steps: 4 });
    await unmoved();
    await page.mouse.up({ button: "right" });

    // The browser keeps its own shortcuts, such as the zoom reset and Back.
    for (const modifier of ["ctrlKey", "altKey", "metaKey"]) {
      for (const key of ["ArrowLeft", "ArrowDown", "Home", "Enter", "0"]) {
        const kept = await splitter.evaluate((el, init) => el.dispatchEvent(
          new KeyboardEvent("keydown", { ...init, bubbles: true, cancelable: true }),
        ), { key, [modifier]: true });
        expect(kept, `${modifier} ${key}`).toBe(true);
      }
    }
    await unmoved();
  }
});

test("the split keeps its proportion when the window changes its size", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1080 });
  await page.goto(address());
  const { columns, rows, model, editor, tool } = splitters(page);
  await hold(page, columns, -130, 0);
  await page.mouse.up();
  await hold(page, rows, 0, 70);
  await page.mouse.up();
  const shares = async () => {
    const { width, height } = await tool();
    return [(await model()) / width, (await editor()) / height];
  };
  const [across = 0, down = 0] = await shares();
  expect(across).toBeLessThan(0.42);
  const before = (await tool()).width;
  await page.locator("[data-page-window] .up-tl-max").click();
  await expect.poll(async () => (await tool()).width).toBeGreaterThan(before + 400);
  await expectPanesFillWindow(page);
  expect((await shares())[0]).toBeCloseTo(across, 2);
  expect((await shares())[1]).toBeCloseTo(down, 2);
  // A small window shows the least sizes, and the proportion returns after it.
  await page.setViewportSize({ width: 830, height: 700 });
  await expect.poll(model).toBeCloseTo(300, 0);
  await page.setViewportSize({ width: 1920, height: 1080 });
  await expect.poll(async () => (await shares())[0]).toBeCloseTo(across, 2);
});

test("a right-to-left page mirrors the splitter between the columns", async ({ page }) => {
  await page.goto(address());
  await page.evaluate(() => { document.documentElement.dir = "rtl"; });
  const { columns, model } = splitters(page);
  const start = await model();
  await hold(page, columns, -60, 0);
  await page.mouse.up();
  await expect.poll(model).toBeCloseTo(start + 60, 0);
  await columns.focus();
  await page.keyboard.press("0");
  await page.keyboard.press("ArrowRight");
  await expect.poll(model).toBeLessThan(start - 5);
  await page.keyboard.press("ArrowLeft");
  await page.keyboard.press("ArrowLeft");
  await expect.poll(model).toBeGreaterThan(start + 5);
});

test("a long pattern and a long list of problems scroll inside their panes", async ({ page }) => {
  await page.goto(address());
  const window = page.locator(".cro-page");
  const before = await window.boundingBox();
  await page.getByLabel("Pattern").fill(`piece Ball\n1: 6 sc in mc\n${"hello\n".repeat(60)}`);
  const items = page.locator("[data-crochet-problems] > li");
  await expect(items).toHaveCount(51);
  await expectPanesFillWindow(page);
  expect(await window.boundingBox()).toEqual(before);
  await expect(items.last()).not.toBeInViewport();
  await items.first().hover();
  await page.mouse.wheel(0, 20_000);
  await expect(items.last()).toBeInViewport({ ratio: 1 });
  const pattern = page.getByLabel("Pattern");
  expect(await pattern.evaluate((el) => el.scrollHeight - el.clientHeight)).toBeGreaterThan(100);
});

test("the keyboard scrolls a long table of pieces", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill(Array.from({ length: 30 }, (_, i) => `piece P${i}\n1: 6 sc in mc`).join("\n"));
  const last = page.getByRole("region", { name: "Stitch check" }).getByRole("row").last();
  await expect(last).not.toBeInViewport();
  // The splitter stands between the pattern and the stitch check.
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  // Chromium focuses a pane that scrolls without the attribute, but Safari
  // does not.
  const body = page.locator(".cro-result-body");
  await expect(body).toHaveAttribute("tabindex", "0");
  await expect(body).toBeFocused();
  await page.keyboard.press("End");
  await expect(last).toBeInViewport({ ratio: 1 });
  expect(await body.evaluate((el) => el.scrollTop)).toBeGreaterThan(0);
  expect(await scrollTop(page)).toBe(0);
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

/** Opens a link at the moment when the page has compressed the next edit for
 *  the address, before the browser reports the new fragment to the page.
 *  @param {import("@playwright/test").Page} page @param {string} link */
async function openLinkDuringNextUpdate(page, link) {
  await page.evaluate((hash) => {
    const Real = window.CompressionStream;
    window.CompressionStream = /** @type {typeof CompressionStream} */ (/** @type {unknown} */ (class {
      /** @param {CompressionFormat} format */
      constructor(format) {
        window.CompressionStream = Real;
        const { writable, readable } = new Real(format);
        this.writable = writable;
        this.readable = readable.pipeThrough(new TransformStream({
          flush() { location.href = hash; },
        }));
      }
    }));
  }, link);
}

test("a link that opens while an edit reaches the address replaces the edit", async ({ page }) => {
  await page.goto(address());
  const text = page.getByLabel("Pattern");
  const link = await patternToHash("piece New\n1: 6 sc in mc", "chenille");
  await openLinkDuringNextUpdate(page, link);
  await text.fill("piece Old\n1: 6 sc in mc");
  await expect(text).toHaveValue("piece New\n1: 6 sc in mc");
  await expect(page.getByLabel("Yarn", { exact: true })).toHaveValue("chenille");
  expect(page.url()).toBe(address() + link);

  // The next edit still reaches the address.
  await text.fill("piece Newer\n1: 6 sc in mc");
  await expect(page).toHaveURL(address() + await patternToHash("piece Newer\n1: 6 sc in mc", "chenille"));
});

test("a link that opens after an edit too long for a link replaces the edit", async ({ page }) => {
  await page.goto(address());
  const text = page.getByLabel("Pattern");
  const link = await patternToHash("piece New\n1: 6 sc in mc");
  // Text that does not compress passes the limit only after the compression.
  let noise = "";
  for (let i = 0; noise.length < 18_000; i++) noise += createHash("sha256").update(String(i)).digest("base64url");
  await openLinkDuringNextUpdate(page, link);
  await text.fill(`piece Old\n1: 6 sc in mc\n// ${noise}`);
  await expect(text).toHaveValue("piece New\n1: 6 sc in mc");
  expect(page.url()).toBe(address() + link);
  await expect(page.locator("[data-crochet-share]")).toBeEmpty();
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

test("an edit reaches an address with two slashes before the path", async ({ page }) => {
  await page.goto(address());
  await page.evaluate(() => history.replaceState(null, "", `${location.origin}//crochet/`));
  await page.getByLabel("Pattern").fill("piece One\n1: 6 sc in mc");
  await expect(page).toHaveURL(/[^:]\/\/crochet\/#p=/);
  await page.getByLabel("Pattern").fill(`piece Two\n1: 6 sc in mc\n// ${"x".repeat(20_000)}`);
  await expect(page.getByText("The pattern is too long for a link.")).toBeVisible();
  expect(page.url()).toMatch(/[^:]\/\/crochet\/$/);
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

/** The text that the button copies, as the site holds it. */
const PROMPT = readFileSync(join(site, "assets/js/crochet/prompt.md"), "utf8");

test("the keyboard copies the instructions for a language model", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto(address());
  const prompt = page.getByLabel("Instructions", { exact: true });
  await expect(prompt).toBeHidden();
  await page.getByRole("button", { name: "Copy instructions" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("[data-crochet-share]")).toHaveText("Instructions copied");
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(PROMPT);
  await expect(prompt).toBeHidden();
  // The copy does not touch the pattern or its link.
  expect(page.url()).toBe(address());
});

test("a refused copy shows the instructions until the focus leaves them", async ({ page }) => {
  await page.goto(address());
  await page.evaluate(() => {
    navigator.clipboard.writeText = () => Promise.reject(new DOMException("denied", "NotAllowedError"));
  });
  await page.getByRole("button", { name: "Copy instructions" }).click();
  await expect(page.getByText("Copy the selected text instead.")).toBeVisible();
  const prompt = page.getByLabel("Instructions", { exact: true });
  await expect(prompt).toBeFocused();
  expect(await page.evaluate(() => String(getSelection()))).toBe(PROMPT);
  await page.getByLabel("Pattern").focus();
  await expect(prompt).toBeHidden();
  await expect(page.locator("[data-crochet-share]")).toBeEmpty();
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

test("a side that a round does not have is a problem, whatever the page draws", async ({ page }) => {
  // The page finds a side on the whole toy, so it assembles the toy for the
  // check even while it draws one piece, or none without WebGL.
  const lines = ["piece Ball", "1: 6 sc in mc", "2: inc x6", "3-6: sc around", "piece Eye x2", "1: 4 sc in mc", "top Ball 1", "front Ball 4:1"];
  const pattern = [...lines, "sew Eye to Ball 4:up 2 apart"].join("\n");
  await page.goto(address() + await patternToHash(pattern));
  const problems = page.locator("[data-crochet-problems] button");
  await expect(problems).toHaveText(['Line 9 Round 4 of Ball faces sideways, so none of its stitches faces up. Name the end "Ball 1" or another side, such as "Ball 4:left".']);
  await page.getByLabel("Piece", { exact: true }).selectOption("Eye");
  await expect(page.locator("[data-crochet-summary]")).toHaveText("1 problem in the pattern.");
  // A line above the seam moves the problem, although the toy is the same.
  await typeAfter(page, "piece Ball", "\n");
  await expect(problems).toContainText(["Line 10"]);
  await page.getByLabel("Pattern").fill(pattern.replace(":up", ":front"));
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
  // Each line has a problem of its own, also when two lines name the same
  // places as one line did.
  await page.getByLabel("Pattern").fill([...lines, "sew Eye to Ball 4:up, 4:down"].join("\n"));
  await expect(problems).toHaveCount(1);
  await page.getByLabel("Pattern").fill([...lines, "sew Eye.1 to Ball 4:up", "sew Eye.2 to Ball 4:down"].join("\n"));
  await expect(problems).toContainText(["Line 9", "Line 10"]);
  // A wrong count holds the side back until the author corrects it, although
  // both patterns draw the same toy.
  await page.getByLabel("Pattern").fill(pattern.replace("inc x6", "inc x6 (13)"));
  await expect(problems).toHaveText([/^Line 3 /]);
  await page.getByLabel("Pattern").fill(pattern);
  await expect(problems).toHaveText([/^Line 9 /]);
  await page.addInitScript(() => {
    HTMLCanvasElement.prototype.getContext = () => null;
  });
  await page.goto("about:blank");
  await page.goto(address() + await patternToHash(pattern));
  await expect(problems).toHaveCount(1);
});

test("a handle that does not reach both of its places is a problem", async ({ page }) => {
  // The seams do not name a side, but only the whole toy tells the distance.
  const lines = ["piece Cup", "1: 24 sc in mc", "2-20: sc around", "piece Handle", "1: 6 sc in mc"];
  const seams = ["sew Handle 1 to Cup 17:1", "sew Handle to Cup 5:1"];
  await page.goto(address() + await patternToHash([...lines, "2-5: sc around", ...seams].join("\n")));
  const problems = page.locator("[data-crochet-problems] button");
  await expect(problems).toHaveText([/^Line 8 Handle is too short to reach from its first place to this place on Cup\./]);
  await page.getByLabel("Pattern").fill([...lines, "2-18: sc around", ...seams].join("\n"));
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
});

test("a line without an effect is a problem, whatever the page draws", async ({ page }) => {
  const lines = ["piece Cup", "1: 12 sc in mc", "2-9: sc around", "piece Ear", "1: 6 sc in mc", "2-4: sc around", "top Cup 1"];
  await page.goto(address() + await patternToHash([...lines, "sew Ear to Cup 1", "sew Cup to Ear"].join("\n")));
  const problems = page.locator("[data-crochet-problems] button");
  await expect(problems).toHaveText([/^Line 9 Other seams already join Cup to Ear/]);
  await expect(page.locator("[data-crochet-canvas]")).toBeVisible();
  await page.getByLabel("Piece", { exact: true }).selectOption("Ear");
  await page.getByLabel("Pattern").fill([...lines, "front Cup 1"].join("\n"));
  await expect(problems).toHaveText([/^Line 8 The top line and the front line name places that face the same way/]);
  // The line moves, but the toy is the same.
  await typeAfter(page, "piece Cup", "\n");
  await expect(problems).toHaveText([/^Line 9 The top line/]);
  await page.getByLabel("Pattern").fill([...lines, "front Ear 3:1"].join("\n"));
  await expect(problems).toHaveText([/^Line 8 The front line has no effect, because no seam joins Ear to Cup\./]);
  await page.getByLabel("Pattern").fill([...lines, "front Cup 5:1", "sew Ear to Cup 1"].join("\n"));
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
});

test("the top and the front of a single piece can name different copies", async ({ page }) => {
  // The page draws one copy, and both lines turn it.
  const lines = ["piece Ear x2", "1: 6 sc in mc", "2-4: sc around", "top Ear.1 1"];
  await page.goto(address() + await patternToHash([...lines, "front Ear.2 1"].join("\n")));
  const problems = page.locator("[data-crochet-problems] button");
  await expect(problems).toHaveText([/^Line 5 The top line and the front line/]);
  await page.getByLabel("Pattern").fill([...lines, "front Ear.2 3:1"].join("\n"));
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
  await expect(problems).toHaveCount(0);
});

test("a damaged link and markup in a pattern do no harm", async ({ page }) => {
  await page.goto(`${address()}#p=AAAA`);
  await expect(page.getByText("This link is damaged")).toBeVisible();
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
  await page.getByLabel("Pattern").fill('</textarea><img src="x">');
  await expect(page.locator("[data-crochet-summary]")).toHaveText("1 problem in the pattern.");
  await expect(page.locator("[data-crochet] img")).toHaveCount(0);
});

/** Counts the pixels of the model by their color, the ones near the edge of
 *  the canvas, and the rows where the left outline of the model turns back.
 *  Another page decodes the
 *  screenshot, because the policy of the crochet page blocks data URLs.
 *  @param {import("@playwright/test").Page} page */
async function modelPixels(page) {
  const png = await page.locator("[data-crochet-canvas]").screenshot();
  const reader = await page.context().newPage();
  const counts = await reader.evaluate(async (base64) => {
    const image = new Image();
    image.src = `data:image/png;base64,${base64}`;
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = image.width;
    canvas.height = image.height;
    const context = /** @type {CanvasRenderingContext2D} */ (canvas.getContext("2d"));
    context.drawImage(image, 0, 0);
    const { data } = context.getImageData(0, 0, canvas.width, canvas.height);
    const found = { red: 0, blue: 0, left: 0, right: 0, high: 0, low: 0, edge: 0, turns: 0 };
    /** @type {number[]} */
    const outline = [];
    for (let i = 0; i < data.length; i += 4) {
      const [r = 0, , b = 0] = data.subarray(i, i + 3);
      const x = (i / 4) % canvas.width;
      const y = Math.floor(i / 4 / canvas.width);
      // The focus ring along the edge has a color, too.
      const margin = Math.min(x, y, canvas.width - 1 - x, canvas.height - 1 - y);
      if (margin < 4) continue;
      if (Math.abs(r - b) < 60) continue;
      if (margin < 8) found.edge++;
      if (r > b) found.red++;
      else found.blue++;
      if (x < canvas.width / 2) found.left++;
      else found.right++;
      if (y < canvas.height / 2) found.high++;
      else found.low++;
      outline[y] ??= x;
    }
    const edge = outline.filter((x) => x !== undefined);
    const steps = edge.slice(1).map((x, i) => x - (edge[i] ?? x));
    found.turns = steps.filter((step, i) => step * (steps[i - 1] ?? 0) < 0).length;
    return found;
  }, png.toString("base64"));
  await reader.close();
  return counts;
}

const TWO_COLORS = "piece Ball @#e01010\n1: 6 sc in mc\n2: inc x6\n3: @#1010e0 sc around\npiece Cone @#1010e0\n1: 6 sc in mc\n2: inc x6\n";

test("the page draws the chosen piece in its colors", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill(TWO_COLORS);
  const piece = page.getByLabel("Piece", { exact: true });
  await expect(piece.locator("option")).toHaveText(["Ball", "Cone"]);
  await expect(page.getByRole("application", { name: "3D model of Ball, 3 rounds, 30 stitches" })).toBeVisible();
  await expect.poll(async () => {
    const { red, blue } = await modelPixels(page);
    return red > 1000 && blue > 1000;
  }).toBe(true);
  await piece.selectOption("Cone");
  await expect(page.getByRole("application", { name: "3D model of Cone" })).toBeVisible();
  await expect.poll(async () => (await modelPixels(page)).red).toBe(0);
  // An edit to the other piece does not change the choice.
  await page.getByLabel("Pattern").fill(`${TWO_COLORS}piece Last\n1: 6 sc in mc`);
  await expect(piece).toHaveValue("Cone");
});

test("the page draws the whole toy when a seam joins its pieces", async ({ page }) => {
  await page.goto(address());
  const piece = page.getByLabel("Piece", { exact: true });
  await expect(piece.locator("option")).toHaveText(["Whole toy", "Stem", "Cap", "Spot"]);
  await expect(piece.locator("option:checked")).toHaveText("Whole toy");
  await expect(page.getByRole("application", { name: "3D model of the whole toy, 5 pieces, 474 stitches" })).toBeVisible();

  // The ball is red, and the cone on it is blue.
  const toy = `${TWO_COLORS.replace("3: @#1010e0 sc", "3: sc")}sew Cone to Ball 1 up`;
  await page.getByLabel("Pattern").fill(toy);
  await expect.poll(async () => {
    const { red, blue } = await modelPixels(page);
    return red > 1000 && blue > 1000;
  }).toBe(true);
  await piece.selectOption("Ball");
  await expect.poll(async () => (await modelPixels(page)).blue).toBe(0);
  await expect(page.getByRole("application", { name: "3D model of Ball" })).toBeVisible();
  await piece.selectOption("Whole toy");
  await expect.poll(async () => (await modelPixels(page)).blue).toBeGreaterThan(1000);

  // The toy returns after an edit that breaks its seam for a moment.
  const canvas = page.locator("[data-crochet-canvas]");
  await typeAfter(page, "sew Cone to Ball", " x");
  await expect(piece).toHaveValue("Ball");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Backspace");
  await expect(piece.locator("option:checked")).toHaveText("Whole toy");

  // A pose moves the cone.
  const before = await canvas.screenshot();
  await typeAfter(page, "Ball 1 up", " right 80");
  await expect.poll(async () => before.equals(await canvas.screenshot())).toBe(false);
});

test("the yarn changes the model, and the link keeps it", async ({ page, context }) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.goto(address());
  const yarn = page.getByLabel("Yarn", { exact: true });
  await expect(yarn.locator("option")).toHaveText(["Worsted", "Chenille"]);
  await expect(yarn).toHaveValue("worsted");
  await page.getByLabel("Pattern").fill("piece Ball @#e01010\n1: 6 sc in mc\n2: inc x6");
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1000);
  const canvas = page.locator("[data-crochet-canvas]");
  // The focus moves first, so that only the yarn changes the picture.
  await yarn.focus();
  const worsted = await canvas.screenshot();
  await yarn.selectOption("chenille");
  await expect.poll(async () => worsted.equals(await canvas.screenshot())).toBe(false);
  await expect(page).toHaveURL(/#p=[\w-]+&yarn=chenille$/);
  await page.getByRole("button", { name: "Copy link" }).click();
  await expect(page.getByText("Link copied")).toBeVisible();
  const link = await page.evaluate(() => navigator.clipboard.readText());

  const other = await context.newPage();
  await other.goto(link);
  await expect(other.getByLabel("Yarn", { exact: true })).toHaveValue("chenille");
  await expect(other.getByLabel("Pattern")).toHaveValue(/^piece Ball/);
  // An edit keeps the yarn.
  await other.getByLabel("Pattern").fill("piece Cone\n1: 6 sc in mc");
  await expect(other).not.toHaveURL(link);
  await expect(other).toHaveURL(/&yarn=chenille$/);

  await yarn.selectOption("worsted");
  await expect(page).toHaveURL(/#p=[\w-]+$/);
  await expect.poll(async () => worsted.equals(await canvas.screenshot())).toBe(true);
});

test("a large piece looks fuzzy in chenille from a distance", async ({ page }) => {
  // The piece has more than 500 stitches, so it does not get the finest mesh.
  const rounds = Array.from({ length: 7 }, (_, i) => `${i + 2}: ${i ? `(${i} sc, inc) x6` : "inc x6"}`);
  const link = await patternToHash(["piece Dome @#e01010", "1: 6 sc in mc", ...rounds, "9-16: sc around"].join("\n"));
  await page.goto(`${address()}${link}`);
  await expect(page.getByRole("application", { name: "600 stitches" })).toBeVisible();
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1000);
  const { turns } = await modelPixels(page);
  await page.getByLabel("Yarn", { exact: true }).selectOption("chenille");
  await expect.poll(async () => (await modelPixels(page)).turns).toBeGreaterThan(turns + 15);
});

test("the example keeps its yarn, and Back returns to worsted", async ({ page }) => {
  await page.goto(address());
  const yarn = page.getByLabel("Yarn", { exact: true });
  const link = await patternToHash("piece One\n1: 6 sc in mc", "chenille");
  await page.evaluate((hash) => { location.href = hash; }, link);
  await expect(yarn).toHaveValue("chenille");
  await page.goBack();
  await expect(yarn).toHaveValue("worsted");
  await yarn.selectOption("chenille");
  await expect(page).toHaveURL(/&yarn=chenille$/);
  const example = page.url();
  await page.evaluate(() => { location.hash = "up-main"; });
  await expect(page).toHaveURL(example);
  await expect(page.getByLabel("Pattern")).toHaveValue(/^\/\/ A toadstool/);
});

/** Types text after the first place in the pattern that holds the mark, one
 *  character at a time.
 *  @param {import("@playwright/test").Page} page @param {string} mark @param {string} text */
async function typeAfter(page, mark, text) {
  await page.getByLabel("Pattern").evaluate((el, after) => {
    const area = /** @type {HTMLTextAreaElement} */ (el);
    const at = area.value.indexOf(after) + after.length;
    area.focus();
    area.setSelectionRange(at, at);
  }, mark);
  await page.keyboard.type(text);
}

test("the model keeps the chosen piece while its line changes", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill(TWO_COLORS);
  const piece = page.getByLabel("Piece", { exact: true });
  await piece.selectOption("Cone");
  await typeAfter(page, "piece Cone @#1010e0", " stu");
  await expect(page.locator("[data-crochet-summary]")).toContainText("problem");
  await expect(piece).toHaveValue("Ball");
  await page.keyboard.type("ff 40%");
  await expect(piece).toHaveValue("Cone");
  // A line above the piece moves it, and then the name changes.
  await typeAfter(page, "3: @#1010e0 sc around", "\n4: sc around");
  await expect(piece).toHaveValue("Cone");
  await typeAfter(page, "piece Cone", "s");
  await expect(piece).toHaveValue("Cones");
  await expect(page.getByRole("application", { name: "3D model of Cones" })).toBeVisible();

  // Another pattern starts at its first piece.
  const link = await patternToHash("piece One\n1: 6 sc in mc\n2: inc x6\n3-4: sc around\n5: sc around\npiece Two\n1: 6 sc in mc");
  await page.evaluate((hash) => { location.href = hash; }, link);
  await expect(piece).toHaveValue("One");
});

test("the model keeps the chosen copy through a new name", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece Spike x2 @#f00 @#00f\n1: 6 sc in mc");
  const piece = page.getByLabel("Piece", { exact: true });
  await piece.selectOption("Spike.2");
  await typeAfter(page, "piece Spike", "s");
  await expect(piece).toHaveValue("Spikes.2");
});

test("the page prints the pattern without the model", async ({ page }) => {
  await page.goto(address());
  const canvas = page.locator("[data-crochet-canvas]");
  await expect(canvas).toBeVisible();
  await page.emulateMedia({ media: "print" });
  await expect(canvas).toBeHidden();
  await expect(page.getByLabel("Pattern")).toBeVisible();
  // Browsers without field-sizing print the text area at this height.
  await expect(page.getByLabel("Pattern")).not.toHaveCSS("min-height", "0px");
  // A box that scrolls loses its last rows after a page break.
  await expect(page.locator(".cro-result-body")).toHaveCSS("overflow", "visible");
  for (const splitter of await page.locator("[data-crochet-split]").all()) await expect(splitter).toBeHidden();
  // The split of the screen does not divide the paper.
  const width = (/** @type {string} */ selector) => page.locator(selector).evaluate((el) => el.clientWidth);
  expect(await width(".cro-editor")).toBe(await width(".cro-tool"));
});

test("copies in other colors get their own model", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece Leg x2\n1: 6 sc in mc\npiece Spike x2 @#f00 @#00f\n1: 6 sc in mc\npiece Empty");
  await expect(page.getByLabel("Piece", { exact: true }).locator("option")).toHaveText(["Leg", "Spike.1", "Spike.2"]);
});

// The first half of each round is red, so a turn moves the red side.
const HALF_RED = "piece Ball\n1: @#e01010 6 sc, @#eeeeee 6 sc in mc\n2: @#e01010 (sc, inc) x3, @#eeeeee (sc, inc) x3\n3-6: @#e01010 9 sc, @#eeeeee 9 sc";

/** How far the red side of HALF_RED lies to the right, from -1 to 1.
 *  @param {import("@playwright/test").Page} page */
async function redSide(page) {
  const { left, right } = await modelPixels(page);
  return (right - left) / (left + right);
}

// Rounds 1 to 6 have the color of the piece, and round 1 is up without a top
// line.
const TWO_HALVES = "1: 6 sc in mc\n2: inc x6\n3: (sc, inc) x6\n4-6: sc around\n7-12: @#eeeeee sc around";

/** The color of the first rounds of TWO_HALVES, and the half of the canvas
 *  that they are in.
 *  @param {import("@playwright/test").Page} page */
async function startOf(page) {
  const { red, blue, high, low } = await modelPixels(page);
  if (high + low < 1000) return "no color";
  return `${red > blue ? "red" : "blue"} ${high > low ? "up" : "down"}`;
}

test("the top line turns a pattern without a seam", async ({ page }) => {
  await page.goto(address());
  const pattern = page.getByLabel("Pattern");
  const ball = `piece Ball @#e01010\n${TWO_HALVES}`;
  await pattern.fill(`${ball}\ntop Ball 12`);
  await expect.poll(() => startOf(page)).toBe("red down");
  await pattern.fill(`${ball}\ntop Ball 1`);
  await expect.poll(() => startOf(page)).toBe("red up");
});

test("the top line turns every copy of a single piece", async ({ page }) => {
  await page.goto(address());
  const pattern = page.getByLabel("Pattern");
  const piece = page.getByLabel("Piece", { exact: true });
  const model = (/** @type {string} */ name) => page.getByRole("application", { name: `3D model of ${name},` });
  await pattern.fill(`piece Ball x2 @#e01010\n${TWO_HALVES}\ntop Ball.1 12`);
  await expect(piece.locator("option")).toHaveText(["Ball"]);
  await expect(model("Ball")).toBeVisible();
  await expect.poll(() => startOf(page)).toBe("red down");
  await pattern.fill(`piece Ball x2 @#e01010 @#1010e0\n${TWO_HALVES}\ntop Ball.2 12`);
  await expect(piece.locator("option")).toHaveText(["Ball.1", "Ball.2"]);
  await expect(model("Ball.1")).toBeVisible();
  await expect.poll(() => startOf(page)).toBe("red down");
  await piece.selectOption("Ball.2");
  await expect(model("Ball.2")).toBeVisible();
  await expect.poll(() => startOf(page)).toBe("blue down");
});

test("the front line turns a pattern without a seam", async ({ page }) => {
  await page.goto(address());
  const pattern = page.getByLabel("Pattern");
  const red = async () => (await modelPixels(page)).red;
  // Stitches 1 to 9 are red.
  await pattern.fill(`${HALF_RED}\nfront Ball 4:14`);
  await expect(page.getByRole("application", { name: "3D model of Ball" })).toBeVisible();
  const behind = await red();
  // The line of one copy turns the copy that the page draws.
  await pattern.fill(`${HALF_RED.replace("Ball", "Ball x2")}\nfront Ball.2 4:5`);
  await expect.poll(red).toBeGreaterThan(2 * behind + 1000);
});

test("a seam from the last round to round 1 closes a tube into a ring", async ({ page }) => {
  await page.goto(address());
  const pattern = page.getByLabel("Pattern");
  const summary = page.locator("[data-crochet-summary]");
  const red = async () => (await modelPixels(page)).red;
  const tube = "piece Wreath @#e01010\n1: 8 sc in mc\n2-40: sc around";
  await pattern.fill(tube);
  await expect(page.getByRole("application", { name: "3D model of Wreath" })).toBeVisible();
  const open = await red();
  expect(open).toBeGreaterThan(1000);
  // The ring is much shorter than the tube, so the page draws it larger.
  await pattern.fill(`${tube}\nsew Wreath to Wreath 1`);
  await expect.poll(red).toBeGreaterThan(2 * open);
  await expect(summary).toContainText("Every round fits.");
  // A single piece is the whole toy, so the seam does not add an entry.
  await expect(page.getByLabel("Piece", { exact: true }).locator("option")).toHaveText(["Wreath"]);
  await pattern.fill(`${tube}\nsew Wreath to Wreath 2`);
  await expect(summary).toHaveText("1 problem in the pattern.");
});

test("the menu offers the whole toy when a top or a front line turns several pieces", async ({ page }) => {
  await page.goto(address());
  const pattern = page.getByLabel("Pattern");
  const options = page.getByLabel("Piece", { exact: true }).locator("option");
  await pattern.fill(`${TWO_COLORS}top Ball 3`);
  await expect(options).toHaveText(["Whole toy", "Ball", "Cone"]);
  await expect(page.getByRole("application", { name: "3D model of the whole toy, 2 pieces" })).toBeVisible();
  // A single piece is the whole toy, so the menu does not list it twice.
  await pattern.fill(`${HALF_RED}\ntop Ball 6\npiece Empty`);
  await expect(options).toHaveText(["Ball"]);
  await pattern.fill(`${TWO_COLORS}front Ball 3`);
  await expect(options).toHaveText(["Whole toy", "Ball", "Cone"]);
});

/** @param {import("@playwright/test").Page} page */
const scrollTop = (page) => page.evaluate(() => document.querySelector(".cro-scroll")?.scrollTop ?? 0);

test("the model turns and zooms by pointer, keyboard, and button", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill(HALF_RED);
  const canvas = page.getByRole("application");
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1000);
  const start = await redSide(page);

  const box = /** @type {{ x: number, y: number, width: number, height: number }} */ (await canvas.boundingBox());
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + 120, box.y + box.height / 2, { steps: 4 });
  await page.mouse.up();
  await expect.poll(() => redSide(page)).not.toBeCloseTo(start, 1);

  await page.getByRole("button", { name: "Reset the view" }).click();
  await expect.poll(() => redSide(page)).toBeCloseTo(start, 2);
  const size = (await modelPixels(page)).red;
  await page.getByRole("button", { name: "Zoom in" }).click();
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1.3 * size);
  await page.getByRole("button", { name: "Zoom out" }).click();
  await expect.poll(async () => (await modelPixels(page)).red / size).toBeCloseTo(1, 1);

  await canvas.focus();
  for (let i = 0; i < 4; i++) await page.keyboard.press("ArrowRight");
  await expect.poll(() => redSide(page)).not.toBeCloseTo(start, 1);
  await page.keyboard.press("0");
  await expect.poll(() => redSide(page)).toBeCloseTo(start, 2);
  await page.keyboard.press("+");
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1.3 * size);
});

test("the wheel scrolls past the model until a click selects it", async ({ page }) => {
  // The panes do not fit into a short window.
  await page.setViewportSize({ width: 1280, height: 480 });
  await page.goto(address());
  const canvas = page.getByRole("application");
  const scrolled = () => scrollTop(page);
  // The hover can scroll the model into view first.
  await canvas.hover();
  const start = await scrolled();
  await page.mouse.wheel(0, 50);
  await expect.poll(scrolled).toBe(start + 50);
  await page.getByLabel("Pattern").fill("piece Ball @#e01010\n1: 6 sc in mc\n2: inc x6");
  await canvas.click();
  const size = (await modelPixels(page)).red;
  const before = await scrolled();
  await page.mouse.wheel(0, -200);
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1.3 * size);
  await page.mouse.wheel(0, 200);
  await expect.poll(async () => (await modelPixels(page)).red / size).toBeCloseTo(1, 1);
  expect(await scrolled()).toBe(before);
});

test("a touchpad pinch zooms the model without a click", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece Ball @#e01010\n1: 6 sc in mc\n2: inc x6");
  const canvas = page.getByRole("application");
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1000);
  const size = (await modelPixels(page)).red;
  await canvas.hover();
  await expect(canvas).not.toBeFocused();
  const before = await scrollTop(page);
  // Browsers report the pinch as a wheel event with Ctrl.
  await page.keyboard.down("Control");
  await page.mouse.wheel(0, -40);
  await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1.3 * size);
  await page.mouse.wheel(0, 40);
  await expect.poll(async () => (await modelPixels(page)).red / size).toBeCloseTo(1, 1);
  await page.keyboard.up("Control");
  expect(await scrollTop(page)).toBe(before);
});

test.describe("on a tablet", () => {
  test.use({ viewport: { width: 1180, height: 820 }, hasTouch: true, isMobile: true });

  test("a finger drags the splitters", async ({ page }) => {
    await page.goto(address());
    const { columns, rows, model, editor } = splitters(page);
    const cdp = await page.context().newCDPSession(page);
    for (const { splitter, size, dx, dy } of [
      { splitter: columns, size: model, dx: -80, dy: 0 },
      { splitter: rows, size: editor, dx: 0, dy: -80 },
    ]) {
      const start = await size();
      const box = await splitter.boundingBox();
      if (!box) throw new Error("The splitter has no box.");
      const x = box.x + box.width / 2;
      const y = box.y + box.height / 2;
      for (let i = 0; i <= 8; i++) {
        await cdp.send("Input.dispatchTouchEvent", {
          type: i === 0 ? "touchStart" : "touchMove",
          touchPoints: [{ x: x + (dx * i) / 8, y: y + (dy * i) / 8 }],
        });
      }
      await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
      await expect.poll(size).toBeCloseTo(start - 80, 0);
    }
    await expectPanesFillWindow(page);
  });
});

test.describe("on a phone", () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test("the panes stack without splitters", async ({ page }) => {
    await page.goto(address());
    await expect(page.getByRole("application")).toBeVisible();
    const found = page.locator("[data-crochet-split]");
    await expect(found).toHaveCount(2);
    for (const splitter of await found.all()) await expect(splitter).toBeHidden();
  });

  test("one finger turns the model or scrolls the page, and two fingers zoom", async ({ page }) => {
    await page.goto(address());
    await page.getByLabel("Pattern").fill(HALF_RED);
    await page.locator(".cro-scroll").evaluate((el) => el.scrollTo(0, 0));
    await expect.poll(async () => (await modelPixels(page)).red).toBeGreaterThan(1000);
    const start = await redSide(page);
    const canvas = page.getByRole("application");
    // The browser cancels the pointers of a gesture that it takes over.
    await canvas.evaluate((el) => {
      el.addEventListener("pointercancel", () => { el.dataset.canceled = "true"; });
    });
    const box = await canvas.boundingBox();
    if (!box) throw new Error("The model has no box.");
    const x = box.x + box.width / 2;
    const y = box.y + box.height / 2;
    const cdp = await page.context().newCDPSession(page);
    /** Moves the fingers from their first points to their last.
     *  @param {{ from: [number, number], to: [number, number] }[]} fingers */
    const touch = async (...fingers) => {
      const steps = 8;
      for (let i = 0; i <= steps; i++) {
        await cdp.send("Input.dispatchTouchEvent", {
          type: i === 0 ? "touchStart" : "touchMove",
          touchPoints: fingers.map(({ from, to }, id) => ({
            id,
            x: from[0] + ((to[0] - from[0]) * i) / steps,
            y: from[1] + ((to[1] - from[1]) * i) / steps,
          })),
        });
      }
      await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
    };

    await touch({ from: [x - 60, y], to: [x + 60, y + 8] });
    await expect.poll(() => redSide(page)).not.toBeCloseTo(start, 1);

    // A piece in one color grows in view with the zoom.
    await page.getByLabel("Pattern").fill("piece Ball @#1010e0\n1: 6 sc in mc\n2: inc x6");
    await page.locator(".cro-scroll").evaluate((el) => el.scrollTo(0, 0));
    await expect.poll(async () => (await modelPixels(page)).red).toBe(0);
    const size = (await modelPixels(page)).blue;
    expect(size).toBeGreaterThan(1000);
    await touch({ from: [x - 40, y], to: [x - 60, y] }, { from: [x + 40, y], to: [x + 60, y] });
    await expect.poll(async () => (await modelPixels(page)).blue).toBeGreaterThan(1.3 * size);
    expect(await scrollTop(page)).toBe(0);
    await expect(canvas).not.toHaveAttribute("data-canceled");

    await touch({ from: [x, y + 80], to: [x, y - 80] });
    await expect.poll(() => scrollTop(page)).toBeGreaterThan(50);
  });
});

test.describe("on a small phone", () => {
  test.use({ viewport: { width: 320, height: 640 }, hasTouch: true, isMobile: true });

  test("a tap copies the instructions, and the bar has room for the buttons", async ({ page, context }) => {
    await context.grantPermissions(["clipboard-read", "clipboard-write"]);
    await page.goto(address());
    await page.getByRole("button", { name: "Copy instructions" }).tap();
    await expect(page.getByText("Instructions copied")).toBeInViewport();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(PROMPT);
    const bar = page.locator(".cro-editor .cro-bar");
    expect(await bar.evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(0);
  });

  test("the menus show the whole names of the piece and the yarn", async ({ page }) => {
    await page.goto(address());
    await page.getByLabel("Pattern").fill("piece RightArm\n1: 6 sc in mc");
    for (const name of ["Piece", "Yarn"]) {
      const menu = page.getByLabel(name, { exact: true });
      await expect(menu).toBeVisible();
      const widths = await menu.evaluate((el) => {
        const free = /** @type {HTMLElement} */ (el.cloneNode(true));
        free.style.position = "absolute";
        el.after(free);
        const natural = free.getBoundingClientRect().width;
        free.remove();
        return { shown: el.getBoundingClientRect().width, natural };
      });
      expect(widths.shown).toBeCloseTo(widths.natural, 0);
    }
    const bar = page.locator(".cro-model .cro-bar");
    expect(await bar.evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(0);
  });
});

test("a pattern without a round has a hint in place of the model", async ({ page }) => {
  await page.goto(address());
  await page.getByLabel("Pattern").fill("piece Ball");
  await expect(page.getByText("The model appears after the first round of a piece.")).toBeVisible();
  await expect(page.getByRole("application")).toBeHidden();
  await expect(page.locator("[data-crochet-yarn]")).toBeHidden();
  await expect(page.getByRole("button", { name: "Zoom in" })).toBeHidden();
});

test("the page checks a pattern without WebGL", async ({ page }) => {
  await page.addInitScript(() => {
    HTMLCanvasElement.prototype.getContext = () => null;
  });
  await page.goto(address());
  await expect(page.getByText("This browser cannot draw the model")).toBeVisible();
  await expect(page.locator("[data-crochet-yarn]")).toBeHidden();
  await expect(page.locator("[data-crochet-summary]")).toContainText("Every round fits.");
});

test("only the crochet page loads Three.js, with its licence notice", () => {
  const scripts = readdirSync(join(out, "js"));
  const holders = scripts.filter((name) => readFileSync(join(out, "js", name), "utf8").includes("Three.js Authors"));
  expect(holders).toHaveLength(1);
  const [bundle = ""] = holders;
  expect(bundle).toMatch(/^crochet\./);
  expect(readFileSync(join(out, "js", bundle), "utf8")).toContain("SPDX-License-Identifier: MIT");
  const pages = readdirSync(out, { recursive: true, encoding: "utf8" })
    .filter((name) => name.endsWith(".html") && readFileSync(join(out, name), "utf8").includes(bundle));
  expect(pages).toEqual([join("crochet", "index.html")]);
});

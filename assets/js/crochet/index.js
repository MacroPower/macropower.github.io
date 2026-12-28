// The crochet page. The text area holds the pattern, the parser checks it
// on every change, and the fragment of the URL keeps it. The pattern can
// come from the link of a stranger, so the page never parses its text as
// HTML. The page writes that text only as text, as form values, and as the
// label of the canvas. viewer.js draws the whole toy or one of its pieces.

import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { hashToPattern, hashToYarn, LinkError, patternToHash } from "./link.js";
import { parsePattern } from "./notation.js";
import { installSplitter } from "./split.js";
import { createViewer, ZOOM_STEP } from "./viewer.js";
import { DEFAULT_YARN, isYarn, YARNS } from "./yarn.js";

/**
 * @typedef {import("./notation.js").Pattern} Pattern
 * @typedef {import("./notation.js").Piece} Piece
 * @typedef {import("./assembly.js").Toy} Toy
 * @typedef {import("./yarn.js").YarnName} YarnName
 */

/** The most problems that the page lists. */
const MAX_LISTED = 50;
/** How long the page waits after a key before it updates the URL, in
 *  milliseconds. Safari refuses more than 100 updates in 30 seconds. */
const LINK_DELAY = 400;

const root = document.querySelector("[data-crochet]");
if (root instanceof HTMLElement) start(root);

/** @param {HTMLElement} root */
function start(root) {
  const text = /** @type {HTMLTextAreaElement} */ (find("[data-crochet-text]"));
  const copy = /** @type {HTMLButtonElement} */ (find("[data-crochet-copy]"));
  const teach = /** @type {HTMLButtonElement} */ (find("[data-crochet-teach]"));
  const prompt = /** @type {HTMLTextAreaElement} */ (find("[data-crochet-prompt]"));
  const share = find("[data-crochet-share]");
  const summary = find("[data-crochet-summary]");
  const problems = find("[data-crochet-problems]");
  const pieces = find("[data-crochet-pieces]");
  const canvas = /** @type {HTMLCanvasElement} */ (find("[data-crochet-canvas]"));
  const choice = /** @type {HTMLSelectElement} */ (find("[data-crochet-piece]"));
  const yarns = /** @type {HTMLSelectElement} */ (find("[data-crochet-yarn]"));
  const note = find("[data-crochet-note]");
  const views = /** @type {NodeListOf<HTMLButtonElement>} */ (root.querySelectorAll("[data-crochet-view]"));
  const splitters = /** @type {NodeListOf<HTMLElement>} */ (root.querySelectorAll("[data-crochet-split]"));
  const example = text.defaultValue;
  const viewer = createViewer(canvas);
  /** @type {Pattern} */
  let pattern = parsePattern("");
  // The entries of the menu, where null stands for the whole toy.
  /** @type {(Piece | null)[]} */
  let shown = [];
  // The yarn and the model on the canvas as JSON without line numbers, so
  // that an edit to another part of the pattern does not build it again.
  let drawn = "";
  // The last whole toy and its pattern, as JSON without line numbers.
  /** @type {{ source: string, toy: Toy | null }} */
  let built = { source: "", toy: null };
  // The entry that the visitor picked, or null for the first one. An edit
  // can take the piece out of the pattern for a moment, so the select alone
  // forgets the pick.
  /** @type {{ name: string, copy: number, line: number } | null} */
  let picked = null;

  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let timer;
  // Every load and every update of the link takes the next number, and a
  // slow one stops when its number is no longer the last.
  let turn = 0;
  // The fragment that the page last read or wrote. The browser changes
  // location.hash before it sends the hashchange event, so another value
  // there belongs to a link that load has yet to read.
  let known = location.hash;

  text.addEventListener("input", () => {
    show();
    queueLink();
  });
  copy.addEventListener("click", () => void copyLink());
  teach.addEventListener("click", () => void copyPrompt());
  prompt.addEventListener("blur", () => {
    prompt.hidden = true;
    share.textContent = "";
  });
  problems.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest("button") : null;
    if (button) selectLine(Number(button.value));
  });
  choice.addEventListener("change", () => {
    const piece = shown[choice.selectedIndex];
    picked = piece ? { name: choice.value, copy: piece.copy, line: piece.line } : null;
    showModel();
  });
  yarns.replaceChildren(...Object.entries(YARNS).map(([name, { label }]) => new Option(label, name)));
  yarns.value = DEFAULT_YARN;
  yarns.addEventListener("change", () => {
    showModel();
    queueLink();
  });
  for (const button of views) {
    button.addEventListener("click", () => {
      const action = button.dataset.crochetView;
      if (action === "reset") viewer?.reset();
      else viewer?.zoomBy(action === "in" ? ZOOM_STEP : 1 / ZOOM_STEP);
    });
  }
  for (const splitter of splitters) installSplitter(splitter, root);
  window.addEventListener("hashchange", () => void load());
  copy.hidden = teach.hidden = false;
  text.value = example;
  show();
  void load();

  /** @param {string} selector @returns {HTMLElement} */
  function find(selector) {
    const el = /** @type {HTMLElement | null} */ (root.querySelector(selector));
    if (!el) throw new Error(`The crochet page has no ${selector}.`);
    return el;
  }

  /** The chosen yarn.
   *  @returns {YarnName} */
  function yarn() {
    return isYarn(yarns.value) ? yarns.value : DEFAULT_YARN;
  }

  /** Shows the pattern of the URL in its yarn. */
  async function load() {
    const mine = ++turn;
    clearTimeout(timer);
    const hash = location.hash;
    known = hash;
    try {
      const pattern = await hashToPattern(hash);
      if (mine !== turn) return;
      if (!hash) {
        // Back can return from a shared pattern to the page without one.
        text.value = example;
        yarns.value = DEFAULT_YARN;
        picked = null;
        share.textContent = "";
        show();
        return;
      }
      if (pattern === null) {
        // Another fragment, such as the one of the skip link, replaced the
        // pattern in the URL.
        if (text.value !== example || yarn() !== DEFAULT_YARN) await updateLink();
        return;
      }
      text.value = pattern;
      yarns.value = hashToYarn(hash);
      picked = null;
      share.textContent = "";
      show();
    } catch (err) {
      if (!(err instanceof LinkError)) throw err;
      if (mine === turn) share.textContent = "This link is damaged, so its pattern cannot open.";
    }
  }

  /** Writes a change of the visitor to the URL after a short wait. */
  function queueLink() {
    share.textContent = "";
    turn++;
    clearTimeout(timer);
    timer = setTimeout(() => void updateLink(), LINK_DELAY);
  }

  /** Writes the pattern and the yarn to the URL, unless a link opened that
   *  the page has yet to read.
   *  @returns {Promise<boolean>} Whether the URL holds the pattern. */
  async function updateLink() {
    const mine = ++turn;
    clearTimeout(timer);
    timer = undefined;
    try {
      const hash = await patternToHash(text.value, yarn());
      if (mine !== turn || location.hash !== known) return false;
      if (hash !== known) replaceHash(hash);
      return true;
    } catch (err) {
      if (!(err instanceof LinkError)) throw err;
      if (mine !== turn || location.hash !== known) return false;
      // Without this, the URL keeps an older pattern than the page shows.
      replaceHash("");
      share.textContent = err.message;
      return false;
    }
  }

  /** @param {string} hash The new fragment with its #, or "" for none. */
  function replaceHash(hash) {
    // An absolute URL, because a path that starts with two slashes, such as
    // //crochet/, names a host.
    history.replaceState(history.state, "", new URL(hash, location.href));
    known = location.hash;
  }

  async function copyLink() {
    if (!(await updateLink())) return;
    try {
      await navigator.clipboard.writeText(location.href);
      share.textContent = "Link copied";
    } catch {
      share.textContent = "The browser blocked the copy. Copy the address of this page instead.";
    }
  }

  /** Copies the prompt that teaches the notation to a language model. */
  async function copyPrompt() {
    try {
      await navigator.clipboard.writeText(prompt.value);
      share.textContent = "Instructions copied";
    } catch {
      prompt.hidden = false;
      prompt.select();
      prompt.focus();
      share.textContent = "The browser blocked the copy. Copy the selected text instead.";
    }
  }

  /** Checks the pattern and shows the result. */
  function show() {
    pattern = parsePattern(text.value);
    // Only the whole toy tells whether each seam finds its places and
    // attaches a piece, and whether the top and the front line contradict each other.
    const checked = pattern.seams.length > 0 || (pattern.top && pattern.front);
    const first = pattern.pieces.find(({ rounds }) => rounds.length > 0);
    const lost = checked ? assembled(first && isSingle() ? alone(first) : pattern)?.problems ?? [] : [];
    const found = [
      ...pattern.problems,
      ...lost.map(({ seam, message }) => ({ line: (seam === null ? pattern.frontLine : pattern.seams[seam]?.line) ?? 1, message })),
    ].sort((a, b) => a.line - b.line);
    const count = found.length;
    summary.textContent = count > 0
      ? `${plural(count, "problem")} in the pattern.`
      : pattern.pieces.length > 0
        ? `Every round fits. ${plural(pattern.pieces.length, "piece")}, ${plural(pattern.stitches, "stitch", "stitches")}.`
        : 'The pattern is empty. Start with a line such as "piece Head".';

    const listed = found.slice(0, MAX_LISTED).map((problem) => {
      const button = document.createElement("button");
      button.type = "button";
      button.value = String(problem.line);
      button.append(element("span", `Line ${problem.line}`), ` ${problem.message}`);
      return element("li", button);
    });
    if (count > MAX_LISTED) listed.push(element("li", `The page lists the first ${MAX_LISTED} problems.`));
    problems.replaceChildren(...listed);
    problems.hidden = count === 0;

    // The copies of a piece share one row.
    const rows = [...pattern.pieces.entries()].filter(([, piece]) => piece.copy === 1).map(([i, piece]) => {
      const copies = pattern.pieces.slice(i, i + piece.copies);
      const name = element("th", ...[...new Set(copies.map((c) => c.color))].map(swatch), piece.name);
      name.scope = "row";
      if (piece.copies > 1) name.append(` x${piece.copies}`);
      const joined = new Set(pattern.seams
        .filter((seam) => seam.from.piece >= i && seam.from.piece < i + piece.copies)
        .map((seam) => pattern.pieces[seam.to.piece]?.name ?? ""));
      return element(
        "tr", name,
        element("td", String(piece.rounds.length)),
        element("td", String(piece.rounds.reduce((sum, round) => sum + round.count, 0))),
        element("td", `${Math.round(piece.stuffing * 100)}%`),
        element("td", [...joined].join(", ")),
      );
    });
    pieces.replaceChildren(...rows);
    const table = pieces.closest("table");
    if (table) table.hidden = rows.length === 0;
    listModels();
  }

  /** Offers the whole toy and then each piece. The toy has an entry when the
   *  pattern has a seam, or when a top or a front line turns pieces with
   *  different names. Copies in the same yarn share one entry. */
  function listModels() {
    const { pieces: all, seams, top, front } = pattern;
    /** @type {Map<string, Piece>} */
    const models = new Map();
    for (const piece of all) {
      if (piece.rounds.length === 0) continue;
      const differs = all.some((other) => other.name === piece.name && other.color !== piece.color);
      if (differs) models.set(`${piece.name}.${piece.copy}`, piece);
      else if (piece.copy === 1) models.set(piece.name, piece);
    }
    // A piece cannot have the empty name of the whole toy.
    const toy = seams.length > 0 || ((top ?? front) !== null && !isSingle());
    shown = [...(toy ? [null] : []), ...models.values()];
    const names = [...(toy ? [""] : []), ...models.keys()];
    choice.replaceChildren(...names.map((name) => new Option(name || "Whole toy", name)));
    if (picked) {
      const { name, copy, line } = picked;
      let at = names.indexOf(name);
      // A new name leaves the piece on its line.
      if (at < 0) at = shown.findIndex((piece) => piece?.line === line && piece.copy === copy);
      if (at < 0) at = shown.findIndex((piece) => piece?.line === line);
      const piece = shown[at];
      if (piece) {
        choice.selectedIndex = at;
        picked = { name: choice.value, copy, line: piece.line };
      }
    }
    showModel();
  }

  /** Assembles a pattern, unless only its lines moved after the last time. The
   *  check and the drawing share the result.
   *  @param {Pattern} whole @returns {Toy | null} */
  function assembled(whole) {
    const { pieces: all, seams, top, front, problems: unread } = whole;
    // The toy has at most one problem for each line, so the key tells which
    // seams share a line.
    const lines = seams.map(({ line }) => seams.findIndex((seam) => seam.line === line));
    const source = withoutLines([all, seams, lines, top, front, unread.length > 0]);
    if (source !== built.source) built = { source, toy: assemble(whole) };
    return built.toy;
  }

  /** Whether the pattern has no seam and only one piece with a round, which
   *  can have copies. Each copy is then a finished toy. */
  function isSingle() {
    const { pieces: all, seams } = pattern;
    return seams.length === 0 && new Set(all.filter(({ rounds }) => rounds.length > 0).map(({ name }) => name)).size === 1;
  }

  /** The pattern of one copy of a single piece. The top and the front line
   *  name one copy, and they turn every copy.
   *  @param {Piece} piece @returns {Pattern} */
  function alone(piece) {
    const { top, front } = pattern;
    return { ...pattern, pieces: [piece], top: top && { ...top, piece: 0 }, front: front && { ...front, piece: 0 } };
  }

  /** Draws the whole toy or the chosen piece. The view of a piece follows the
   *  top and the front line only when the pattern has no other piece. */
  function showModel() {
    const piece = shown[choice.selectedIndex];
    const { pieces: all, seams, top, front } = pattern;
    if (viewer) {
      const single = piece && isSingle() ? alone(piece) : null;
      const next = withoutLines([
        yarn(),
        piece === null ? { all, seams, top, front } : single ? { piece, top: single.top, front: single.front } : piece,
      ]);
      if (next !== drawn) {
        const model = piece === null ? assembled(pattern) : single ? assembled(single) : piece ? shapePiece(piece) : null;
        viewer.show(model, yarn());
      }
      drawn = next;
    }
    const visible = viewer !== null && piece !== undefined;
    canvas.hidden = !visible;
    choice.hidden = !visible;
    yarns.hidden = !visible;
    for (const button of views) button.hidden = !visible;
    note.hidden = visible;
    if (visible) {
      const label = piece
        ? `${choice.value}, ${plural(piece.rounds.length, "round")}, ${plural(piece.rounds.reduce((sum, round) => sum + round.count, 0), "stitch", "stitches")}`
        : `the whole toy, ${plural(all.length, "piece")}, ${plural(pattern.stitches, "stitch", "stitches")}`;
      canvas.setAttribute("aria-label", `3D model of ${label}`);
    } else {
      note.textContent = viewer
        ? "The model appears after the first round of a piece."
        : "This browser cannot draw the model, because WebGL is off or missing.";
    }
  }

  /** Selects a line of the pattern and scrolls to it.
   *  @param {number} line From 1. */
  function selectLine(line) {
    const lines = text.value.split("\n");
    const from = lines.slice(0, line - 1).reduce((sum, l) => sum + l.length + 1, 0);
    text.focus();
    text.setSelectionRange(from, from + (lines[line - 1]?.length ?? 0));
    const height = text.scrollHeight / lines.length;
    text.scrollTop = height * (line - 1) - text.clientHeight / 2;
    text.scrollLeft = 0;
  }
}

/**
 * @template {keyof HTMLElementTagNameMap} K
 * @param {K} tag @param {...(Node | string)} children
 * @returns {HTMLElementTagNameMap[K]}
 */
function element(tag, ...children) {
  const el = document.createElement(tag);
  el.append(...children);
  return el;
}

/** Writes a part of a pattern as JSON without line numbers, so that the page
 *  can tell whether an edit changed the part.
 *  @param {unknown} value @returns {string} */
function withoutLines(value) {
  return JSON.stringify(value, (key, part) => key === "line" ? undefined : part);
}

/** @param {string} color @returns {HTMLElement} */
function swatch(color) {
  const el = element("span");
  el.className = "cro-swatch";
  el.style.backgroundColor = color;
  return el;
}

/** @param {number} n @param {string} one @param {string} [many] */
function plural(n, one, many = `${one}s`) {
  return `${n.toLocaleString("en")} ${n === 1 ? one : many}`;
}

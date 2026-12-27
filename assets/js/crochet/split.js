// The splitters of the crochet page. Each one moves the border between the
// pane before it and the panes after it, by the window splitter pattern of
// WAI-ARIA. crochet.css holds the default split and the least sizes, and it
// keeps the proportion when the window changes its size.

/**
 * @typedef {"width" | "height"} Side
 * @typedef {{ min: number, max: number }} Limits The least and the largest
 *   share of the first pane, from 0 to 1.
 */

/** How far one arrow key moves a splitter, as a share of both panes. */
const KEY_STEP = 0.02;

/**
 * @param {number} total The room of both panes, in pixels.
 * @param {number} first The least size of the first pane.
 * @param {number} second The least size of the second pane.
 * @returns {Limits}
 */
export function shareLimits(total, first, second) {
  // Without room for both, the two limits meet, so the splitter has one
  // position.
  const room = Math.max(total, first + second);
  return { min: first / room, max: 1 - second / room };
}

/**
 * The share that a key asks for.
 * @param {string} key
 * @param {{ side: Side, rtl: boolean, now: number, limits: Limits }} state
 * @returns {number | null} Null for a key that does not move the splitter.
 */
export function shareForKey(key, { side, rtl, now, limits: { min, max } }) {
  if (key === "Home") return min;
  if (key === "End") return max;
  const [less, more] = side === "height"
    ? ["ArrowUp", "ArrowDown"]
    : rtl ? ["ArrowRight", "ArrowLeft"] : ["ArrowLeft", "ArrowRight"];
  if (key !== less && key !== more) return null;
  return Math.min(max, Math.max(min, now + (key === more ? KEY_STEP : -KEY_STEP)));
}

/**
 * Shows a splitter and lets it share the room of the area.
 * @param {HTMLElement} handle The splitter, whose aria-controls names the
 *   pane before it.
 * @param {HTMLElement} area The grid that holds the panes. Its custom
 *   properties --cro-width-1 and --cro-width-2, or --cro-height-1 and
 *   --cro-height-2, take the split. The same names with -least hold the
 *   least sizes.
 */
export function installSplitter(handle, area) {
  const side = handle.getAttribute("aria-orientation") === "vertical" ? "width" : "height";
  const found = document.getElementById(handle.getAttribute("aria-controls") ?? "");
  if (!found) throw new Error("A splitter of the crochet page has no pane.");
  const pane = found;
  const first = `--cro-${side}-1`;
  const second = `--cro-${side}-2`;
  /** The drag in progress, with the point and the size where it started.
   *  @type {{ pointer: number, at: number, size: number } | null} */
  let drag = null;
  // The share before the last move that did not start from the least size.
  // Enter returns to it from the least size. Null stands for the default.
  /** @type {number | null} */
  let last = null;

  handle.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || !event.isPrimary) return;
    remember();
    handle.setPointerCapture(event.pointerId);
    drag = { pointer: event.pointerId, at: along(event), size: size(pane) };
  });
  // Without the cancel, a drag in WebKit selects the text of the panes in
  // spite of user-select. It also moves the focus into the pattern, where the
  // next key edits the text. The cancel also stops the native focus, so the
  // handler sets the focus itself. Do not cancel pointerdown instead, because
  // the window of the page takes the focus on mousedown.
  handle.addEventListener("mousedown", (event) => {
    if (event.button !== 0) return;
    event.preventDefault();
    handle.focus({ preventScroll: true, focusVisible: false });
  });
  handle.addEventListener("pointermove", (event) => {
    if (event.pointerId !== drag?.pointer) return;
    const moved = along(event) - drag.at;
    // A click must not replace the default split with the same one.
    if (moved === 0 && size(pane) === drag.size) return;
    const { min, max } = limits();
    set(Math.min(max, Math.max(min, (drag.size + moved) / size(area))));
  });
  for (const type of /** @type {const} */ (["pointerup", "pointercancel", "lostpointercapture"])) {
    handle.addEventListener(type, (event) => {
      if (event.pointerId === drag?.pointer) drag = null;
    });
  }
  handle.addEventListener("dblclick", reset);
  handle.addEventListener("keydown", (event) => {
    if (event.ctrlKey || event.altKey || event.metaKey) return;
    // After focusVisible: false, Chromium hides the focus ring until the
    // splitter takes the focus again, so a key after a drag must do that.
    if (!handle.matches(":focus-visible")) {
      handle.blur();
      handle.focus({ preventScroll: true, focusVisible: true });
    }
    if (event.key === "0") reset();
    else if (event.key === "Enter") {
      // WAI-ARIA lets Enter collapse the pane. Here the pane shrinks to its
      // least size, so that it does not disappear.
      if (remember()) set(limits().min);
      else if (last === null) reset();
      else set(last);
    } else {
      const next = shareForKey(event.key, { side, rtl: rtl(), now: share(), limits: limits() });
      if (next === null) return;
      remember();
      set(next);
    }
    event.preventDefault();
  });

  handle.hidden = false;
  // The observer also reports each move of the splitter.
  const observer = new ResizeObserver(describe);
  observer.observe(area);
  observer.observe(pane);

  /** @param {HTMLElement} el */
  function size(el) {
    return el.getBoundingClientRect()[side];
  }

  function share() {
    return size(pane) / size(area);
  }

  /** @returns {Limits} */
  function limits() {
    const style = getComputedStyle(area);
    const least = [first, second].map((name) => Number.parseFloat(style.getPropertyValue(`${name}-least`)));
    return shareLimits(size(area), least[0] ?? 0, least[1] ?? 0);
  }

  function rtl() {
    return getComputedStyle(area).direction === "rtl";
  }

  /** How far the pointer is in the direction in which the pane grows.
   *  @param {PointerEvent} event */
  function along(event) {
    if (side === "height") return event.clientY;
    return rtl() ? -event.clientX : event.clientX;
  }

  /** @param {number} value */
  function set(value) {
    area.style.setProperty(first, `${100 * value}fr`);
    area.style.setProperty(second, `${100 * (1 - value)}fr`);
  }

  /** Keeps the position for Enter, before a move.
   *  @returns {boolean} False at the least size, which Enter must not
   *    return to. */
  function remember() {
    if (size(pane) - limits().min * size(area) <= 1) return false;
    last = share();
    return true;
  }

  function reset() {
    last = null;
    area.style.removeProperty(first);
    area.style.removeProperty(second);
  }

  function describe() {
    const { min, max } = limits();
    for (const [name, value] of /** @type {const} */ ([["min", min], ["max", max], ["now", share()]])) {
      handle.setAttribute(`aria-value${name}`, String(Math.round(100 * value)));
    }
  }
}

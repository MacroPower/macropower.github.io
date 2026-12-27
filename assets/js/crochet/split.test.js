import { describe, expect, it } from "vitest";

import { shareForKey, shareLimits } from "./split.js";

describe("shareLimits", () => {
  it("keeps the least size of each pane", () => {
    expect(shareLimits(1000, 300, 200)).toEqual({ min: 0.3, max: 0.8 });
  });

  it("leaves one position when the panes do not fit", () => {
    expect(shareLimits(400, 300, 200)).toEqual({ min: 0.6, max: 0.6 });
  });
});

describe("shareForKey", () => {
  /** @type {Parameters<typeof shareForKey>[1]} */
  const columns = { side: "width", rtl: false, now: 0.5, limits: { min: 0.3, max: 0.7 } };
  /** @type {Parameters<typeof shareForKey>[1]} */
  const rows = { ...columns, side: "height" };

  it("moves with the arrows of its axis", () => {
    expect(shareForKey("ArrowRight", columns)).toBeCloseTo(0.52);
    expect(shareForKey("ArrowLeft", columns)).toBeCloseTo(0.48);
    expect(shareForKey("ArrowDown", rows)).toBeCloseTo(0.52);
    expect(shareForKey("ArrowUp", rows)).toBeCloseTo(0.48);
  });

  it("ignores the arrows of the other axis and other keys", () => {
    for (const key of ["ArrowUp", "ArrowDown", "Tab", "a"]) expect(shareForKey(key, columns)).toBeNull();
    for (const key of ["ArrowLeft", "ArrowRight"]) expect(shareForKey(key, rows)).toBeNull();
  });

  it("mirrors only Left and Right on a right-to-left page", () => {
    expect(shareForKey("ArrowLeft", { ...columns, rtl: true })).toBeCloseTo(0.52);
    expect(shareForKey("ArrowRight", { ...columns, rtl: true })).toBeCloseTo(0.48);
    expect(shareForKey("ArrowDown", { ...rows, rtl: true })).toBeCloseTo(0.52);
  });

  it("stops at the limits", () => {
    expect(shareForKey("ArrowRight", { ...columns, now: 0.69 })).toBe(0.7);
    expect(shareForKey("ArrowLeft", { ...columns, now: 0.31 })).toBe(0.3);
    expect(shareForKey("Home", columns)).toBe(0.3);
    expect(shareForKey("End", columns)).toBe(0.7);
  });
});

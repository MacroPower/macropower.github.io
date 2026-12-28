import { describe, expect, it } from "vitest";
import { curveBetween } from "./curve.js";
import { dot, subtract, unit } from "./vector.js";

/** @typedef {import("./vector.js").Vec3} Vec3 */

/** @param {Vec3} at @param {Vec3} out @param {Vec3} [toward] */
const end = (at, out, toward = out) => ({ at, out: unit(out), toward: unit(toward) });

/** @param {import("./curve.js").Curve} curve @param {number} [count] */
const walk = (curve, count = 200) => Array.from({ length: count + 1 }, (_, i) => curve.station((curve.length * i) / count));

/** @param {Vec3 | undefined} a @param {Vec3} b */
const expectNear = (a, b) => {
  for (const axis of [0, 1, 2]) expect(a?.[axis]).toBeCloseTo(b[axis] ?? 0, 6);
};

/** @type {[string, ReturnType<typeof end>, ReturnType<typeof end>, Vec3][]} */
const CASES = [
  ["two places on one side", end([0, 8, 0], [1, 0, 0]), end([0, 0, 0], [1, 0, 0]), [0, 0, 1]],
  ["opposite sides", end([-5, 0, 0], [-1, 0, 0]), end([5, 0, 0], [1, 0, 0]), [0, 0, 1]],
  ["the two ends of an axis", end([0, 5, 0], [0, 1, 0]), end([0, -5, 0], [0, -1, 0]), [1, 0, 0]],
  ["two places that face each other", end([-5, 0, 0], [1, 0, 0]), end([5, 0, 0], [-1, 0, 0]), [0, 0, 1]],
  ["one place", end([1, 2, 3], [0, 1, 0]), end([1, 2, 3], [0, 1, 0]), [1, 0, 0]],
  ["ends that lean", end([-5, 0, 0], [-1, 0, 0], [0, 0, 1]), end([5, 0, 0], [1, 0, 0], [0, -1, 1]), [0, 0, 1]],
  ["ends that lean into the surface", end([0, 8, 0], [1, 0, 0], [-1, 0, 0]), end([0, 0, 0], [1, 0, 0], [-1, 0, 0]), [0, 0, 1]],
];

describe.each(CASES)("a curve between %s", (_, from, to, beside) => {
  it("has the length of the piece and leaves both surfaces straight", () => {
    for (const length of [16, 25, 60]) {
      const curve = curveBetween(from, to, length, beside);
      expect(curve.length).toBeCloseTo(length, 3);
      const [start, last] = [curve.station(0), curve.station(curve.length)];
      expectNear(start.at, from.at);
      expectNear(last.at, to.at);
      expectNear(start.ahead, from.out);
      expectNear(last.ahead, /** @type {Vec3} */ (to.out.map((x) => 0 - x)));
    }
  });

  it("does not jump, and its sides are at right angles to it", () => {
    const stations = walk(curveBetween(from, to, 20, beside));
    for (const [i, { at, ahead, side, bend }] of stations.entries()) {
      expect([...at, ...ahead, ...side, ...bend].every(Number.isFinite)).toBe(true);
      expect(Math.hypot(...ahead)).toBeCloseTo(1, 6);
      expect(Math.hypot(...side)).toBeCloseTo(1, 6);
      expect(dot(ahead, side)).toBeCloseTo(0, 6);
      const before = stations[i - 1];
      if (!before) continue;
      expect(Math.hypot(...subtract(at, before.at))).toBeLessThan(0.11);
      expect(dot(side, before.side)).toBeGreaterThan(0.9);
    }
  });
});

describe("a curve", () => {
  it("rises over the line between two opposite sides", () => {
    const curve = curveBetween(end([-5, 0, 0], [-1, 0, 0]), end([5, 0, 0], [1, 0, 0]), 25, [0, 0, 1]);
    const { at } = curve.station(12.5);
    expect(at[0]).toBeCloseTo(0, 1);
    expect(at[1]).toBeGreaterThan(5);
    for (const { at: [, y] } of walk(curve)) expect(y).toBeGreaterThan(-0.01);
  });

  it("is straight between two places that are as far apart as it is long", () => {
    for (const { at: [, y, z] } of walk(curveBetween(end([-5, 0, 0], [1, 0, 0]), end([5, 0, 0], [-1, 0, 0]), 10, [0, 0, 1]))) {
      expect(Math.hypot(y, z)).toBeLessThan(0.05);
    }
  });

  it("reaches both ends when it is too short", () => {
    const curve = curveBetween(end([0, 20, 0], [1, 0, 0]), end([0, 0, 0], [1, 0, 0]), 5, [0, 0, 1]);
    expect(curve.length).toBeGreaterThan(20);
    expectNear(curve.station(curve.length).at, [0, 0, 0]);
  });

  it("opens a loop at one place", () => {
    const widths = walk(curveBetween(end([0, 0, 0], [0, 1, 0]), end([0, 0, 0], [0, 1, 0]), 16, [1, 0, 0])).map(({ at }) => at[0]);
    expect(Math.max(...widths) - Math.min(...widths)).toBeGreaterThan(3);
  });

  it("continues straight past its ends", () => {
    const curve = curveBetween(end([0, 8, 0], [1, 0, 0]), end([0, 0, 0], [1, 0, 0]), 16, [0, 0, 1]);
    expectNear(curve.station(-2).at, [-2, 8, 0]);
    expectNear(curve.station(curve.length + 2).at, [-2, 0, 0]);
  });
});

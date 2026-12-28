// Checks the pieces whose two ends are sewn, such as the handle of a mug.
import { describe, expect, it } from "vitest";
import { assemble, doublySewn } from "./assembly.js";
import { MAX_PIECES, parsePattern } from "./notation.js";

/** @typedef {import("./vector.js").Vec3} Vec3 */
/** @typedef {import("./assembly.js").Toy} Toy */

const [RED, BLUE, GRAY, GREEN] = ["#ff0000", "#0000ff", "#aaaaaa", "#00ff00"];

/** @param {string[]} lines @returns {Toy} */
const draw = (...lines) => {
  const pattern = parsePattern(lines.join("\n"));
  expect(pattern.problems).toEqual([]);
  return /** @type {Toy} */ (assemble(pattern));
};

/** Draws a toy whose seams have no problem.
 *  @param {string[]} lines */
const toy = (...lines) => {
  const model = draw(...lines);
  expect(model.problems).toEqual([]);
  return model;
};

/** The feet of the stitches in one yarn, in the order of work.
 *  @param {Toy} model @param {string} color */
const feet = ({ stitches, colors }, color) => colors.flatMap((c, i) =>
  c === color ? [/** @type {Vec3} */ ([...stitches.subarray(16 * i + 12, 16 * i + 15)])] : []);

/** @param {Vec3[]} points @returns {Vec3} */
const mean = (points) => /** @type {Vec3} */ ([0, 1, 2].map((axis) => points.reduce((sum, p) => sum + (p[axis] ?? 0), 0) / points.length));

/** @param {Vec3 | undefined} a @param {Vec3 | undefined} b */
const distance = (a, b) => Math.hypot(...[0, 1, 2].map((axis) => (a?.[axis] ?? NaN) - (b?.[axis] ?? NaN)));

/** The extent of some points along an axis.
 *  @param {Vec3[]} points @param {0 | 1 | 2} axis */
const extent = (points, axis) => {
  const along = points.map((p) => p[axis]);
  return Math.max(...along) - Math.min(...along);
};

/** The middle of each edge between two rounds of 8 stitches, from the start
 *  of the piece to its end.
 *  @param {Toy} model @param {string} [color] */
const spine = (model, color = RED) => {
  const points = feet(model, color);
  return Array.from({ length: points.length / 8 }, (_, i) => mean(points.slice(8 * i, 8 * i + 8)));
};

/** @param {Vec3[]} points */
const lengthOf = (points) => points.slice(1).reduce((sum, point, i) => sum + distance(point, points[i]), 0);

/** A cup of 36 stitches that stands on its round 1.
 *  @param {string} [name] @param {string} [color] */
const cup = (name = "Cup", color = GRAY) =>
  [`piece ${name} @${color}`, "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6", "6: (4 sc, inc) x6", "7-20: sc around"];
const CUP = [...cup(), "top Cup 20", "front Cup 12:1"];
const RADIUS = 36 / (2 * Math.PI);
/** @param {number} rounds @param {string} [name] @param {string} [color] */
const handle = (rounds, name = "Handle", color = RED) => [`piece ${name} @${color}`, "1: 8 sc in mc", `2-${rounds}: sc around`];
const MUG = [...CUP, ...handle(14)];
const [UPPER, LOWER] = ["sew Handle 1 to Cup 17:right", "sew Handle to Cup 9:right"];

describe("a piece with two sewn ends", () => {
  it("bends from one place to the other", () => {
    const points = spine(toy(...MUG, UPPER, LOWER));
    const spot = ["piece Spot @#0000ff", "1: 4 sc in mc"];
    const [upper, lower] = ["17", "9"].map((round) => mean(feet(toy(...MUG, UPPER, LOWER, ...spot, `sew Spot to Cup ${round}:right`), BLUE)));
    expect(distance(points[0], upper)).toBeLessThan(1);
    expect(distance(points.at(-1), lower)).toBeLessThan(1);
    // The middle is further away from the cup than both ends.
    expect(points[7]?.[0]).toBeGreaterThan(RADIUS + 2.5);
    for (const [, , z] of points) expect(z).toBeCloseTo(0, 0);
  });

  it("keeps its length", () => {
    const [bent, straight] = [[UPPER, LOWER], [UPPER]].map((seams) => lengthOf(spine(toy(...MUG, ...seams))));
    expect((bent ?? 0) / (straight ?? 1)).toBeCloseTo(1, 1);
  });

  it("takes its two seams in any order", () => {
    const [one, two] = [[UPPER, LOWER], [LOWER, UPPER]].map((seams) => spine(toy(...MUG, ...seams)));
    for (const [i, point] of (one ?? []).entries()) expect(distance(point, two?.[i])).toBeLessThan(0.3);
  });

  it("passes over the top between opposite sides, or where its pose leads", () => {
    const basket = [...CUP, ...handle(60)];
    /** @param {string} pose */
    const bent = (pose) => spine(toy(...basket, `sew Handle 1 to Cup 18:left${pose}`, `sew Handle to Cup 18:right${pose}`));
    const [over, up, down] = ["", " up", " down"].map(bent);
    const rim = Math.max(...feet(toy(...CUP), GRAY).map((p) => p[1]));
    expect(over?.[30]?.[0]).toBeCloseTo(0, 0);
    expect(over?.[30]?.[1]).toBeGreaterThan(rim + 5);
    for (const [i, point] of (over ?? []).entries()) expect(distance(point, up?.[i])).toBeLessThan(1);
    expect(down?.[30]?.[1]).toBeLessThan(0);
  });

  it.each([
    ["a rim with an increase", 16, 24, ["6-15: sc around", "16: (4 sc, inc) x6"]],
    ["the lower half of a ball", 4, 40, ["6: (4 sc, inc) x6", "7-12: sc around", "13: (4 sc, dec) x6", "14: (3 sc, dec) x6"]],
  ])("passes over the top from %s", (_, round, rounds, wall) => {
    const basket = [...cup().slice(0, 6), ...wall, `top Cup ${wall.length > 2 ? 14 : 16}`, "front Cup 9:1"];
    const model = toy(...basket, ...handle(rounds), `sew Handle 1 to Cup ${round}:left`, `sew Handle to Cup ${round}:right`);
    const middle = spine(model)[rounds / 2];
    expect(middle?.[0]).toBeCloseTo(0, 0);
    expect(middle?.[1]).toBeGreaterThan(Math.max(...feet(model, GRAY).map((p) => p[1])) + 2);
  });

  it("stands up from a flat top", () => {
    // Both places are on one half of a lid, so the handle leads neither to
    // the middle of the lid nor past its edge.
    const lid = [...cup("Lid").slice(0, 7), "7-9: sc around", "top Lid 1", "front Lid 8:1"];
    const points = spine(toy(...lid, ...handle(14), "sew Handle 1 to Lid 4:1", "sew Handle to Lid 4:7"));
    const [start, middle, last] = [points[0], points[7], points.at(-1)];
    expect(middle?.[1]).toBeGreaterThan((start?.[1] ?? NaN) + 3);
    const [x = 0, , z = 0] = [0, 1, 2].map((axis) => (middle?.[axis] ?? NaN) - ((start?.[axis] ?? 0) + (last?.[axis] ?? 0)) / 2);
    expect(Math.hypot(x, z)).toBeLessThan(2);
  });

  it("leans one end the way that its pose names", () => {
    const [plain, up, down] = [["", ""], [" up", ""], ["", " down"]].map(([one, two]) =>
      mean(spine(toy(...CUP, ...handle(24), UPPER + one, LOWER + two)))[1]);
    expect(up).toBeGreaterThan((plain ?? NaN) + 0.5);
    expect(down).toBeLessThan((plain ?? NaN) - 0.5);
  });

  it("joins two pieces, also when a later seam places one of them", () => {
    const lines = [...CUP, ...cup("Lid", GREEN), ...handle(16), "sew Handle 1 to Cup 12:right", "sew Handle to Lid 16:right", "sew Lid to Cup"];
    const model = toy(...lines);
    // The lid sits where its own seam puts it, not at the end of the handle.
    const alone = toy(...lines.slice(0, -3), "sew Lid to Cup");
    expect(distance(mean(feet(model, GREEN)), mean(feet(alone, GREEN)))).toBeLessThan(1e-3);
    const points = spine(model);
    const near = (/** @type {string} */ color, /** @type {Vec3 | undefined} */ point) => Math.min(...feet(model, color).map((p) => distance(p, point)));
    expect(near(GRAY, points[0])).toBeLessThan(1);
    expect(near(GREEN, points.at(-1))).toBeLessThan(1);
  });

  it("carries a piece that only its end attaches to the toy", () => {
    // A scarf has a seam on the head and one on the body, but the neck still
    // holds the head.
    const lines = [...CUP, ...handle(6, "Neck"), ...cup("Head", GREEN), "sew Neck to Cup", "sew Neck 1 to Head 1"];
    const scarf = ["piece Scarf @#0000ff", "1: 6 sc in mc", "sew Scarf to Head 10:right", "sew Scarf to Cup 18:right"];
    for (const more of [[], scarf]) {
      const model = draw(...lines, ...more);
      expect(model.problems.map(({ seam }) => seam)).toEqual(more.length > 0 ? [3] : []);
      const points = spine(model);
      expect(distance(points[0], mean(feet(model, GREEN).slice(0, 6)))).toBeLessThan(1);
      const { 0: tip, 5: seam } = points;
      expect(tip?.[0]).toBeCloseTo(seam?.[0] ?? NaN, 1);
      expect(tip?.[1]).toBeGreaterThan((seam?.[1] ?? NaN) + 3);
    }
  });

  it("reaches a piece that another one carries by its second seam", () => {
    const lines = [...CUP, ...handle(4, "Neck", BLUE), ...cup("Head", GREEN), ...handle(30), "sew Neck to Cup", "sew Neck 1 to Head 1"];
    const model = toy(...lines, "sew Handle 1 to Cup 15:right", "sew Handle to Head 10:right");
    const points = spine(model);
    for (const [color, point] of /** @type {const} */ ([[GRAY, points[0]], [GREEN, points.at(-1)]])) {
      expect(Math.min(...feet(model, color).map((p) => distance(p, point)))).toBeLessThan(1);
    }
  });

  it("holds the pieces that attach to it", () => {
    const model = toy(...MUG, "piece Bow @#0000ff", "1: 4 sc in mc", "sew Bow to Handle 7:right", UPPER, LOWER);
    const bow = mean(feet(model, BLUE));
    const [x = 0, y = 0] = spine(model)[7] ?? [];
    expect(bow[0]).toBeGreaterThan(x + 0.8);
    expect(Math.abs(bow[1] - y)).toBeLessThan(1);
  });

  it("lies along each of its places, without a twist", () => {
    const strap = [...CUP, `piece Handle @${RED} stuff 0%`, "1: 8 sc in ch 4", "2-14: sc around"];
    /** The extent of an edge between two rounds, from front to back.
     *  @param {string} pose @param {number} edge */
    const wide = (pose, edge) => {
      const points = feet(toy(...strap, UPPER + pose, LOWER + pose), RED).slice(8 * edge, 8 * edge + 8).map((p) => p[2]);
      return Math.max(...points) - Math.min(...points);
    };
    for (const edge of [1, 7, 13]) {
      expect(wide("", edge)).toBeGreaterThan(2);
      expect(wide(" turn 90", edge)).toBeLessThan(1.5);
    }
  });

  it("twists when its ends lie in different directions", () => {
    const strap = [`piece Handle @${RED} stuff 0%`, "1: 8 sc in ch 4", "2-14: sc around"];
    const points = feet(toy(...CUP, ...strap, UPPER, `${LOWER} turn 90`), RED);
    const [first, last] = [points.slice(0, 8), points.slice(-8)];
    expect(extent(first, 2)).toBeGreaterThan(2 * extent(first, 1));
    expect(extent(last, 1)).toBeGreaterThan(2 * extent(last, 2));
  });

  it("follows the curve of the surface with its edge", () => {
    const wide = [`piece Handle @${RED}`, "1: 16 sc in mc", "2-20: sc around"];
    const edge = feet(toy(...CUP, ...wide, UPPER, LOWER), RED).slice(0, 16);
    const gaps = edge.map(([x, , z]) => Math.hypot(x, z));
    expect(Math.max(...gaps) - Math.min(...gaps)).toBeLessThan(0.1);
  });

  it("opens the loop of a flat strap to its flat sides", () => {
    const strap = [`piece Handle @${RED} stuff 0%`, "1: 8 sc in ch 4", "2-16: sc around"];
    const at = "Cup 20:back up";
    const points = feet(toy(...CUP, ...strap, `sew Handle 1 to ${at}`, `sew Handle to ${at}`), RED);
    expect(extent(points, 0)).toBeGreaterThan(2 * extent(points, 1));
  });

  describe("with a turn to a side", () => {
    const striped = [...CUP, `piece Handle @${RED}`, "1: 8 sc in mc", `2-14: 2 sc, @${GREEN} sc, @${RED} 5 sc`];
    const at = " turn Handle 7:3 front";
    /** The offset of the green stitch of round 7 from the middle of the red
     *  ones.
     *  @param {string[]} seams */
    const offset = (...seams) => {
      const model = toy(...striped, ...seams);
      // Round 2 has the first green stitch, and the edge has the last one.
      const green = feet(model, GREEN)[5];
      const red = mean(feet(model, RED).slice(8 + 5 * 7, 8 + 6 * 7));
      return red.map((middle, axis) => (green?.[axis] ?? NaN) - middle);
    };

    it.each(["", " turn 90"])("points the place there, when the pose of the other seam is '%s'", (other) => {
      for (const seams of [[UPPER + at, LOWER + other], [UPPER + other, LOWER + at]]) {
        const [x = NaN, , z] = offset(...seams);
        expect(z).toBeGreaterThan(0.9);
        expect(Math.abs(x)).toBeLessThan(0.2);
      }
    });

    it("takes only the turn of the first seam, and reports another one", () => {
      const other = " turn Handle 7:3 back";
      const model = draw(...striped, UPPER + at, LOWER + other);
      expect(model.problems).toEqual([{
        seam: 1, message: "Another seam already turns Handle to a side, so the turn to a side in this seam has no effect. Remove one of the two turns.",
      }]);
      expect(model.stitches).toEqual(toy(...striped, UPPER + at, LOWER).stitches);
      // Both ends can take the same pose, so the same turn is right.
      toy(...striped, UPPER + at, LOWER + at);
    });

    it("adds the degrees of its own seam", () => {
      expect(offset(`${UPPER + at} turn 90`, LOWER)[0]).toBeGreaterThan(0.9);
    });
  });

  it("does not fold the inner side of a sharp bend", () => {
    const wide = [...CUP, `piece Handle @${RED}`, "1: 24 sc in mc", "2-16: sc around", UPPER, LOWER];
    const { stitches, colors } = toy(...wide);
    for (const [i, color] of colors.entries()) {
      if (color !== RED) continue;
      const height = Math.hypot(...stitches.subarray(16 * i + 4, 16 * i + 7));
      expect(height).toBeGreaterThan(0.05);
      expect(height).toBeLessThan(4);
    }
  });
});

describe("a piece that is too short for its two places", () => {
  it("stretches a little", () => {
    const points = spine(toy(...CUP, ...handle(8), UPPER, LOWER));
    expect(lengthOf(points)).toBeGreaterThan(7.2);
    expect(points.at(-1)?.[1]).toBeLessThan((points[0]?.[1] ?? 0) - 6);
  });

  it("is a problem, and keeps only its first seam", () => {
    const model = draw(...CUP, ...handle(4), UPPER, LOWER);
    expect(model.problems).toHaveLength(1);
    const [{ seam = 0, message = "" } = {}] = model.problems;
    expect(seam).toBe(1);
    expect(message).toMatch(/^Handle is too short to reach from its first place to this place on Cup\. It has 4 rounds and needs about \d+\.$/);
    expect(feet(model, RED)).toEqual(feet(toy(...CUP, ...handle(4), UPPER), RED));
    // The number of rounds in the message is enough.
    const needed = Number(/(\d+)\.$/.exec(message)?.[1]);
    expect(toy(...CUP, ...handle(needed), UPPER, LOWER).problems).toEqual([]);
  });
});

describe("the seams of both ends", () => {
  /** @param {string[]} seams */
  const found = (...seams) => [...doublySewn(parsePattern([...MUG, "piece Eye @#0000ff", "1: 4 sc in mc", ...seams].join("\n"))).values()];

  it.each([
    ["round 1 and the last round", [[0, 1]], [UPPER, LOWER]],
    ["the last round two times", [], [LOWER, "sew Handle to Cup 1"]],
    ["round 1 and a side", [], [UPPER, "sew Handle 14:2 to Cup 9:right"]],
    ["a side first", [], ["sew Handle 5:2 to Cup 9:right", UPPER, LOWER]],
    ["a third seam", [[0, 2]], [UPPER, "sew Handle 1 to Cup 1", LOWER, "sew Handle to Cup 1"]],
    ["a piece of one round", [], ["sew Eye 1 to Cup 1", "sew Eye to Cup"]],
  ])("are %s", (_, pairs, seams) => {
    expect(found(...seams)).toEqual(pairs);
  });
});

describe("limits", () => {
  const thin = Array.from({ length: MAX_PIECES - 1 }, (_, i) =>
    [`piece A${i} @${RED}`, "1: sc in mc", "2-40: sc around", `sew A${i} 1 to Cup ${7 + (i % 14)}:left`, `sew A${i} to Cup ${20 - (i % 14)}:right`]).flat();
  it.each([
    ["both ends at one place", [...MUG, "sew Handle 1 to Cup 17:right", "sew Handle to Cup 17:right"]],
    ["both ends at the bottom", [...MUG, "sew Handle 1 to Cup 1", "sew Handle to Cup 1"]],
    ["a long piece between the ends of an axis", [...CUP, ...handle(300), "sew Handle 1 to Cup 1", "sew Handle to Cup"]],
    ["a disc", [...CUP, `piece Disc @${RED} stuff 0%`, "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "sew Disc 1 to Cup 1", "sew Disc to Cup 1"]],
    ["poses into the surface", [...MUG, `${UPPER} left`, `${LOWER} left`]],
    ["two handles that wait for each other", [...CUP, ...handle(16), ...handle(16, "Other", BLUE),
      UPPER, "sew Handle to Other 8:1", "sew Other 1 to Cup 9:left", "sew Other to Handle 8:1"]],
    ["many thin pieces", [...CUP, ...thin]],
  ])("assembles %s", (_, lines) => {
    const { stitches, skin, center, radius } = draw(...lines);
    for (const numbers of [stitches, skin.positions, skin.normals, [...center, radius]]) {
      expect(numbers.every(Number.isFinite)).toBe(true);
    }
    let shortest = Infinity;
    for (let i = 0; i < stitches.length; i += 4) {
      if (i % 16 < 12) shortest = Math.min(shortest, Math.hypot(...stitches.subarray(i, i + 3)));
    }
    expect(shortest).toBeGreaterThan(0.001);
  });
});

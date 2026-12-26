import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { countSweeps, MODEL_STEPS, shapePiece } from "./geometry.js";
import { MAX_STITCHES, parsePattern } from "./notation.js";

/** @typedef {import("./geometry.js").Vec3} Vec3 */

/** @type {Vec3} */
const ORIGIN = [0, 0, 0];

/** Shapes the one piece of a pattern.
 *  @param {string} options What follows the name of the piece.
 *  @param {string[]} rounds */
const shape = (options, ...rounds) => {
  const { pieces, problems } = parsePattern(`piece A ${options}\n${rounds.join("\n")}`);
  expect(problems).toEqual([]);
  return shapePiece(/** @type {import("./notation.js").Piece} */ (pieces[0]));
};

/** @param {ReturnType<typeof shapePiece>} shape */
const height = ({ rings }) => (rings[0]?.y ?? 0) - (rings.at(-1)?.y ?? 0);

/** @param {ReturnType<typeof shapePiece>} shape */
const width = ({ rings }) => Math.max(...rings.map((ring) => ring.width));

/** The vector in one column of a stitch's matrix.
 *  @param {ReturnType<typeof shapePiece>} shape @param {number} stitch @param {number} column */
const column = ({ stitches }, stitch, column) => [...stitches.subarray(16 * stitch + 4 * column, 16 * stitch + 4 * column + 3)];

/** @param {number[]} a @param {number[]} b */
const dot = (a, b) => a.reduce((sum, x, i) => sum + x * (b[i] ?? 0), 0);

const GROW = ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6", "6: (4 sc, inc) x6"];
const BALL = [...GROW, "7-12: sc around", "13: (4 sc, dec) x6", "14: (3 sc, dec) x6", "15: (2 sc, dec) x6", "16: (sc, dec) x6", "17: dec x6"];

describe("rings", () => {
  it("follow the stitch counts", () => {
    const { rings } = shape("stuff 0%", "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-20: sc around");
    expect(rings).toHaveLength(21);
    for (const ring of rings.slice(5)) expect(ring.radius).toBeCloseTo(18 / (2 * Math.PI), 1);
    expect(rings[1]?.radius).toBeLessThan(rings[2]?.radius ?? 0);
  });

  it("sit one stitch apart", () => {
    const { rings } = shape("stuff 0%", ...GROW, "7-12: sc around");
    for (const [i, ring] of rings.entries()) {
      const next = rings[i + 1];
      if (next) expect(Math.hypot(next.radius - ring.radius, next.y - ring.y)).toBeCloseTo(0.93, 0);
    }
  });

  it("rise further with a taller stitch", () => {
    const tall = shape("", "1: 6 sc in mc", "2: inc x6", "3-9: dc around");
    const short = shape("", "1: 6 sc in mc", "2: inc x6", "3-9: sc around");
    expect(height(tall)).toBeGreaterThan(1.7 * height(short));
  });

  it("lie flat when each round adds six stitches", () => {
    expect(height(shape("stuff 0%", ...GROW))).toBeLessThan(2);
  });

  it("turn a stuffed piece that widens and narrows into a ball", () => {
    const ball = shape("", ...BALL);
    expect(height(ball) / width(ball)).toBeGreaterThan(0.85);
    expect(height(ball) / width(ball)).toBeLessThan(1.1);
    expect(ball.rings.at(-1)?.radius).toBeLessThan(0.5);
  });

  it("gather a round that the next one cannot span", () => {
    const { rings } = shape("", "1: 512 sc in mc", "2: dec around", "3: dec around", "4: dec around", "5: dec around", "6: dec around");
    expect(rings[1]?.radius).toBeLessThan(10);
  });

  it.each([
    ["foot", ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-8: sc around", "9: (2 sc, inc) x6", "10: (3 sc, inc) x6"]],
    ["bell", ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-5: sc around", "6: (2 sc, inc) x6", "7: (3 sc, inc) x6", "8: (4 sc, inc) x6"]],
    ["hourglass", [...GROW, "7: (4 sc, dec) x6", "8: (3 sc, dec) x6", "9: (2 sc, dec) x6", "10: (sc, dec) x6", "11: (sc, inc) x6", "12: (2 sc, inc) x6", "13: (3 sc, inc) x6", "14: sc around"]],
  ])("never climb back up in an open %s", (_, rounds) => {
    for (const options of ["", "stuff 40%"]) {
      const { rings } = shape(options, ...rounds);
      for (const [i, ring] of rings.entries()) {
        const next = rings[i + 1];
        if (!next) continue;
        expect(next.y).toBeLessThanOrEqual(ring.y);
        // The rounds keep their distance, so none of them collapses.
        expect(Math.hypot(next.radius - ring.radius, next.y - ring.y)).toBeGreaterThan(0.8);
      }
    }
  });

  it("follow the outline of a chain", () => {
    const { rings } = shape("stuff 0%", "1: 26 sc in ch 12", "2: (3 inc, 10 sc) x2");
    expect(rings[0]?.width).toBeGreaterThan(11);
    expect(rings[0]?.depth).toBeLessThan(1);
    expect(rings[2]?.depth).toBeGreaterThan(rings[1]?.depth ?? 0);
    // The first round of a mat lies beside the chain.
    expect((rings[0]?.y ?? 0) - (rings[1]?.y ?? 0)).toBeLessThan(0.3);
  });

  it("leave a hole in a long first round", () => {
    expect(shape("", "1: 60 sc in mc", "2-3: sc around").rings[0]?.radius).toBeGreaterThan(8);
    expect(shape("", "1: 6 sc in mc", "2-3: sc around").rings[0]?.radius).toBeLessThan(0.2);
  });

  it("fold more sharply along a round in single loops", () => {
    const edge = (/** @type {string} */ round) => shape("", ...GROW, round, "8-12: sc around").rings[6]?.radius ?? 0;
    expect(edge("7: BLO sc around")).toBeGreaterThan(edge("7: sc around") + 0.03);
    expect(edge("7: FLO sc around")).toBeCloseTo(edge("7: BLO sc around"), 5);
  });

  it("sit closer together with a slip stitch", () => {
    const tube = shape("", ...GROW, "7-8: sc around", "9: slst around", "10: sc around").rings;
    const rise = (/** @type {number} */ i) => (tube[i - 1]?.y ?? 0) - (tube[i]?.y ?? 0);
    expect(rise(9)).toBeLessThan(0.5 * rise(8));
  });
});

describe("stuffing", () => {
  const TUBE = ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-12: sc around"];

  it("rounds a tube that lies flat without it", () => {
    const empty = shape("stuff 0%", ...TUBE).rings[8];
    const firm = shape("", ...TUBE).rings[8];
    expect(empty?.depth).toBeLessThan(0.25 * (empty?.width ?? 0));
    expect(firm?.depth).toBeCloseTo(firm?.width ?? 0, 5);
    // The flat tube keeps the length of its rounds.
    expect(empty?.width).toBeGreaterThan(18 / Math.PI);
    expect(empty?.width).toBeLessThan(9);
    // Round 9 starts after 6, 12, and six rounds of 18.
    const flat = shape("stuff 0%", ...TUBE);
    const around = Array.from({ length: 18 }, (_, i) => Math.hypot(...column(flat, 126 + i, 0)));
    const length = around.reduce((sum, x) => sum + x, 0);
    expect(length / (2 * Math.PI * (flat.rings[9]?.radius ?? 0))).toBeCloseTo(1, 2);
  });

  it("fills out a pouch that sinks without it", () => {
    const pouch = [...GROW, "7: sc around", "8: (4 sc, dec) x6", "9: (3 sc, dec) x6", "10: (2 sc, dec) x6", "11: (sc, dec) x6", "12: dec x6"];
    expect(height(shape("stuff 0%", ...pouch))).toBeLessThan(0.6 * height(shape("", ...pouch)));
  });
});

describe("stitches", () => {
  it("stand on the round before and face outward", () => {
    const ball = shape("", ...BALL);
    const { rings } = ball;
    // Stitches 1 to 6 are round 1. Round 8 starts after 6, 12, 18, 24, 30,
    // and two rounds of 36.
    const first = 162;
    for (let i = first; i < first + 36; i++) {
      const foot = column(ball, i, 3);
      const up = column(ball, i, 1);
      expect(foot[1]).toBeCloseTo(rings[7]?.y ?? 0, 4);
      expect((foot[1] ?? 0) + (up[1] ?? 0)).toBeCloseTo(rings[8]?.y ?? 0, 4);
      expect(dot(column(ball, i, 2), [foot[0] ?? 0, 0, foot[2] ?? 0])).toBeGreaterThan(0);
      // Without increases, the stitches of a tube do not lean.
      expect(Math.abs(dot(column(ball, i, 0), up))).toBeLessThan(0.1);
    }
  });

  it("start an increase from one stitch", () => {
    const disc = shape("stuff 0%", "1: 6 sc in mc", "2: inc x6");
    const near = Math.hypot(...column(disc, 6, 3).map((x, i) => x - (column(disc, 7, 3)[i] ?? 0)));
    const far = Math.hypot(...column(disc, 7, 3).map((x, i) => x - (column(disc, 8, 3)[i] ?? 0)));
    expect(near).toBeLessThan(far);
  });

  it("lean as little as possible after uneven increases", () => {
    const disc = shape("stuff 0%", "1: 6 sc in mc", "2: 3 sc, 3 inc");
    const leans = Array.from({ length: 9 }, (_, i) => dot(column(disc, 6 + i, 0), column(disc, 6 + i, 1)));
    expect(Math.abs(leans.reduce((sum, x) => sum + x, 0) / 9)).toBeLessThan(0.1);
  });

  it("widen over the two stitches that a decrease closes", () => {
    const model = shape("", ...GROW, "7: (4 sc, dec) x6", "8: sc around");
    // Round 7 starts after 6, 12, 18, 24, 30, and 36.
    const [single, decrease] = [126, 130].map((i) => Math.hypot(...column(model, i, 0)));
    expect(decrease).toBeGreaterThan(1.2 * (single ?? 0));
  });

  it("point the loops of an open edge away from the piece", () => {
    const tube = shape("", "1: 6 sc in mc", "2: inc x6", "3-6: sc around");
    // The loops of the edge come after 6 and five rounds of 12.
    for (let i = 66; i < 78; i++) {
      const [x = 0, y = 0, z = 0] = column(tube, i, 2);
      expect(y).toBeLessThan(-0.9 * Math.hypot(x, y, z));
    }
  });

  it("give both stitches of an increase its yarn", () => {
    const { colors } = shape("@#ff0000", "1: 6 sc in mc", "2: 5 sc, @#0000ff inc");
    expect(colors.slice(6, 13)).toEqual([...Array(5).fill("#ff0000"), "#0000ff", "#0000ff"]);
  });

  it("carry their yarn, and the open edge repeats the last round", () => {
    const { colors, stitches } = shape("@#ff0000", "1: 6 sc in mc", "2: 5 sc, @#0000ff sc");
    expect(colors.slice(0, 12)).toEqual([...Array(11).fill("#ff0000"), "#0000ff"]);
    expect(colors.slice(12)).toEqual(colors.slice(6, 12));
    expect(stitches).toHaveLength(16 * colors.length);
  });

  it("leave out the edge of a piece that the yarn tail closes", () => {
    const { colors } = shape("", ...BALL);
    expect(colors).toHaveLength(6 + 12 + 18 + 24 + 30 + 7 * 36 + 30 + 24 + 18 + 12 + 6);
  });
});

describe("skin", () => {
  /** @param {ArrayLike<number>} numbers @param {number} i @returns {Vec3} */
  const vec = (numbers, i) => [numbers[3 * i] ?? 0, numbers[3 * i + 1] ?? 0, numbers[3 * i + 2] ?? 0];

  /** The vertices on the axis of a piece, which are the middles of the caps.
   *  @param {ReturnType<typeof shapePiece>} shape */
  const middles = ({ skin }) => [...skin.stitch.keys()].filter((v) => skin.positions[3 * v] === 0 && skin.positions[3 * v + 2] === 0);

  /** The vertices of the band of each round, without the caps.
   *  @param {ReturnType<typeof shapePiece>} shape */
  const bands = (shape) => {
    const caps = new Set(middles(shape));
    const vertices = [...shape.skin.stitch.keys()].filter((v) => !caps.has(v));
    const size = vertices.length / (shape.rings.length - 1);
    return Array.from({ length: shape.rings.length - 1 }, (_, i) => vertices.slice(i * size, (i + 1) * size));
  };

  it("changes its yarn between two rounds", () => {
    const model = shape("", "1: @#ff0000 6 sc in mc", "2: @#0000ff inc x6");
    const yarns = bands(model).map((band) => [...new Set(band.map((v) => model.colors[model.skin.stitch[v] ?? 0]))]);
    expect(yarns).toEqual([["#ff0000"], ["#0000ff"]]);
  });

  it("takes the yarn of the nearest stitch", () => {
    const model = shape("@#ff0000", "1: 6 sc in mc", "2: 3 sc, @#0000ff 3 inc", "3: sc around");
    const { skin } = model;
    const band = bands(model)[1] ?? [];
    // The second half of a band lies along the tops of its stitches. Round 2
    // is stitches 6 to 14.
    for (const v of band.slice(band.length / 2)) {
      const distances = Array.from({ length: 9 }, (_, i) => {
        const [foot, up] = [column(model, 6 + i, 3), column(model, 6 + i, 1)];
        return Math.hypot(...vec(skin.positions, v).map((x, axis) => x - (foot[axis] ?? 0) - (up[axis] ?? 0)));
      });
      // A vertex between two stitches is about as far from each of them.
      expect(distances[(skin.stitch[v] ?? 0) - 6]).toBeLessThan(Math.min(...distances) + 0.01);
    }
  });

  it.each([
    ["both ends of a ball", BALL, 2],
    ["the start of an open cup", [...GROW, "7-9: sc around"], 1],
    ["neither end of a ring", ["1: 60 sc in mc"], 0],
  ])("closes %s", (_, rounds, caps) => {
    expect(middles(shape("", ...rounds))).toHaveLength(caps);
  });

  it("faces outward", () => {
    const { skin } = shape("", ...BALL);
    for (let i = 0; i < skin.indices.length; i += 3) {
      const corners = [...skin.indices.subarray(i, i + 3)];
      const [a = ORIGIN, b = ORIGIN, c = ORIGIN] = corners.map((v) => vec(skin.positions, v));
      const [ux, uy, uz] = [b[0] - a[0], b[1] - a[1], b[2] - a[2]];
      const [vx, vy, vz] = [c[0] - a[0], c[1] - a[1], c[2] - a[2]];
      const facing = [uy * vz - uz * vy, uz * vx - ux * vz, ux * vy - uy * vx];
      for (const v of corners) expect(dot(facing, vec(skin.normals, v))).toBeGreaterThan(0);
    }
  });
});

describe("a piece of a large model", () => {
  const tube = /** @type {import("./notation.js").Piece} */ (parsePattern("piece A\n1: 6 sc in mc\n2-40: sc around").pieces[0]);

  it("has a coarser skin", () => {
    // Each round has two rings of vertices, and the start has a cap.
    const [large, alone] = [{ pieces: 100, rounds: MAX_STITCHES }, undefined].map((model) => shapePiece(tube, model).skin.stitch.length);
    expect(large).toBe(40 * 2 * 13 + 1);
    expect(alone).toBe(40 * 2 * 49 + 1);
  });

  it("takes its share of the updates", () => {
    for (const pieces of [1, 3, 100]) {
      for (const rounds of [1, 7, 40, MAX_STITCHES / pieces].map(Math.floor)) {
        const total = pieces * rounds * countSweeps(rounds, pieces);
        // A piece never stops in the middle of a sweep.
        expect(total).toBeLessThanOrEqual(MODEL_STEPS + pieces * rounds);
      }
    }
    expect(countSweeps(200, 100)).toBeLessThan(countSweeps(200, 1) / 10);
  });
});

it("gives the same shape for the same pattern", () => {
  const text = readFileSync(new URL("example.txt", import.meta.url), "utf8");
  const shapes = () => parsePattern(text).pieces.map((piece) => shapePiece(piece));
  expect(shapes()).toEqual(shapes());
});

it("holds the whole piece in its bounds", () => {
  const { stitches, colors, center, radius } = shape("", ...BALL);
  for (let i = 0; i < colors.length; i++) {
    const foot = stitches.subarray(16 * i + 12, 16 * i + 15);
    expect(Math.hypot(...foot.map((x, axis) => x - (center[axis] ?? 0)))).toBeLessThan(radius);
  }
});

it.each([
  ["a single stitch", ["1: 1 sc in mc"]],
  ["a column of single stitches", ["1: 1 sc in mc", "2-4: sc around"]],
  ["the most rounds", ["1: 1 sc in mc", `2-${MAX_STITCHES}: sc around`]],
  ["the widest rounds", ["1: 1000 sc in mc", "2-20: sc around"]],
  ["a round that doubles again and again", ["1: 1 sc in mc", ...[2, 3, 4, 5, 6, 7, 8, 9, 10].map((n) => `${n}: inc around`)]],
  ["a short chain", ["1: 2 sc in ch 1", "2-4: sc around"]],
  ["a long chain that narrows", ["1: 1000 sc in ch 500", "2: dec around", "3: dec around"]],
])("shapes %s", (_, rounds) => {
  for (const options of ["", "stuff 0%"]) {
    const model = shape(options, ...rounds);
    const { stitches, skin, radius } = model;
    for (const numbers of [stitches, skin.positions, skin.normals, [radius]]) {
      expect(numbers.every(Number.isFinite)).toBe(true);
    }
    // The shader divides by the length of each axis of a stitch.
    const axes = Array.from({ length: stitches.length / 16 }, (_, i) => [0, 1, 2].map((axis) => Math.hypot(...column(model, i, axis))));
    expect(Math.min(...axes.map((lengths) => Math.min(...lengths)))).toBeGreaterThan(0.001);
    const vertices = skin.positions.length / 3;
    expect(skin.indices.every((i) => i < vertices)).toBe(true);
    expect(skin.stitch.every((i) => 16 * i < stitches.length)).toBe(true);
  }
});

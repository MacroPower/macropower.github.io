// Checks the tubes that a seam closes into a ring, such as a donut.
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { parsePattern } from "./notation.js";

/** @typedef {import("./vector.js").Vec3} Vec3 */
/** @typedef {import("./geometry.js").Model} Model */

const [RED, BLUE, GRAY] = ["#ff0000", "#0000ff", "#aaaaaa"];
const CLOSE = "sew A to A 1";
/** A wide tube that is narrow at both ends. */
const DONUT = ["1: 36 sc in mc", "2: (5 sc, inc) x6", "3: (6 sc, inc) x6", "4: (7 sc, inc) x6", "5-12: sc around",
  "13: (7 sc, dec) x6", "14: (6 sc, dec) x6", "15: (5 sc, dec) x6"];
const WREATH = ["1: 12 sc in mc", "2-40: sc around"];
/** The radius of a circle that is as long as the 40 rounds of WREATH. */
const RADIUS = (40 * 0.93) / (2 * Math.PI);
const TUBE = 12 / (2 * Math.PI);

/** Shapes the piece A, which a seam closes.
 *  @param {string} options @param {string[]} rounds */
const ring = (options, ...rounds) => {
  const { pieces, seams, problems } = parsePattern([`piece A ${options}`, ...rounds, CLOSE].join("\n"));
  expect(problems).toEqual([]);
  expect(seams).toEqual([]);
  return shapePiece(/** @type {import("./notation.js").Piece} */ (pieces[0]));
};

/** @param {string[]} lines */
const toy = (...lines) => {
  const pattern = parsePattern(lines.join("\n"));
  expect(pattern.problems).toEqual([]);
  const model = /** @type {import("./assembly.js").Toy} */ (assemble(pattern));
  expect(model.problems).toEqual([]);
  return model;
};

/** The feet of the stitches in one yarn.
 *  @param {Model} model @param {string} [color] */
const feet = ({ stitches, colors }, color) => colors.flatMap((c, i) =>
  !color || c === color ? [/** @type {Vec3} */ ([...stitches.subarray(16 * i + 12, 16 * i + 15)])] : []);

/** @param {Vec3[]} points @returns {Vec3} */
const mean = (points) => /** @type {Vec3} */ ([0, 1, 2].map((axis) => points.reduce((sum, p) => sum + (p[axis] ?? 0), 0) / points.length));

/** @param {Vec3[]} points @param {0 | 1 | 2} axis */
const extent = (points, axis) => Math.max(...points.map((p) => p[axis])) - Math.min(...points.map((p) => p[axis]));

/** @param {Vec3 | undefined} a @param {Vec3 | undefined} b */
const distance = (a, b) => Math.hypot(...[0, 1, 2].map((axis) => (a?.[axis] ?? NaN) - (b?.[axis] ?? NaN)));

describe("the seam that closes a ring", () => {
  const tube = "piece A x2\n1: 12 sc in mc\n2-9: sc around\npiece B\n1: 12 sc in mc\n2-9: sc around\n";
  /** @param {string} text */
  const read = (text) => {
    const { pieces, seams, problems } = parsePattern(text);
    return { closed: pieces.filter(({ torus }) => torus).map(({ name, copy }) => `${name}.${copy}`), seams, problems: problems.map(({ line, message }) => `${line}: ${message}`) };
  };

  it.each([
    ["sew A to A 1", ["A.1", "A.2"]],
    ["sew A 1 to A", ["A.1", "A.2"]],
    ["sew A 9 to A 1", ["A.1", "A.2"]],
    ["sew A to A 1, A 1", ["A.1", "A.2"]],
    ["sew B to 1", null],
    ["sew B to B 1", ["B.1"]],
    ["sew B.1 to B 1", ["B.1"]],
  ])("reads %s", (seam, closed) => {
    const found = read(tube + seam);
    if (!closed) expect(found.problems).toHaveLength(1);
    else expect(found).toEqual({ closed, seams: [], problems: [] });
  });

  it.each([
    ["sew B to B", 'The seam joins B to itself. To close a tube into a ring, write "sew B to B 1".'],
    ["sew B to B 2", 'The seam joins B to itself. To close a tube into a ring, write "sew B to B 1".'],
    ["sew B to B 1:3", 'The seam joins B to itself. To close a tube into a ring, write "sew B to B 1".'],
    ["sew A.2 to A.2 1", 'The seam joins A to itself. To close every copy into a ring, write "sew A to A 1".'],
    ["sew A to A.1 1, A.2 1", 'The seam joins A to itself. To close every copy into a ring, write "sew A to A 1".'],
    ["sew B to B 1 up", "A seam that closes a ring does not take a pose."],
    ["sew B to B 1 turn B 2:1 front", "A seam that closes a ring does not take a pose."],
  ])("explains %s", (seam, message) => {
    expect(read(tube + seam)).toEqual({ closed: [], seams: [], problems: [`7: ${message}`] });
  });

  it("needs a tube", () => {
    expect(read("piece A\n1: 12 sc in mc\n2: sc around\nsew A to A 1").problems).toEqual(["4: A needs at least 3 rounds to close into a ring."]);
    expect(read("piece A\n1: 12 sc in ch 6\n2-9: sc around\nsew A to A 1").problems).toEqual([
      '4: A starts around both sides of a chain, so that end is closed. Start a ring with an open round, such as "36 sc in mc".',
    ]);
  });

  it("does not take the blame for a round that the parser cannot read", () => {
    expect(read("piece A\n1: 12 sc in mc\n2-8: sc around\n9: foo\nsew A to A 1").problems).toHaveLength(1);
    // Two readable rounds do not make a tube that the page can close.
    const { closed, problems } = read("piece A\n1: 12 sc in mc\n2: foo\n3: 12 sc\nsew A to A 1");
    expect(problems).toHaveLength(1);
    expect(closed).toEqual([]);
  });

  it("reports another seam that closes the same piece", () => {
    const again = (/** @type {number} */ line) => `${line}: Another seam already closes A into a ring, so this seam has no effect. Remove one of the two seams.`;
    expect(read(`${tube}sew A to A 1\nsew A 1 to A`)).toEqual({ closed: ["A.1", "A.2"], seams: [], problems: [again(8)] });
    expect(read(`${tube}sew A to A 1\nsew B to B 1`).problems).toEqual([]);
  });

  it("still lets one copy attach to another", () => {
    const { closed, seams, problems } = read(`${tube}sew A.1 to A.2 1`);
    expect(problems).toEqual([]);
    expect(closed).toEqual([]);
    expect(seams).toHaveLength(1);
  });
});

describe("a wide tube", () => {
  it("folds until its edges meet in the hole", () => {
    const { torus, rings } = ring("", ...DONUT);
    expect(torus).toBe("folded");
    expect(rings.at(-1)).toEqual(rings[0]);
    const radii = rings.map(({ radius }) => radius);
    expect(radii[0]).toBeCloseTo(Math.min(...radii), 1);
    expect(radii[0]).toBeGreaterThan(4.5);
    expect(rings[8]?.radius).toBeGreaterThan((radii[0] ?? NaN) + 3);
    // The rounds lead over the top and back below.
    expect((rings[4]?.y ?? NaN) - (rings[11]?.y ?? NaN)).toBeGreaterThan(3);
  });

  it("keeps its rounds one stitch apart", () => {
    for (const options of ["", "stuff 0%"]) {
      const { rings } = ring(options, ...DONUT);
      for (const [i, { radius, y }] of rings.slice(1).entries()) {
        expect(Math.hypot(radius - (rings[i]?.radius ?? NaN), y - (rings[i]?.y ?? NaN))).toBeCloseTo(0.93, 0);
      }
    }
  });

  it("keeps its widest rounds on the outside when it starts with them", () => {
    const rounds = ["1: 60 sc in mc", "2: (8 sc, dec) x6", "3: (7 sc, dec) x6", "4: (6 sc, dec) x6", "5-7: sc around",
      "8: (6 sc, inc) x6", "9: (7 sc, inc) x6", "10: (8 sc, inc) x6"];
    const { rings } = ring("", ...rounds);
    expect(rings[0]?.radius).toBeGreaterThan((rings[5]?.radius ?? NaN) + 2);
    // Its first rounds are then on the lower side.
    const model = toy("piece A @#aaaaaa", rounds[0] ?? "", `2: @${RED} (8 sc, dec) x6`, `3: @${GRAY} (7 sc, dec) x6`, ...rounds.slice(3), CLOSE, "top A 3");
    expect(mean(feet(model, RED))[1]).toBeGreaterThan(mean(feet(model, GRAY))[1]);
  });

  it("gathers on the inside when every round is equally wide", () => {
    const { torus, rings } = ring("", "1: 36 sc in mc", "2-20: sc around");
    expect(torus).toBe("folded");
    const radii = rings.map(({ radius }) => radius);
    expect(radii[0]).toBeCloseTo(Math.min(...radii), 1);
    expect(radii[0]).toBeLessThan(4.5);
    // Fabric gathers more easily than it stretches.
    expect(Math.max(...radii)).toBeLessThan(1.2 * (36 / (2 * Math.PI)));
  });

  it("is thinner without stuffing, but not flat", () => {
    const [firm = 0, empty = 0] = ["", "stuff 0%"].map((options) => {
      const radii = ring(options, "1: 36 sc in mc", "2-20: sc around").rings.map(({ radius }) => radius);
      return Math.max(...radii) - Math.min(...radii);
    });
    expect(empty).toBeLessThan(0.7 * firm);
    expect(empty).toBeGreaterThan(0.8);
  });

  it("has the side of a whole round up or down", () => {
    const [half = "", ...rest] = ["5-8: sc around", `9: @${RED} sc around`, "10-12: sc around"];
    const donut = ["piece A @#aaaaaa", ...DONUT.slice(0, 4), half, ...rest, ...DONUT.slice(5), CLOSE];
    for (const [round, sign] of /** @type {const} */ ([[1, -1], [4, -1], [12, 1], [15, 1]])) {
      const model = toy(...donut, `top A ${round}`, "front A 8:1");
      expect(sign * (mean(feet(model, RED))[1] - mean(feet(model, GRAY))[1])).toBeGreaterThan(2);
    }
  });

  it("finds the side of a round when the widest rounds are not in the middle", () => {
    // The first ten rounds are the wall of the hole.
    const rounds = ["1: 36 sc in mc", "2-10: sc around", "11: (5 sc, inc) x6", "12: (6 sc, inc) x6", `13: @${RED} (7 sc, inc) x6`,
      `14: @${GRAY} (8 sc, inc) x6`, "15-18: sc around", "19: (8 sc, dec) x6", "20: (7 sc, dec) x6", "21: (6 sc, dec) x6", "22: (5 sc, dec) x6"];
    for (const [round, sign] of /** @type {const} */ ([[13, 1], [20, -1]])) {
      const model = toy("piece A @#aaaaaa", ...rounds, CLOSE, `top A ${round}`, "front A 16:1");
      expect(sign * (mean(feet(model, RED))[1] - mean(feet(model, GRAY))[1])).toBeGreaterThan(1);
    }
  });

  it("sits on the piece that it attaches to, in one piece", () => {
    const plate = ["piece Plate @#0000ff stuff 0%", "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6",
      "6: (4 sc, inc) x6", "7: (5 sc, inc) x6", "8: (6 sc, inc) x6", "9: (7 sc, inc) x6", "10: (8 sc, inc) x6", "top Plate 1", "front Plate 9:1"];
    const flat = toy(...plate, `piece A @${RED}`, ...DONUT, CLOSE, "sew A to Plate 1");
    const [red, blue] = [feet(flat, RED), feet(flat, BLUE)];
    // The plate slopes down to its edge, and the ring follows it.
    expect(Math.min(...red.map((p) => p[1]))).toBeGreaterThan(Math.min(...blue.map((p) => p[1])) + 0.3);
    expect(mean(red)[1]).toBeGreaterThan(mean(blue)[1] + 2);
    expect(mean(red)[0]).toBeCloseTo(mean(blue)[0], 1);
    // A pose leans the ring without a bend.
    const lean = feet(toy(...plate, `piece A @${RED}`, ...DONUT, CLOSE, "sew A to Plate 1 right 90"), RED);
    expect(extent(lean, 1)).toBeCloseTo(extent(red, 0), 0);
    expect(extent(lean, 0)).toBeCloseTo(extent(red, 1), 0);
  });
});

describe("a long tube", () => {
  it("bends until its ends meet", () => {
    const model = ring("", ...WREATH);
    expect(model.torus).toBe("bent");
    const points = feet(model);
    expect(points).toHaveLength(12 * 40);
    for (let i = 0; i < 40; i++) {
      const [x, y, z] = mean(points.slice(12 * i, 12 * i + 12));
      // The rounds follow each other clockwise from the top.
      const angle = (2 * Math.PI * i) / 40;
      expect(x).toBeCloseTo(RADIUS * Math.sin(angle), 0);
      expect(y).toBeCloseTo(RADIUS * Math.cos(angle), 0);
      expect(z).toBeCloseTo(0, 1);
    }
  });

  it("does not change its width where the ends meet", () => {
    const radii = ring("", ...WREATH).rings.map(({ radius }) => radius);
    expect(Math.max(...radii) - Math.min(...radii)).toBeLessThan(0.02);
  });

  it("joins ends of different widths without a gap", () => {
    const { positions } = ring("", "1: 8 sc in mc", "2-39: sc around", "40: inc around").skin;
    const [start, end] = [positions.slice(0, 3 * 49), positions.slice(-3 * 49)];
    expect(Math.max(...start.map((x, i) => Math.abs(x - (end[i] ?? NaN))))).toBeLessThan(1e-4);
  });

  it("is in the middle of the view", () => {
    const { center, radius } = ring("", ...WREATH);
    expect(center).toEqual([0, 0, 0]);
    expect(radius).toBeLessThan(RADIUS + TUBE + 1);
  });

  it("starts its rounds at the front and leads them around the outside", () => {
    const model = ring("", ...WREATH);
    const [first, outer, back, inner] = [0, 3, 6, 9].map((i) => mean(feet(model).filter((_, j) => j % 12 === i)
      .map(([x, y, z]) => /** @type {Vec3} */ ([Math.hypot(x, y), z, 0]))));
    expect(first?.[1]).toBeGreaterThan(TUBE - 0.1);
    expect(back?.[1]).toBeLessThan(0.1 - TUBE);
    expect(outer?.[0]).toBeGreaterThan(RADIUS + TUBE - 0.1);
    expect(inner?.[0]).toBeLessThan(RADIUS - TUBE + 0.2);
  });

  it("lies flat without stuffing, with its flat side to the hole", () => {
    const points = feet(ring("stuff 0%", ...WREATH));
    const radii = points.map(([x, y]) => Math.hypot(x, y));
    expect(Math.max(...radii) - Math.min(...radii)).toBeLessThan(1.5);
    expect(extent(points, 2)).toBeGreaterThan(4);
  });

  it("keeps a hole when it is barely longer than wide", () => {
    const model = ring("", "1: 24 sc in mc", "2-28: sc around");
    expect(model.torus).toBe("bent");
    expect(Math.min(...feet(model).map(([x, y]) => Math.hypot(x, y)))).toBeGreaterThan(0.5);
  });

  const wreath = ["piece A @#aaaaaa", ...WREATH, CLOSE, "top A 1", "front A 1:1", "piece Spot @#ff0000", "1: 4 sc in mc"];

  it.each([
    ["1:front", [0, RADIUS, TUBE]],
    ["1:up", [0, RADIUS + TUBE, 0]],
    ["11:right", [RADIUS + TUBE, 0, 0]],
    ["11:left", [RADIUS - TUBE, 0, 0]],
    ["21:back", [0, -RADIUS, -TUBE]],
    ["31", [-RADIUS - TUBE, 0, 0]],
  ])("has the side %s", (place, goal) => {
    const spot = mean(feet(toy(...wreath, `sew Spot to A ${place}`), RED));
    // The spot lies in front of the yarn under it.
    expect(distance(spot, /** @type {Vec3} */ (goal))).toBeLessThan(1.3);
  });

  it("has the long side of a flat piece along the tube", () => {
    const bow = feet(toy(...wreath.slice(0, -2), `piece Bow @${RED} stuff 0%`, "1: 12 sc in mc", "2-8: sc around", "sew Bow to A 1"), RED);
    expect(extent(bow, 0)).toBeGreaterThan(extent(bow, 2));
  });

  it("reports a side along the tube, without the end that a ring does not have", () => {
    const pattern = parsePattern([...wreath, "sew Spot to A 11:up"].join("\n"));
    expect(assemble(pattern)?.problems.map(({ message }) => message)).toEqual([
      'Round 11 of A faces sideways, so none of its stitches faces up. Name another side, such as "A 11:front".',
    ]);
  });

  it("attaches with its outer side, and a turn shows its hole", () => {
    const head = ["piece Head @#0000ff", "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-9: sc around", "top Head 1", "front Head 7:1"];
    const model = toy(...head, `piece A @${RED}`, "1: 6 sc in mc", "2-30: sc around", CLOSE, "sew A to Head 1 turn A 1:1 front");
    const [red, blue] = [feet(model, RED), feet(model, BLUE)];
    expect(Math.min(...red.map((p) => p[1]))).toBeGreaterThan(Math.max(...blue.map((p) => p[1])) - 0.8);
    expect(extent(red, 0)).toBeGreaterThan(3 * extent(red, 2));
    expect(extent(red, 1)).toBeCloseTo(extent(red, 0), 0);
  });

  it.each([
    ["sew A to Head 1 turn A 1 front", "A 1:1"],
    ["sew A 1 to Head 1 turn A 1 front", "A 1:1"],
    ["sew A 15 to Head 1 turn A 15 front", "A 1:1"],
    ["sew A 1:1 to Head 1 turn A 1:1 front", "A 1"],
  ])("suggests a place that can face the front for %s", (seam, other) => {
    const head = ["piece Head", "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-9: sc around", "top Head 1", "front Head 7:1"];
    const lines = [...head, "piece A", "1: 6 sc in mc", "2-30: sc around", CLOSE];
    /** @param {string} text */
    const problems = (text) => assemble(parsePattern([...lines, text].join("\n")))?.problems.map(({ message }) => message);
    expect(problems(seam)).toEqual([`A turns around the place after "turn", so the place cannot face the front. Name another place, such as "${other}".`]);
    expect(problems(seam.replace(/turn .* front/, `turn ${other} front`))).toEqual([]);
  });

  it("does not hang between two seams as a handle does", () => {
    const cup = ["piece Cup @#0000ff", "1: 36 sc in mc", "2-20: sc around", "top Cup 20", "front Cup 9:1", `piece A @${RED}`, ...WREATH, CLOSE];
    const first = "sew A 1 to Cup 15:right";
    const both = assemble(parsePattern([...cup, first, "sew A to Cup 5:right"].join("\n")));
    expect(both?.problems).toEqual([{
      seam: 1, message: "Other seams already join A to Cup, so this seam does not attach either of them. Remove the seam that you do not need.",
    }]);
    expect(both?.stitches).toEqual(toy(...cup, first).stitches);
  });

  it.each([
    ["1", "1:1", true], ["1:1", "1", true], ["1", "11", true], ["1", "21", false],
    // Stitch 4 is on the outer side, 3 degrees off.
    ["1", "21:4", false], ["21:4", "1", false],
  ])("reads the top %s and the front %s", (top, front, fits) => {
    const pattern = parsePattern(["piece A", ...WREATH, CLOSE, `top A ${top}`, `front A ${front}`].join("\n"));
    expect(assemble(pattern)?.problems).toEqual(fits ? [] : [{ seam: null, message: expect.stringContaining("face the same way or opposite ways") }]);
  });
});

it.each([
  ["a donut", ["1: 8 sc in mc", "2: inc around", "3-4: sc around", "5: dec around"], 5],
  ["a wreath", ["1: 12 sc in mc", "2-39: sc around", "40: (sc, dec) x4"], 40],
])("leaves the hole of %s open after a small last round", (_, rounds, count) => {
  // A cap adds vertices to the two rings of 49 vertices for each round.
  expect(ring("", ...rounds).skin.stitch).toHaveLength(count * 2 * 49);
});

it("closes every copy", () => {
  const { colors } = toy(`piece A x2 @${RED} @${BLUE}`, ...WREATH, CLOSE);
  // An open tube also draws the loops of its last edge.
  for (const yarn of [RED, BLUE]) expect(colors.filter((color) => color === yarn)).toHaveLength(12 * 40);
});

it.each([["a donut", DONUT], ["a wreath", WREATH]])("covers %s with one closed skin that faces outward", (_, rounds) => {
  const { skin, stitches, colors, center, radius } = ring("", ...rounds);
  /** @param {ArrayLike<number>} numbers @param {number} i @returns {Vec3} */
  const vec = (numbers, i) => [numbers[3 * i] ?? 0, numbers[3 * i + 1] ?? 0, numbers[3 * i + 2] ?? 0];
  // Two rings of 49 vertices for each round, without a cap.
  const count = rounds === DONUT ? 15 : 40;
  expect(skin.stitch).toHaveLength(count * 2 * 49);
  for (let c = 0; c < 49; c++) {
    const last = skin.stitch.length - 49 + c;
    expect(distance(vec(skin.positions, c), vec(skin.positions, last))).toBeLessThan(1e-4);
    expect(distance(vec(skin.normals, c), vec(skin.normals, last))).toBeLessThan(1e-4);
  }
  // A closed surface whose triangles face outward holds a positive volume.
  let volume = 0;
  for (let i = 0; i < skin.indices.length; i += 3) {
    const [[a, b, c] = [0, 0, 0], [d, e, f] = [0, 0, 0], [g, h, k] = [0, 0, 0]] = [0, 1, 2].map((j) => vec(skin.positions, skin.indices[i + j] ?? 0));
    volume += (a * (e * k - f * h) - b * (d * k - f * g) + c * (d * h - e * g)) / 6;
  }
  expect(volume).toBeGreaterThan(100);
  for (let i = 0; i < colors.length; i++) {
    expect(distance(/** @type {Vec3} */ ([...stitches.subarray(16 * i + 12, 16 * i + 15)]), center)).toBeLessThan(radius);
  }
});

it.each([
  ["three rounds", ["1: 36 sc in mc", "2-3: sc around"]],
  ["single stitches", ["1: 1 sc in mc", "2-3: sc around"]],
  ["a long column of single stitches", ["1: 1 sc in mc", "2-5000: sc around"]],
  ["the widest rounds", ["1: 1000 sc in mc", "2-20: sc around"]],
  ["ends of different widths", ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6"]],
  ["a closed start", ["1: 6 sc in mc", "2: inc x6", "3-50: sc around", "51: dec x6"]],
  ["a bead on a thin tube", ["1: 8 sc in mc", "2-20: sc around", "21: inc x8", "22: inc x16", "23-30: sc around", "31: dec x16", "32: dec x8", "33-50: sc around"]],
])("closes %s", (_, rounds) => {
  for (const options of ["", "stuff 0%"]) {
    const { stitches, skin, radius } = ring(options, ...rounds);
    for (const numbers of [stitches, skin.positions, skin.normals, [radius]]) expect(numbers.every(Number.isFinite)).toBe(true);
    // The shader divides by the length of each axis of a stitch.
    let shortest = Infinity;
    for (let i = 0; i < stitches.length; i += 4) {
      if (i % 16 < 12) shortest = Math.min(shortest, Math.hypot(...stitches.subarray(i, i + 3)));
    }
    expect(shortest).toBeGreaterThan(0.001);
  }
});

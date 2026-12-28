// Checks the panels, which are flat pieces in rows, and the boxes that they
// build.
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { MAX_STITCHES, parsePattern } from "./notation.js";

/** @typedef {import("./vector.js").Vec3} Vec3 */
/** @typedef {import("./assembly.js").Toy} Toy */
/** @typedef {import("./notation.js").Piece} Piece */

const [RED, BLUE, GRAY, GREEN] = ["#ff0000", "#0000ff", "#aaaaaa", "#00ff00"];
/** The height of a row of single crochets. */
const ROW = 0.93;

/** What the page says about a pattern, each problem with its line.
 *  @param {string[]} lines */
const problems = (...lines) => {
  const pattern = parsePattern(lines.join("\n"));
  return [
    ...pattern.problems.map(({ line, message }) => `${line}: ${message}`),
    ...(assemble(pattern)?.problems ?? []).map(({ seam, message }) => `${seam === null ? pattern.frontLine : pattern.seams[seam]?.line}: ${message}`),
  ];
};

/** Draws a toy whose pattern has no problem.
 *  @param {string[]} lines @returns {Toy} */
const toy = (...lines) => {
  expect(problems(...lines)).toEqual([]);
  return /** @type {Toy} */ (assemble(parsePattern(lines.join("\n"))));
};

/** The lines of a panel.
 *  @param {string} name What follows "piece", without the word "panel".
 *  @param {number} stitches @param {number} rows */
const panel = (name, stitches, rows) => [`piece ${name} panel`, `1: ${stitches} sc in ch ${stitches}`, `2-${rows}: sc across`];

/** The least and the greatest coordinate of the stitches in one yarn along
 *  each axis.
 *  @param {Toy} model @param {string} color */
const extents = ({ stitches, colors }, color) => [0, 1, 2].map((axis) => {
  const feet = colors.flatMap((c, i) => c === color ? [stitches[16 * i + 12 + axis] ?? 0] : []);
  return { low: Math.min(...feet), high: Math.max(...feet), size: Math.max(...feet) - Math.min(...feet), middle: (Math.min(...feet) + Math.max(...feet)) / 2 };
});

/** @param {ReturnType<typeof extents>} found */
const middles = (found) => found.map(({ middle }) => middle);
/** @param {ReturnType<typeof extents>} found */
const sizes = (found) => found.map(({ size }) => size);

/** Checks that some numbers are near the ones that a test expects.
 *  @param {number[]} numbers @param {number[]} goals @param {number} [most] */
const expectNear = (numbers, goals, most = 0.7) => {
  for (const [i, goal] of goals.entries()) {
    expect(Math.abs((numbers[i] ?? NaN) - goal), `[${numbers.map((n) => n.toFixed(2))}] is near [${goals}]`).toBeLessThan(most);
  }
};

const FLOOR = [...panel(`Floor @${GRAY}`, 12, 10), "top Floor 5", "front Floor 1"];
/** Half of the floor from left to right, and from the front to the back. */
const [HALF, DEEP] = [6, 5 * ROW];

describe("the notation of a panel", () => {
  it("starts from a chain and works in rows", () => {
    const { pieces, problems: found, stitches } = parsePattern("piece Wall x2 @#f00 panel\nRow 1: 12 sc in ch 12 (12)\nRow 2-8: sc across (12)");
    expect(found).toEqual([]);
    expect(pieces).toHaveLength(2);
    expect(pieces[0]).toMatchObject({ panel: true, stuffing: 0, chain: 12 });
    expect(pieces[0]?.rounds.map(({ count }) => count)).toEqual(Array(8).fill(12));
    expect(stitches).toBe(192);
    expect(parsePattern("piece Wall\n1: 6 sc in mc").pieces[0]?.panel).toBe(false);
  });

  it.each([
    [["piece A panel", "1: 6 sc in mc"], '2: Row 1 of a panel starts from a chain, such as "12 sc in ch 12".'],
    [["piece A panel", "1: 24 sc in ch 12"], "2: Row 1 of a panel works along one side of the chain, so 24 stitches need a chain of 24, not 12."],
    [["piece A panel stuff 50%"], "1: A is a panel, which is one flat layer, so it cannot hold stuffing."],
    [["piece A panel", "1: 6 sc in ch 6", "piece B", "1: 6 sc in mc", "sew B to A 1:5-2"], "5: Stitches 5-2 pass the end of round 1, but the rows of A do not close into a ring."],
    [[...panel("A", 6, 4), "sew A to A 1"], '4: The seam joins A to itself, but a panel cannot close into a ring. Work the piece in rounds, such as "36 sc in mc".'],
    [["piece A", "1: 6 sc in mc", "2: (sc across) x2"], '3: "across" cannot stand inside a group. Put it after the group.'],
  ])("reports a problem in %j", (lines, message) => {
    expect(problems(...lines)).toContain(message);
  });

  it("takes no stuffing in any order of the options", () => {
    expect(problems("piece A panel stuff 0%", "1: 6 sc in ch 6", "piece B stuff 0% panel @#f00", "1: 6 sc in ch 6")).toEqual([]);
  });

  it("counts each stitch twice against the limit", () => {
    const rows = MAX_STITCHES / 2 / 1_000;
    expect(problems(...panel("A", 1_000, rows))).toEqual([]);
    expect(problems(...panel("A", 1_000, rows + 1))).toEqual([
      `3: The pattern has more than ${MAX_STITCHES} stitches, because each stitch of a panel counts twice.`,
    ]);
  });
});

describe("the model of a panel", () => {
  /** @param {string[]} lines */
  const model = (...lines) => {
    const { pieces, problems: found } = parsePattern(lines.join("\n"));
    expect(found).toEqual([]);
    return shapePiece(/** @type {Piece} */ (pieces[0]));
  };

  it("is flat, and as wide and high as its rows", () => {
    // A few long rows gather to a dish when the piece is not a panel.
    for (const [stitches, rows] of /** @type {const} */ ([[12, 10], [30, 3], [4, 40]])) {
      const { rings } = model(...panel("A", stitches, rows));
      for (const [i, { y, width, depth }] of rings.entries()) {
        expect(y).toBeCloseTo(-i * ROW, 5);
        expect(Math.abs(width - stitches)).toBeLessThan(0.5);
        expect(depth).toBeLessThan(0.7);
      }
    }
  });

  it("closes the fabric at both ends", () => {
    const { skin, rings } = model(...panel("A", 6, 4));
    /** The height of each vertex of the skin that faces exactly up or down.
     *  @param {number} facing */
    const caps = (facing) => [...skin.stitch.keys()].filter((i) => skin.normals[3 * i + 1] === facing).map((i) => skin.positions[3 * i + 1] ?? NaN);
    expect(caps(1)).toHaveLength(1);
    expect(caps(-1)).toEqual([expect.closeTo(rings.at(-1)?.y ?? NaN, 5)]);
  });

  it("narrows with its rows", () => {
    const { rings } = model("piece A panel", "1: 8 sc in ch 8", "2: dec, 4 sc, dec", "3: dec, 2 sc, dec", "4: 2 dec");
    for (const [i, count] of [8, 8, 6, 4, 2].entries()) expect(Math.abs((rings[i]?.width ?? 0) - count)).toBeLessThan(0.5);
  });

  it("has each stitch on both faces, and turns after each row", () => {
    const { stitches, colors } = model("piece A @#aaaaaa panel", "1: @#f00 1 sc, @#aaaaaa 5 sc in ch 6", "2: @#00f 1 sc, @#aaaaaa 5 sc");
    /** @param {string} color */
    const feet = (color) => colors.flatMap((c, i) => c === color ? [[...stitches.subarray(16 * i + 12, 16 * i + 15)]] : []);
    const [first, second] = [feet(RED), feet(BLUE)];
    // The last row adds a loop along the edge for each of its stitches.
    expect([first.length, second.length]).toEqual([2, 4]);
    expect((first[0]?.[2] ?? 0) * (first[1]?.[2] ?? 0)).toBeLessThan(0);
    for (const [x = 0] of first) expect(x).toBeGreaterThan(2);
    for (const [x = 0] of second) expect(x).toBeLessThan(-1.5);
  });
});

describe("a box of panels", () => {
  /** Draws a red wall on an edge of the floor.
   *  @param {number} stitches @param {string} place */
  const wall = (stitches, place) => extents(toy(...FLOOR, ...panel(`Wall @${RED}`, stitches, 8), `sew Wall 1 to ${place}`), RED);
  /** The middle and the size of a wall, from the middle of the floor.
   *  @type {[place: string, stitches: number, middle: Vec3, size: Vec3][]} */
  const WALLS = [
    ["Floor 1 up", 12, [0, 4 * ROW, DEEP], [2 * HALF, 8 * ROW, 0.6]],
    ["Floor 10 up", 12, [0, 4 * ROW, -DEEP], [2 * HALF, 8 * ROW, 0.6]],
    ["Floor up", 12, [0, 4 * ROW, -DEEP], [2 * HALF, 8 * ROW, 0.6]],
    ["Floor 1-10:left up", 10, [-HALF, 4 * ROW, 0], [0.6, 8 * ROW, 2 * DEEP]],
    ["Floor 1-10:right up", 10, [HALF, 4 * ROW, 0], [0.6, 8 * ROW, 2 * DEEP]],
    ["Floor 1 down", 12, [0, -4 * ROW, DEEP], [2 * HALF, 8 * ROW, 0.6]],
  ];

  it.each(WALLS)("stands a flat wall on the edge %s", (place, stitches, middle, size) => {
    const drawn = toy(...FLOOR, ...panel(`Wall @${RED}`, stitches, 8), `sew Wall 1 to ${place}`);
    const [floor, found] = [extents(drawn, GRAY), extents(drawn, RED)];
    expectNear(middles(found).map((x, axis) => x - (middles(floor)[axis] ?? 0)), middle);
    expectNear(sizes(found), size, 1.1);
  });

  it("evens out a stitch or two between two edges, but not an overhang", () => {
    // Ten rows are 9.3 stitches high.
    const side = (/** @type {number} */ stitches) => wall(stitches, "Floor 1-10:left up")[2]?.size ?? 0;
    for (const stitches of [8, 9, 10, 11, 12]) expect(side(stitches), `${stitches} stitches`).toBeCloseTo(10 * ROW, 1);
    expect(side(14) - side(10)).toBeGreaterThan(4);
    const end = (/** @type {number} */ stitches) => wall(stitches, "Floor 1 up")[0]?.size ?? 0;
    expect(end(14)).toBeCloseTo(end(12), 1);
  });

  it("evens out the edges of a long floor", () => {
    const floor = [...panel(`Floor @${GRAY}`, 12, 18), "top Floor 9", "front Floor 1"];
    const wall = toy(...floor, ...panel(`Wall @${RED}`, 20, 8), "sew Wall 1 to Floor 1-18:left up");
    expect(extents(wall, RED)[2]?.size).toBeCloseTo(18 * ROW, 1);
  });

  it("keeps the width of a narrow strap", () => {
    const strap = [...panel(`Strap @${RED}`, 3, 8), "sew Strap 1 to Floor 1-5:left up"];
    expect(extents(toy(...FLOOR, ...strap), RED)[2]?.size).toBeLessThan(3);
  });

  it("evens out a lid against the width that its wall has in the box", () => {
    const end = [...panel("End", 14, 8), "sew End 1 to Floor 1 up"];
    const model = toy(...FLOOR, ...end, ...panel(`Lid @${RED}`, 12, 10), "sew Lid 1 to End back");
    expect(extents(model, RED)[0]?.size).toBeCloseTo(extents(model, GRAY)[0]?.size ?? 0, 1);
  });

  const BOX = [
    ...FLOOR, ...panel(`End x2 @${GRAY}`, 12, 8), ...panel(`Side x2 @${GRAY}`, 10, 8),
    "sew End 1 to Floor 1 up, 10 up", "sew Side 1 to Floor 1-10:left up, 1-10:right up",
  ];

  it.each([
    ["a pose", ["sew Lid 1 to End.1 back"]],
    ["both edges", ["sew Lid 1 to End.1", "sew Lid to End.2"]],
  ])("closes with a flat lid that names %s", (_, seams) => {
    const model = toy(...BOX, ...panel(`Lid @${RED}`, 12, 10), ...seams);
    const [box, lid] = [extents(model, GRAY), extents(model, RED)];
    expectNear(sizes(lid), [2 * HALF, 0.6, 2 * DEEP], 1.1);
    expectNear([lid[0]?.middle ?? 0, lid[2]?.middle ?? 0], [box[0]?.middle ?? 0, box[2]?.middle ?? 0]);
    expect(Math.abs((lid[1]?.high ?? 0) - (box[1]?.high ?? 0))).toBeLessThan(0.7);
  });

  it("reports a third seam of a lid, but not a wall or a lid that both of its edges attach", () => {
    const edges = [...BOX, ...panel("Lid", 12, 10), "sew Lid 1 to End.1", "sew Lid to End.2"];
    expect(problems(...edges, "sew Lid 1-10:1 to Side.1")).toEqual([
      "19: Other seams already join Lid to Side.1, so this seam does not attach either of them. Remove the seam that you do not need.",
    ]);
    // The first wall carries the lid, which has no seam of its own.
    const walls = [...FLOOR, ...panel("End x2", 12, 8), ...panel("Lid", 12, 10), "sew End 1 to Floor 1 up, 10 up", "sew End to Lid 1 back, 10"];
    expect(problems(...walls)).toEqual([]);
  });

  it("does not report two places on an edge while the front line is wrong", () => {
    const post = ["piece Post", "1: 6 sc in mc", "2: inc x6", "3-9: sc around", ...panel("Fin", 5, 5), "piece Dot x2", "1: 4 sc in mc", "top Post 5:1"];
    const seams = ["sew Fin 1 to Post 5:1", "sew Dot to Fin 3:front 1 apart"];
    expect(problems(...post, "front Post 5:1", ...seams)).toEqual([expect.stringMatching(/^11: The top line and the front line/)]);
    expect(problems(...post, "front Post 1", ...seams)).toEqual([]);
  });

  it("does not report the turn of a flat panel on an edge while the front line is wrong", () => {
    const post = ["piece Post", "1: 6 sc in mc", "2: inc x6", "3-9: sc around", ...panel("Fin", 5, 5), ...panel("Window", 4, 3), "top Post 5:1"];
    const seams = ["sew Fin 1 to Post 5:1", "sew Window to Fin 3:left turn Window 2 up"];
    expect(problems(...post, "front Post 5:1", ...seams)).toEqual([expect.stringMatching(/^12: The top line and the front line/)]);
    expect(problems(...post, "front Post 1", ...seams)).toEqual([]);
    // The place on Post is not a side, so no front line makes the turn right.
    expect(problems(...post, "front Post 5:1", "sew Window to Post 1 turn Window 2 up")).toHaveLength(2);
  });

  it.each([
    ["a middle row and a stitch of one face", ["top Floor 5", "front Floor 6:3"], false],
    ["two edges", ["top Floor 10", "front Floor 1"], false],
    ["a middle row and an edge", ["top Floor 5", "front Floor 1"], true],
    ["an edge and a middle row", ["top Floor 10", "front Floor 5"], true],
    ["an edge and a stitch", ["top Floor 1", "front Floor 1:3"], true],
  ])("reads %s as the top and the front", (_, lines, fits) => {
    expect(problems(...panel("Floor", 12, 10), ...lines)).toEqual(fits ? [] : [
      "5: The top line and the front line name places that face the same way or opposite ways, so the page cannot tell the front. Name both on the main piece, a middle row or a stitch in one line and row 1 in the other line.",
    ]);
  });

  /** The box with a lid whose row 1 is red on its right half.
   *  @param {number} [rows] @param {string[]} seams */
  const lid = (rows = 10, ...seams) => [
    ...BOX, "piece Lid panel", `1: @${RED} 6 sc, @${BLUE} 6 sc in ch 12`, `2-${rows}: @${GREEN} sc across`,
    ...(seams.length ? seams : ["sew Lid 1 to End.1", "sew Lid to End.2"]),
  ];

  it.each([8, 9, 10, 11])("stretches or gathers a lid of %i rows to reach both walls", (rows) => {
    const model = toy(...lid(rows));
    const [box, found] = [extents(model, GRAY)[2], extents(model, GREEN)[2]];
    expect(Math.abs((found?.low ?? NaN) - (box?.low ?? 0))).toBeLessThan(0.5);
  });

  it("reports a lid that is too short", () => {
    expect(problems(...lid(6))).toEqual([
      "18: Lid is too short to reach from its first place to this place on End. It has 6 rounds and needs about 10.",
    ]);
  });

  it.each([0, 1])("turns a lid with two sewn edges by the turn of seam %i", (index) => {
    /** How far to the right of the blue half of row 1 the red half lies.
     *  @param {string} turn */
    const offset = (turn) => {
      const seams = ["sew Lid 1 to End.1", "sew Lid to End.2"].map((seam, i) => i === index ? `${seam} turn ${turn}` : seam);
      const model = toy(...lid(10, ...seams));
      expect(extents(model, GREEN)[1]?.size).toBeLessThan(0.7);
      return (extents(model, RED)[0]?.middle ?? 0) - (extents(model, BLUE)[0]?.middle ?? 0);
    };
    expect(offset("Lid 5 up")).toBeCloseTo(6, 0);
    expect(offset("Lid 5 down")).toBeCloseTo(-6, 0);
  });

  it("does not depend on a second seam between two walls", () => {
    const lines = [...BOX, "sew Side.1 1-8:1 to End.1 1-8:left"];
    expect(problems(...lines)).toEqual([
      "14: Other seams already join Side.1 to End.1, so this seam does not attach either of them. Remove the seam that you do not need.",
    ]);
    expect(assemble(parsePattern(lines.join("\n")))?.stitches).toEqual(toy(...BOX).stitches);
  });

  it("leans a roof by the angle of its pose", () => {
    const [, height, depth] = extents(toy(...BOX, ...panel(`Roof @${RED}`, 12, 10), "sew Roof 1 to End.1 back 45"), RED);
    expectNear([height?.size ?? 0, depth?.size ?? 0], [DEEP * 2 * Math.SQRT1_2, DEEP * 2 * Math.SQRT1_2], 1);
  });

  it("bends a long panel between two edges as a strap", () => {
    const strap = [...panel(`Strap @${RED}`, 3, 30), "sew Strap 1 to Side.1 up", "sew Strap to Side.2 up"];
    const model = toy(...BOX, ...strap);
    const [x, y] = extents(model, RED);
    expect(y?.size).toBeGreaterThan(6);
    expectNear([x?.middle ?? 0], [extents(model, GRAY)[0]?.middle ?? 0]);
  });

  it("bends a short strap up between two walls that face away from each other", () => {
    /** How far the strap rises over the higher one of its two places.
     *  @param {string} first @param {string} second @param {number} row */
    const rise = (first, second, row) => {
      const model = toy(...BOX, ...panel(`Strap @${RED}`, 3, 15), `sew Strap 1 to ${first}`, `sew Strap to ${second}`);
      return (extents(model, RED)[1]?.high ?? 0) - (extents(model, GRAY)[1]?.low ?? 0) - row * ROW;
    };
    expect(rise("Side.1 6:left", "Side.2 6:right", 5.5)).toBeGreaterThan(1.5);
    expect(rise("Side.1 6:left", "Side.2", 8)).toBeGreaterThan(1);
    expect(rise("Side.1", "Side.2 6:right", 8)).toBeGreaterThan(1);
  });

  it("bends a strap away from the round side that holds both of its ends", () => {
    const ball = [
      `piece Ball @${GRAY}`, "1: 6 sc in mc", "2: inc x6",
      ...Array.from({ length: 10 }, (_, i) => `${i + 3}: (${i + 1} sc, inc) x6`), "13-24: sc around",
      ...Array.from({ length: 10 }, (_, i) => `${i + 25}: (${10 - i} sc, dec) x6`), "top Ball 1", "front Ball 18:1",
    ];
    const model = toy(...ball, ...panel(`Strap @${RED}`, 3, 13), "sew Strap 1 to Ball 13:front", "sew Strap to Ball 24:front");
    const middle = extents(model, RED)[1]?.middle ?? 0;
    /** How far a yarn reaches to the front beside the middle of the strap.
     *  @param {string} color */
    const front = (color) => Math.max(...model.colors.flatMap((c, i) => {
      const [x = 0, y = 0, z = 0] = model.stitches.subarray(16 * i + 12, 16 * i + 15);
      return c === color && Math.abs(y - middle) < ROW && Math.abs(x) < 1.5 ? [z] : [];
    }));
    expect(front(RED)).toBeGreaterThan(front(GRAY) + 0.3);
  });

  it("leads straight between the ends of two posts of different heights", () => {
    /** @param {string} name @param {number} rounds */
    const post = (name, rounds) => [`piece ${name} @${GRAY}`, "1: 6 sc in mc", "2: inc x6", `3-${rounds}: sc around`];
    const floor = [...panel(`Floor @${GRAY}`, 20, 10), "top Floor 5", "front Floor 1"];
    const model = toy(...floor, ...post("Low", 8), ...post("High", 10), "sew Low 1 to Floor 5:3 up", "sew High 1 to Floor 5:18 up",
      ...panel(`Plank @${RED}`, 4, 14), "sew Plank 1 to Low", "sew Plank to High");
    expect(extents(model, RED)[1]?.high).toBeLessThan((extents(model, GRAY)[1]?.high ?? 0) + 2.5);
  });

  it("bends a strap away from the outer side of a wreath", () => {
    const wreath = [`piece Wreath @${GRAY}`, "1: 12 sc in mc", "2-80: sc around", "sew Wreath to Wreath 1", "top Wreath 1", "front Wreath 1:1"];
    const model = toy(...wreath, ...panel(`Strap @${RED}`, 3, 6), "sew Strap 1 to Wreath 1", "sew Strap to Wreath 6");
    const [middleX = 0, middleY = 0] = middles(extents(model, GRAY));
    /** How far the stitches of a yarn are from the middle of the hole.
     *  @param {string} color */
    const radii = (color) => model.colors.flatMap((c, i) => {
      const [x = 0, y = 0] = model.stitches.subarray(16 * i + 12, 16 * i + 14);
      return c === color ? [Math.hypot(x - middleX, y - middleY)] : [];
    });
    // The strap lies on the outer side. A straight one cuts into the ring.
    expect(Math.min(...radii(RED))).toBeGreaterThan(Math.max(...radii(GRAY)) - 0.7);
  });

  it("twists a strap when only one of its ends turns", () => {
    const strap = (/** @type {string} */ turn) =>
      extents(toy(...BOX, ...panel(`Strap @${RED}`, 3, 14), "sew Strap 1 to Side.1", `sew Strap to Side.2${turn}`), RED);
    // The turned end stands on the wall by its corner.
    expect(strap("")[0]?.high).toBeLessThan(HALF + 0.5);
    expect(strap(" turn 90")[0]?.high).toBeGreaterThan(HALF + 0.9);
  });

  it("stands a low wall on its edge without a gap", () => {
    const [, height] = extents(toy(...FLOOR, ...panel(`Wall @${RED}`, 12, 2), "sew Wall 1 to Floor 1 up"), RED);
    expect(height?.low).toBeLessThan(0.1);
  });

  it("leads straight between the edges of two walls of different depths", () => {
    const walls = [...panel(`Deep @${GRAY}`, 10, 8), "sew Deep 1 to Floor 1-10:left up", ...panel(`Narrow @${GRAY}`, 5, 8), "sew Narrow 1 to Floor 1-10:right up"];
    const front = [...panel(`Front @${RED}`, 8, 13), "sew Front 1 to Deep 1-8:front", "sew Front to Narrow 1-8:front"];
    const model = toy(...FLOOR, ...walls, ...front);
    expect(extents(model, RED)[2]?.high).toBeLessThan((extents(model, GRAY)[2]?.high ?? 0) + 0.7);
  });

  it("puts the right side of each wall outside", () => {
    // A right-handed person sees stitch 1 of row 1 on the right.
    for (const [place, axis, sign] of /** @type {const} */ ([["1", 0, 1], ["10", 0, -1], ["1-10:left", 2, 1], ["1-10:right", 2, -1]])) {
      const wall = [`piece Wall @${RED} panel`, `1: @${RED} 5 sc, @${BLUE} 5 sc in ch 10`, `2: @${GREEN} sc across`];
      const model = toy(...FLOOR, ...wall, `sew Wall 1 to Floor ${place} up`);
      const [red, blue] = [RED, BLUE].map((color) => extents(model, color)[axis]?.middle ?? 0);
      expect(((red ?? 0) - (blue ?? 0)) * sign, place).toBeGreaterThan(4);
    }
  });

  it("folds a lid from its last row when its seam does not name a row", () => {
    const end = [...panel("End", 12, 8), "sew End 1 to Floor 1 up"];
    const [, height, depth] = extents(toy(...FLOOR, ...end, ...panel(`Lid @${RED}`, 12, 10), "sew Lid to End back"), RED);
    expect(height?.size).toBeLessThan(0.7);
    expect(depth?.size).toBeGreaterThan(8);
  });

  it("stands a panel along the edge that a single row names", () => {
    const flag = extents(toy(...FLOOR, ...panel(`Flag @${RED}`, 6, 3), "sew Flag 1 to Floor 5:left"), RED);
    expectNear(sizes(flag), [3 * ROW, 0.6, 6], 1.1);
  });

  it("reports two places beside each other on an edge", () => {
    expect(problems(...FLOOR, ...panel("Wall x2", 4, 4), "sew Wall 1 to Floor 5:left 3 apart")).toEqual([
      '9: Floor has only an edge on that side, so two places do not fit beside each other there. Name other rounds for each place, such as "Floor 1:left, 10:left".',
    ]);
  });
});

describe("a panel on a surface", () => {
  const WALL = [...panel(`Wall @${GRAY}`, 14, 12), "top Wall", "front Wall 6"];
  const WINDOW = panel(`Window @${RED}`, 6, 3);

  it("lies flat on a wall", () => {
    const model = toy(...WALL, ...WINDOW, "sew Window to Wall 8:front");
    const [wall, window] = [extents(model, GRAY), extents(model, RED)];
    expectNear(sizes(window), [6, 3 * ROW, 0.6], 1.1);
    expectNear(middles(window).slice(0, 2), [wall[0]?.middle ?? 0, (wall[1]?.low ?? 0) + 7.5 * ROW]);
    expect(window[2]?.middle).toBeGreaterThan(wall[2]?.high ?? 0);
    const turned = extents(toy(...WALL, ...WINDOW, "sew Window to Wall 6-8:front turn 90"), RED);
    expectNear(sizes(turned), [3 * ROW, 6, 0.6], 1.1);
  });

  it("lies flat on each side of a box", () => {
    const box = [...FLOOR, ...panel(`Side x2 @${GRAY}`, 10, 8), "sew Side 1 to Floor 1-10:left up, 1-10:right up"];
    for (const [side, copy, sign] of /** @type {const} */ ([["left", 1, -1], ["right", 2, 1]])) {
      const window = extents(toy(...box, ...WINDOW, `sew Window to Side.${copy} 5:${side}`), RED);
      expectNear(sizes(window), [0.6, 3 * ROW, 6], 1.1);
      expect((window[0]?.middle ?? 0) * sign).toBeGreaterThan(HALF);
    }
  });

  it("has its last row at the top of a wall and at the back of a floor", () => {
    const flag = ["piece Flag panel", `1: @${RED} 6 sc in ch 6`, "2: sc across", `3-4: @${BLUE} sc across`];
    const upright = toy(...WALL, ...flag, "sew Flag to Wall 6:front");
    expect((extents(upright, BLUE)[1]?.middle ?? 0) - (extents(upright, RED)[1]?.middle ?? 0)).toBeGreaterThan(1.5);
    const level = toy(...FLOOR, ...flag, "sew Flag to Floor 5:up");
    expect((extents(level, BLUE)[2]?.middle ?? 0) - (extents(level, RED)[2]?.middle ?? 0)).toBeLessThan(-1.5);
  });

  it("follows a round surface, or stands out from it by its row", () => {
    const ball = [
      `piece Ball @${GRAY}`, "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6",
      "6-14: sc around", "15: (3 sc, dec) x6", "top Ball 1", "front Ball 10:1",
    ];
    const [lying, standing] = ["Window", "Window 1"].map((name) => extents(toy(...ball, ...WINDOW, `sew ${name} to Ball 10:front`), RED));
    expect(lying?.[2]?.size).toBeGreaterThan(1);
    expect(lying?.[1]?.size).toBeGreaterThan(2);
    expect(lying?.[2]?.size).toBeLessThan(2.5);
    expect(standing?.[2]?.size).toBeGreaterThan(2.5);
    expect(standing?.[1]?.size).toBeLessThan(1.5);
  });

  it.each(["", " down", " up"])("follows a round surface with its sewn edge in the pose %j", (pose) => {
    const body = [
      `piece Body @${GRAY}`, "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6",
      "6: (4 sc, inc) x6", "7-20: sc around", "top Body 20", "front Body 10:1",
    ];
    const cape = [`piece Cape @${GREEN} panel`, `1: @${RED} 2 sc, @${BLUE} 6 sc, @${RED} 2 sc in ch 10`, `2-6: @${GREEN} sc across`];
    const model = toy(...body, ...cape, `sew Cape 1 to Body 12:back${pose}`);
    const [corners, middle] = [extents(model, RED), extents(model, BLUE)];
    expect((corners[2]?.high ?? 0) - (middle[2]?.low ?? 0)).toBeGreaterThan(1.2);
    expect(Math.abs((corners[1]?.high ?? 0) - (middle[1]?.high ?? 0))).toBeLessThan(0.7);
  });

  it("turns a panel by a stitch at the end of its row", () => {
    const wall = [...panel(`Wall @${RED}`, 10, 5), "sew Wall 1 to Post turn Wall 3:1 front"];
    const post = [`piece Post @${GRAY}`, "1: 6 sc in mc", "2: inc x6", "3-9: sc around", "top Post", "front Post 5:1"];
    expect(extents(toy(...post, ...wall), RED)[2]?.size).toBeLessThan(0.7);
  });

  it("has its row 1 at the front of a gentle slope", () => {
    const ball = [`piece Ball @${GRAY}`, "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6", "6-14: sc around", "top Ball 1", "front Ball 10:1"];
    const flag = ["piece Flag panel", `1: @${RED} 4 sc in ch 4`, "2: sc across", `3-4: @${BLUE} sc across`];
    const model = toy(...ball, ...flag, "sew Flag to Ball 3:left");
    expect((extents(model, BLUE)[2]?.middle ?? 0) - (extents(model, RED)[2]?.middle ?? 0)).toBeLessThan(-1.5);
  });

  it("counts the stitches of every second row from the other end", () => {
    /** @param {number} row */
    const dot = (row) => {
      const model = toy(...WALL, `piece Dot @${RED}`, "1: 6 sc in mc", `sew Dot to Wall ${row}:2`);
      return (extents(model, RED)[0]?.middle ?? 0) - (extents(model, GRAY)[0]?.middle ?? 0);
    };
    expect(dot(5)).toBeCloseTo(5.5, 0);
    expect(dot(6)).toBeCloseTo(-5.5, 0);
  });

  it("turns on a wall so that its row 1 is at the top", () => {
    const flag = ["piece Flag panel", `1: @${RED} 6 sc in ch 6`, `2-5: @${BLUE} sc across`];
    const model = toy(...WALL, ...flag, "sew Flag to Wall 5:front turn Flag 1 up");
    const [wall, first, rest] = [GRAY, RED, BLUE].map((color) => extents(model, color));
    expect((first?.[1]?.middle ?? 0) - (rest?.[1]?.middle ?? 0)).toBeGreaterThan(1.5);
    const height = Math.max(first?.[1]?.high ?? 0, rest?.[1]?.high ?? 0) + Math.min(first?.[1]?.low ?? 0, rest?.[1]?.low ?? 0);
    expectNear([height / 2], [(wall?.[1]?.low ?? 0) + 4.5 * ROW]);
  });

  it("stands along the longer side of the place that its row names", () => {
    const [level, upright] = ["5", "2-8"].map((rows) => sizes(extents(toy(...WALL, ...WINDOW, `sew Window 1 to Wall ${rows}:front`), RED)));
    expectNear(level ?? [], [6, 0.6, 3 * ROW], 1.1);
    expectNear(upright ?? [], [0.6, 6, 3 * ROW], 1.1);
  });

  it("stands along the stitches of whole rows that are wider than they are high", () => {
    expectNear(sizes(extents(toy(...WALL, ...WINDOW, "sew Window 1 to Wall 2-8"), RED)), [6, 0.6, 3 * ROW], 1.1);
  });

  it("keeps its width when it stands on a face", () => {
    const width = (/** @type {string} */ place) =>
      extents(toy(...WALL, ...panel(`Shelf @${RED}`, 10, 6), `sew Shelf 1 to Wall ${place}`), RED)[0]?.size ?? 0;
    expect(width("5:front 12 wide")).toBeCloseTo(width("5:front"), 1);
  });

  it("carries a flat circle on its edge", () => {
    const model = toy(...WALL, `piece Disc @${RED}`, "1: 6 sc in mc", "2: inc x6", "sew Disc to Wall 5:left");
    expect(extents(model, RED)[0]?.size).toBeLessThan(1);
  });

  it("lies flat against a piece that it carries", () => {
    const shelf = [...panel(`Shelf @${BLUE}`, 6, 8), `piece Dot @${RED}`, "1: 6 sc in mc"];
    const model = toy(...WALL, ...shelf, "sew Shelf 1 to Wall 5:front", "sew Shelf to Dot 1");
    const [board, dot] = [extents(model, BLUE), extents(model, RED)];
    expectNear([dot[0]?.middle ?? 0, dot[2]?.middle ?? 0], [board[0]?.middle ?? 0, board[2]?.middle ?? 0]);
  });

  it("carries a second box on its face", () => {
    const cab = [
      ...panel(`Base @${BLUE}`, 12, 6), "sew Base to Floor 1-6:up", ...panel(`Wall @${RED}`, 12, 5), "sew Wall 1 to Base 1 up",
    ];
    const model = toy(...FLOOR, ...cab);
    const [floor, wall] = [extents(model, GRAY), extents(model, RED)];
    expectNear([(wall[2]?.middle ?? 0) - (floor[2]?.middle ?? 0)], [DEEP]);
    expect(wall[1]?.low).toBeGreaterThan(floor[1]?.high ?? 0);
  });

  it("carries two parts beside each other", () => {
    const model = toy(...WALL, `piece Dot x2 @${RED} @${GREEN}`, "1: 6 sc in mc", "sew Dot to Wall 6:front 5 apart");
    const [left, right] = [RED, GREEN].map((color) => extents(model, color)[0]?.middle ?? 0);
    expect((right ?? 0) - (left ?? 0)).toBeCloseTo(6, 0);
  });
});

// Checks that a seam finds the sides of the finished toy, which it names in
// place of stitch numbers.
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { MAX_PIECES, MAX_STITCHES, parsePattern } from "./notation.js";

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

/** What the page says about a pattern, each problem with its line.
 *  @param {string[]} lines */
const problems = (...lines) => {
  const pattern = parsePattern(lines.join("\n"));
  return [
    ...pattern.problems.map(({ line, message }) => `${line}: ${message}`),
    ...(assemble(pattern)?.problems ?? []).map(({ seam, message }) => `${pattern.seams[seam]?.line}: ${message}`),
  ];
};

/** One column of the matrix of each stitch in one yarn.
 *  @param {Toy} model @param {string} color @param {number} column
 *  @returns {Vec3[]} */
const columns = ({ stitches, colors }, color, column) => colors.flatMap((c, i) =>
  c === color ? [/** @type {Vec3} */ ([...stitches.subarray(16 * i + 4 * column, 16 * i + 4 * column + 3)])] : []);

/** The middle of the stitches in one yarn.
 *  @param {Toy} model @param {string} color @returns {Vec3} */
const middle = (model, color) => {
  const feet = columns(model, color, 3);
  return /** @type {Vec3} */ ([0, 1, 2].map((axis) => feet.reduce((sum, p) => sum + (p[axis] ?? 0), 0) / feet.length));
};

/** @param {Vec3} a @param {Vec3} b @returns {Vec3} */
const between = (a, b) => /** @type {Vec3} */ (b.map((x, axis) => x - (a[axis] ?? 0)));

/** The angle of a direction around the upright axis, in degrees from the
 *  front to the right.
 *  @param {Vec3} direction */
const angle = ([x, , z]) => (Math.atan2(x, z) * 180) / Math.PI;

/** How far two angles lie apart, in degrees.
 *  @param {number} a @param {number} b */
const apart = (a, b) => Math.abs(((((a - b) % 360) + 540) % 360) - 180);

/** The extent of the stitches in one yarn along x and y.
 *  @param {Toy} model @param {string} color */
const extent = (model, color) => [0, 1].map((axis) => {
  const feet = columns(model, color, 3).map((p) => p[axis] ?? 0);
  return Math.max(...feet) - Math.min(...feet);
});

/** The rounds of a ball that closes to its neck.
 *  @param {number} repeats @param {number} plain The plain stitches of a
 *    repeat in the widest rounds.
 *  @param {"start" | "end"} at Where each repeat has its increase. */
const ball = (repeats, plain, at = "end") => {
  const group = (/** @type {number} */ n, /** @type {string} */ stitch) =>
    `(${at === "end" ? `${n} sc, ${stitch}` : `${stitch}, ${n} sc`}) x${repeats}`;
  return [
    `1: ${repeats} sc in mc`, "2: inc around",
    ...Array.from({ length: plain - 1 }, (_, i) => `${i + 3}: ${group(i + 1, "inc")}`),
    `${plain + 2}-${2 * plain + 2}: sc around`, `${2 * plain + 3}: ${group(plain - 1, "dec")}`,
  ];
};
/** The number of the first widest round of a ball. */
const widest = (/** @type {number} */ plain) => plain + 2;
const neck = (/** @type {number} */ plain) => 2 * plain + 3;

const BODY = [`piece Body @${GRAY}`, ...ball(6, 3)];
const SPOT = [`piece Spot @${RED} stuff 0%`, "1: 6 sc in mc"];
const EYES = [`piece Eye x2 @${RED} @${BLUE} stuff 0%`, "1: 4 sc in mc"];
const LIMB = ["1: 6 sc in mc", "2: (sc, inc) x3", "3-10: sc around"];
/** The angle of each side that a viewer sees around an upright toy. */
const AROUND = /** @type {const} */ ([["front", 0], ["right", 90], ["back", 180], ["left", -90]]);

describe("a side on the main piece", () => {
  it.each(AROUND)("lies at the %s in every round, whatever the counts", (side, goal) => {
    // The front is at stitch 4 of a round of 12, and the widest rounds hold
    // 24 stitches.
    const body = [`piece Body @${GRAY}`, "1: 6 sc in mc", "2: inc around", "3: sc around", "4: inc around",
      "5: 9 sc, inc, 14 sc", "6: 12 sc, 6 inc, 7 sc", "7-9: sc around", "10: (sc, dec, 7 sc) x3, sc", "top Body 1", "front Body 3:4"];
    for (let round = 2; round <= 10; round++) {
      const spot = middle(toy(...body, ...SPOT, `sew Spot to Body ${round}:${side}`), RED);
      expect(apart(angle(spot), goal), `round ${round}`).toBeLessThan(2);
    }
  });

  it("is where the front line puts the front", () => {
    for (const end of [1, neck(3)]) {
      const [stitch, side] = ["7", "front"].map((place) =>
        middle(toy(...BODY, `top Body ${end}`, "front Body 5:7", ...SPOT, `sew Spot to Body 5:${place}`), RED));
      expect(Math.hypot(...between(/** @type {Vec3} */ (stitch), /** @type {Vec3} */ (side)))).toBeLessThan(0.1);
    }
  });

  it.each([
    ["the last round is the top", ["top Body 9", "front Body 6-7:3"], ["front", "right", "back", "left"]],
    ["the piece lies on its side", ["front Body 1", "top Body 6-7:3"], ["up", "right", "down", "left"]],
    ["the front is at the last round", ["front Body 9", "top Body 6-7:3"], ["up", "right", "down", "left"]],
  ])("holds when %s", (_, lines, sides) => {
    const ways = { front: [0, 0, 1], back: [0, 0, -1], right: [1, 0, 0], left: [-1, 0, 0], up: [0, 1, 0], down: [0, -1, 0] };
    for (const side of sides) {
      const model = toy(...BODY, ...lines, ...SPOT, `sew Spot to Body 6-7:${side}`);
      // The stitches of the spot face away from the surface under it.
      const sum = columns(model, RED, 2).reduce((a, b) => /** @type {Vec3} */ (a.map((x, axis) => x + (b[axis] ?? 0))));
      const goal = ways[/** @type {keyof typeof ways} */ (side)];
      expect(sum.reduce((all, x, axis) => all + x * (goal[axis] ?? 0), 0) / Math.hypot(...sum), side).toBeGreaterThan(0.99);
    }
  });

  it("is the middle of a flat side and of an edge on a piece around a chain", () => {
    const flat = [`piece Slab @${GRAY} stuff 20%`, "1: 26 sc in ch 12", "2-9: sc around", "top Slab 1", "front Slab 5:7"];
    const [front, right, left] = ["front", "right", "left"].map((side) =>
      middle(toy(...flat, ...SPOT, `sew Spot to Slab 5:${side}`), RED));
    expect(Math.abs(front?.[0] ?? NaN)).toBeLessThan(0.2);
    expect(right?.[0]).toBeGreaterThan(5);
    expect(right?.[2]).toBeCloseTo(0, 0);
    expect(left?.[0]).toBeCloseTo(-(right?.[0] ?? 0), 0);
  });

  it("covers a range of rounds", () => {
    const lines = [...BODY, "top Body 1", "front Body 5:1", ...SPOT];
    const heights = ["4", "4-8", "8"].map((rounds) => middle(toy(...lines, `sew Spot to Body ${rounds}:left`), RED));
    for (const spot of heights) expect(apart(angle(spot), -90)).toBeLessThan(2);
    const [high = 0, both = 0, low = 0] = heights.map(([, y]) => y);
    expect(both).toBeCloseTo((high + low) / 2, 0);
  });

  it("takes a width, which tells how a flat piece lies", () => {
    const lines = [...BODY, "top Body 1", "front Body 5:1", `piece Ear @${RED} stuff 0%`, "1: 6 sc in mc", "2: inc x6", "3-6: sc around"];
    const [narrow = [], wide = []] = ["front", "front 4 wide"].map((side) => extent(toy(...lines, `sew Ear to Body 5-8:${side}`), RED));
    expect(narrow[1]).toBeGreaterThan(1.5 * (narrow[0] ?? 0));
    expect(wide[0]).toBeGreaterThan(1.5 * (wide[1] ?? 0));
  });

  it("belongs to a seam that names the piece under it first", () => {
    const model = toy(...BODY, "top Body 1", "front Body 5:1", "piece Base", ...ball(6, 5), `piece Limb @${RED}`, ...LIMB,
      "sew Body to Base 1", "sew Body 5:left to Limb");
    expect(apart(angle(middle(model, RED)), -90)).toBeLessThan(3);
  });
});

describe("two places apart", () => {
  const lines = [...BODY, "top Body 1", "front Body 4:4", ...EYES];

  it.each([["front", 0], ["back", 180]])("mirror each other on the %s", (side) => {
    for (const round of [3, 5, 9]) {
      for (const gap of [0, 1, 4, 5]) {
        const model = toy(...lines, `sew Eye to Body ${round}:${side} ${gap} apart`);
        const [first, second] = [middle(model, RED), middle(model, BLUE)];
        // The first copy is at the left of the viewer on every side.
        expect(first[0]).toBeLessThan(0);
        expect(second[0]).toBeCloseTo(-first[0], 1);
        expect(second[1]).toBeCloseTo(first[1], 2);
        expect(second[2]).toBeCloseTo(first[2], 1);
      }
    }
  });

  // Each front line names the middle of the long side or the stitch beside it,
  // which leaves the side a few degrees from the front.
  it.each([
    ["a piece around a chain of 12", ["piece Slab", "1: 24 sc in ch 12", "2-9: sc around"], [7, 8]],
    ["a piece around a chain of 16", ["piece Slab", "1: 32 sc in ch 16", "2-9: sc around"], [9, 10]],
    ["a flat piece around a chain", ["piece Slab stuff 0%", "1: 16 sc in ch 8", "2-9: sc around"], [5, 6]],
    ["a flat tube", ["piece Slab stuff 0%", "1: 6 sc in mc", "2: inc x6", "3-9: sc around"], [3, 4]],
  ])("mirror each other on the flat side of %s", (_, slab, fronts) => {
    for (const stitch of fronts) {
      for (const place of ["front 1 apart", "front 3 apart", "back 3 apart"]) {
        const model = toy(...slab, "top Slab 9", `front Slab 5:${stitch}`, ...EYES, `sew Eye to Slab 5:${place}`);
        const [first, second] = [middle(model, RED), middle(model, BLUE)];
        expect(first[0]).toBeLessThan(-0.7);
        expect(Math.abs(first[0] + second[0]), `${stitch} ${place}`).toBeLessThan(0.25);
      }
    }
  });

  it("have that many stitches between them", () => {
    const places = ["front 5 apart", "front 2 apart", "front 4 wide 2 apart"].map((place) => {
      const [x, , z] = middle(toy(...lines, `sew Eye to Body 5:${place}`), BLUE);
      return (Math.atan2(x, z) / (2 * Math.PI)) * 24;
    });
    expect(places[0]).toBeCloseTo(3, 1);
    expect(places[1]).toBeCloseTo(1.5, 1);
    expect(places[2]).toBeCloseTo(3, 1);
  });

  it("stand in the same order on the left side as on the right side", () => {
    for (const side of ["left", "right"]) {
      const model = toy(...lines, `sew Eye to Body 5:${side} 3 apart`);
      expect(middle(model, RED)[2]).toBeGreaterThan(1);
      expect(middle(model, BLUE)[2]).toBeLessThan(-1);
    }
    const lying = toy(...BODY, "front Body 1", "top Body 5:1", ...EYES, "sew Eye to Body 5:left 3 apart");
    expect(middle(lying, RED)[1]).toBeGreaterThan(middle(lying, BLUE)[1] + 2);
  });

  it("each take the pose", () => {
    const { seams } = parsePattern([...lines, "sew Eye to Body 5:front 5 apart down 40"].join("\n"));
    expect(seams.map(({ from, to, pose }) => [from.piece, to.stitches, pose])).toEqual([
      [1, { toward: "front", width: 1, offset: -3 }, [{ toward: "down", degrees: 40 }]],
      [2, { toward: "front", width: 1, offset: 3 }, [{ toward: "down", degrees: 40 }]],
    ]);
  });
});

describe("a side on a sewn piece", () => {
  /** The angle of a spot around the head, in degrees from the front.
   *  @param {string[]} body @param {string[]} head @param {string[]} seams
   *  @param {string} place */
  const onHead = (body, head, seams, place) => {
    const model = toy(...body, "piece Head @#00ff00", ...head, ...seams, ...SPOT, `sew Spot to ${place}`);
    return angle(between(middle(model, GREEN), middle(model, RED)));
  };

  // A head whose stitch 1 is anywhere does not need a turn. The rows are repeats
  // and plain stitches of the body and of the head.
  it.each(/** @type {const} */ ([
    ["end", 4, 5, 4, 5], ["end", 4, 7, 4, 7], ["end", 4, 8, 4, 8], ["start", 4, 7, 4, 7], ["start", 4, 8, 4, 8],
    ["start", 8, 2, 8, 2], ["start", 6, 3, 6, 2], ["end", 5, 4, 7, 3], ["end", 7, 3, 8, 4],
    ["end", 6, 9, 6, 5], ["start", 6, 5, 6, 11],
  ]))("holds with each increase at the %s of %i and %i, and %i and %i", (at, repeats, plain, headRepeats, headPlain) => {
    const lines = [`piece Body @${GRAY}`, ...ball(repeats, plain, at)];
    const head = ball(headRepeats, headPlain, at);
    for (const seam of ["Head to Body", "Head to Body 1", "Head 1 to Body", "Head 1 to Body 1"]) {
      const faces = [`top Body ${seam.endsWith("Body") ? neck(plain) : 1}`, `front Body ${widest(plain)}:1`];
      for (const [side, goal] of AROUND) {
        const found = onHead([...lines, ...faces], head, [`sew ${seam}`], `Head ${widest(headPlain)}:${side}`);
        expect(apart(found, goal), `${seam} ${side}`).toBeLessThan(3);
      }
    }
  });

  it("holds with the pose of the piece", () => {
    const upright = [...BODY, "top Body 9", "front Body 5:1"];
    for (const [pose, tilt] of /** @type {const} */ ([["", 0], ["turn 77", 0], ["front 20", 20], ["left 25 turn 200", 25]])) {
      const model = toy(...upright, `piece Head @${GREEN}`, ...ball(6, 3), `sew Head to Body ${pose}`, ...SPOT, "sew Spot to Head 5:right");
      const [x, y, z] = between(middle(model, GREEN), middle(model, RED));
      expect(x, pose).toBeGreaterThan(Math.cos((tilt * Math.PI) / 180) * 3);
      expect(Math.abs(z), pose).toBeLessThan(0.4);
      if (!pose.startsWith("left")) expect(Math.abs(y), pose).toBeLessThan(1.5);
    }
  });

  it("finds the upper side of an arm that points sideways", () => {
    const arm = [...BODY, "top Body 9", "front Body 5:1", `piece Arm x2 @${GRAY}`, ...LIMB, "sew Arm to Body 8:left, 8:right"];
    for (const copy of [1, 2]) {
      const [up, down] = ["up", "down"].map((side) => middle(toy(...arm, ...SPOT, `sew Spot to Arm.${copy} 5:${side}`), RED));
      expect(Math.abs((up?.[0] ?? 0) - (down?.[0] ?? 0))).toBeLessThan(1.5);
      expect((up?.[1] ?? 0) - (down?.[1] ?? 0)).toBeGreaterThan(2.5);
    }
  });
});

describe("a turn to a side", () => {
  const upright = [...BODY, "top Body 9", "front Body 5:1"];
  /** The direction from the green stitches of a toy to its red ones. */
  const facing = (/** @type {string[]} */ ...lines) => {
    const model = toy(...lines);
    return between(middle(model, GREEN), middle(model, RED));
  };
  // The head has a red patch at stitches 6 to 9 of its widest rounds.
  const face = (/** @type {number} */ repeats) => {
    const count = 4 * repeats;
    return [`piece Head @${GREEN}`, `1: ${repeats} sc in mc`, "2: inc around", `3: (sc, inc) x${repeats}`, `4: (2 sc, inc) x${repeats}`,
      `5-8: 5 sc, @${RED} 4 sc, @${GREEN} ${count - 9} sc`, `9: (2 sc, dec) x${repeats}`];
  };

  it.each([4, 6, 8])("brings the face of a head with %i repeats to the side", (repeats) => {
    for (const seam of ["Head to Body", "Head 1 to Body"]) {
      for (const [side, goal] of AROUND) {
        expect(apart(angle(facing(...upright, ...face(repeats), `sew ${seam} turn Head 5-8:6-9 ${side}`)), goal)).toBeLessThan(5);
      }
    }
  });

  it("keeps the side when the head leans", () => {
    const [x, , z] = facing(...upright, ...face(6), "sew Head to Body left 30 turn Head 5-8:6-9 front");
    expect(Math.abs(x)).toBeLessThan(0.3);
    expect(z).toBeGreaterThan(2);
  });

  it("adds the degrees of the pose, clockwise from outside", () => {
    // From above, a clockwise turn takes the front to the left.
    const [x, , z] = facing(...upright, ...face(6), "sew Head to Body turn 90 turn Head 5-8:6-9 front");
    expect(x).toBeLessThan(-2);
    expect(Math.abs(z)).toBeLessThan(0.3);
  });

  it.each([
    ["an upright body", upright, "Body"],
    ["the head of an upright body that starts there", [...BODY, "top Body 1", "front Body 5:1"], "Body 1"],
    ["the upper side of a lying body", [...BODY, "front Body 1", "top Body 5:1"], "Body 4:up"],
    ["the upper side of a body whose last round is its front", [...BODY, "front Body 9", "top Body 5:1"], "Body 7:up"],
  ])("points the snout of a head on %s to the front", (_, body, place) => {
    const snout = [`piece Head @${RED}`, "1: 6 sc in mc", "2: inc around", `3: @${GREEN} (sc, inc) x6`, "4: (2 sc, inc) x6",
      "5-9: sc around", "10: (2 sc, dec) x6", "11: (sc, dec) x6", "12: dec x6"];
    for (const stitches of ["1", "7-10"]) {
      const lines = [...body, ...snout, `sew Head 6:${stitches} to ${place} turn Head 1 front`];
      const [x, , z] = facing(...lines);
      expect(z).toBeGreaterThan(3);
      expect(Math.abs(x)).toBeLessThan(0.5);
      const model = toy(...lines, `piece Ear @${BLUE}`, "1: 6 sc in mc", "sew Ear to Head 6:up");
      expect(between(middle(model, GREEN), middle(model, BLUE))[1]).toBeGreaterThan(3);
    }
  });

  it("turns each copy", () => {
    const { seams, problems: found } = parsePattern([...BODY, "top Body 1", "front Body 5:1", ...EYES,
      "sew Eye to Body 5:front 3 apart turn Eye 1:2 up"].join("\n"));
    expect(found).toEqual([]);
    expect(seams.map(({ aim }) => aim)).toEqual([1, 2].map((piece) =>
      ({ place: { piece, rounds: [1, 1], stitches: [2, 2] }, toward: "up" })));
  });

  it("does not change the meaning of a piece named turn", () => {
    const { seams, problems: found } = parsePattern([...BODY, "piece Turn", ...LIMB, "sew Body to Turn 8:1 front"].join("\n"));
    expect(found).toEqual([]);
    expect(seams[0]).toEqual({ line: 12, from: { piece: 0, rounds: [9, 9], stitches: null },
      to: { piece: 1, rounds: [8, 8], stitches: [1, 1] }, pose: [{ toward: "front", degrees: 180 }] });
  });
});

describe("the notation of a side", () => {
  const lines = ["piece left", "1: 6 sc in mc", "2-3: inc around", "4-5: sc around", "piece Eye", "1: 4 sc in mc", "top left 1", "front left 4:1"];

  it.each([
    ["left 4:left", "left", 1, []],
    ["left 4 : LEFT 3 wide down 60", "left", 3, [{ toward: "down", degrees: 60 }]],
    ["left 4: front left", "front", 1, [{ toward: "left", degrees: 180 }]],
  ])("reads %s", (place, toward, width, pose) => {
    const { seams, problems: found } = parsePattern([...lines, `sew Eye to ${place}`].join("\n"));
    expect(found).toEqual([]);
    expect(seams).toEqual([{ line: 9, from: { piece: 1, rounds: [1, 1], stitches: null },
      to: { piece: 0, rounds: [4, 4], stitches: { toward, width, offset: 0 } }, pose }]);
  });

  it.each([
    ["sew Eye to left 4:top", '"top" is not a side. The sides are up, down, front, back, left, and right.'],
    ["sew Eye to left 4:left 0 wide", "A place is at least 1 stitch wide."],
    ["sew Eye to left 4:left 25 wide", "Round 4 of left has 24 stitches, but the place takes 25."],
    ["sew Eye to left 4:front 23 apart", "Round 4 of left has 24 stitches, but the place takes 25."],
    ["sew Eye to left 4:front 5 apart", "Eye has 1 copy to sew, but the seam names 2 places."],
    ["sew Eye to left 4:front 5", '"left 4:front 5" is not a place such as "Body 12:1-4" or "Body 12:left".'],
    ["sew Eye to left 4:3 5 apart", '"left 4:3 5 apart" is not a place such as "Body 12:1-4" or "Body 12:left".'],
    ["sew left 4:front 5 apart to Eye", 'Only the places after "to" can be "apart".'],
    ["sew Eye to left turn left 4:1 front", 'The seam turns Eye, so the place after "turn" must be on it.'],
    ["sew Eye to left turn Eye 1:1 up turn Eye 1:2 up", "A piece can turn only one of its places to a side."],
    ["sew Eye to left turn Eye front", 'Write a turn as degrees, such as "turn 90", or as a place and a side, such as "turn Head 7:1 front".'],
    ["sew Eye to left turn Eye 1:left up", 'Name the place after "turn" by the number of its stitch, such as "turn Head 7:1 front".'],
  ])("explains %s", (seam, message) => {
    expect(problems(...lines, seam)).toEqual([`9: ${message}`]);
  });

  it("refuses a side in the line that makes the sides known", () => {
    expect(problems(...lines.slice(0, 7), "front left 4:left")).toEqual([
      '8: The front line tells the page which side is which, so name its stitch by number, such as "front left 5:1".',
    ]);
  });
});

describe("a side that the page cannot find", () => {
  const known = [...BODY, "top Body 1", "front Body 5:1", ...SPOT];
  const seam = `${known.length + 1}:`;

  it.each([
    ["Body 5:up", 'Round 5 of Body faces sideways, so none of its stitches faces up. Name the end "Body 1" or another side, such as "Body 5:left".'],
    ["Body 5-7:down", 'Round 5 of Body faces sideways, so none of its stitches faces down. Name the end "Body 9" or another side, such as "Body 5:left".'],
  ])("is %s on an upright body", (place, message) => {
    expect(problems(...known, `sew Spot to ${place}`)).toEqual([`${seam} ${message}`]);
  });

  it("is the front of a lying body and the end of an arm", () => {
    expect(problems(...BODY, "front Body 9", "top Body 5:1", ...SPOT, "sew Spot to Body 5:front")).toEqual([
      `${seam} Round 5 of Body faces sideways, so none of its stitches faces the front. Name the end "Body 9" or another side, such as "Body 5:left".`,
    ]);
    expect(problems(...known, "piece Arm", ...LIMB, "sew Arm to Body 5:left", "sew Spot to Arm 5:left")).toEqual([
      '17: Round 5 of Arm faces sideways, so none of its stitches faces the left. Name the end "Arm 1" or another side, such as "Arm 5:front".',
    ]);
  });

  it("is one problem for all copies of a line", () => {
    expect(problems(...known, ...EYES, "sew Eye to Body 5:up 2 apart")).toHaveLength(1);
    expect(problems(...known, ...EYES, "sew Eye to Body 5:up, 5:down")).toHaveLength(1);
  });

  it("is in a seam that does not move its piece, too", () => {
    expect(problems(...known, "sew Spot to Body 5:left", "sew Spot to Body 5:up")).toHaveLength(1);
  });

  it.each([
    [["front Body 5:1"], "up", ['11: The page needs a top line to know what faces up, such as "top Body 1".']],
    [["top Body 1"], "back", ['11: The page needs a front line to know what faces the back, such as "front Body 5:1".']],
    [["front Body 5:1"], "left", ['11: The page needs a top line to know what faces the left, such as "top Body 1".']],
    [["front Body 5:1"], "back", []],
    // The page reports only the line that it cannot read.
    [["front Body 5:1", "top Body 99"], "left", ["9: Body has no round 99."]],
  ])("has no line that makes it known with %j and %s", (faces, side, expected) => {
    expect(problems(...BODY, ...faces, ...SPOT, `sew Spot to Body 5:${side}`)).toEqual(expected);
  });

  it("does not have a front when both lines name ends of the body", () => {
    expect(problems(...BODY, "top Body 1", "front Body 9", ...SPOT, "sew Spot to Body 5:left")).toEqual([
      `${seam} The top line and the front line name places on one axis, so the page cannot tell the front. Name a stitch in one of them.`,
    ]);
  });

  it("is on a piece that no seam joins to the toy", () => {
    const head = ["piece Head", ...ball(6, 2)];
    expect(problems(...known, ...head, "sew Spot to Head 3:left")).toEqual([
      "18: The page cannot tell the sides of Head, because no seam joins it to Body.",
    ]);
    // The seam that is missing has a problem of its own.
    expect(problems(...known, ...head, "sew Spot to Head 3:left", "sew Head to Body 99")).toEqual(["19: Body has no round 99."]);
    // This place is right as soon as the seam below it is.
    const up = "sew Spot to Head 3:up";
    expect(problems(...known, ...head, up, "sew Head 3:1 to Body 1 turn Head 1 front")).toEqual([]);
    expect(problems(...known, ...head, up, "sew Head 3:1 to Body 99 turn Head 1 front")).toEqual(["19: Body has no round 99."]);
  });

  it("is not one while the seam under the front is missing", () => {
    const lying = [...BODY, "piece Head", ...ball(6, 2), "top Body 5:1", "front Head 1", ...SPOT, "sew Spot to Body 5:left"];
    expect(problems(...lying, "sew Head to Body 1")).toEqual([]);
    expect(problems(...lying, "sew Head to Body 99")).toEqual([`${lying.length + 1}: Body has no round 99.`]);
  });

  it("is not one while the page cannot read the top line", () => {
    // The front line names a stitch near the first round, so on its own it
    // tips the body.
    const lines = [...BODY, "front Body 2:1", ...SPOT, "sew Spot to Body 6:front"];
    expect(problems(...lines, "top Body 1")).toEqual([]);
    expect(problems(...lines, "top Body 99")).toEqual([`${lines.length + 1}: Body has no round 99.`]);
  });

  it("is not one while the page cannot read a round", () => {
    // The top line names a stitch of a slope, which is steeper without the
    // second round.
    const lines = [...BODY, "top Body 3:1", "front Body 1", ...SPOT, "sew Spot to Body 4:up"];
    expect(problems(...lines)).toEqual([]);
    expect(problems(...lines.map((line) => line.replace("2: inc around", "2: inc a")))).toEqual(['3: Put a comma before "a".']);
  });

  it("appears after the page can read every line", () => {
    const wrong = [...known, "sew Spot to Body 6:up"];
    expect(problems(...wrong, "sew Spot to Body 99")).toEqual([`${wrong.length + 1}: Body has no round 99.`]);
    expect(problems(...wrong)).toHaveLength(1);
  });

  it("is in the seam that puts the front in its place", () => {
    const head = [...BODY, "piece Head", ...ball(6, 2), "top Body 1"];
    expect(problems(...head, "front Head 3:1", "sew Head to Body 5:up")).toEqual([
      "16: The front line needs this seam to find its place, so the seam cannot name a side. Name a place on Body in the front line.",
    ]);
    expect(problems(...head, ...SPOT, "front Head 3:1", "sew Head to Body 1", "sew Spot to Head 3:front")).toEqual([]);
  });

  it("is on the piece that the seam adds", () => {
    expect(problems(...known, "piece Head", ...ball(6, 2), "sew Head 3:down to Body 1")).toEqual([
      '18: The sides of Head depend on this seam, so name its stitch by number and turn it, such as "sew Head 3:1 to Body turn Head 1 front".',
    ]);
  });

  it.each([
    ["sew Limb to Body 1 turn Limb 1 front", 'Limb turns around the place after "turn", so the place cannot face the front. Name another place, such as "Limb 5:1".'],
    ["sew Limb 5:1 to Body 1 turn Limb 5:1 front", 'Limb turns around the place after "turn", so the place cannot face the front. Name another place, such as "Limb 1".'],
    ["sew Limb to Body 1 turn Limb 5:1 up", "Limb turns around an axis that points to that side or away from it, so no turn makes a place on it face up. Name another side."],
    ["sew Body 1 to Limb turn Body 5:1 front", 'This seam puts Limb in its place, so it cannot turn Body. Name Limb first, as in "sew Limb to Body".'],
  ])("cannot take the turn of %s", (line, message) => {
    // The base keeps the body still when a seam names the body first.
    const base = line.startsWith("sew Body") ? ["piece Base", ...ball(6, 5), "sew Body to Base 1"] : [];
    const lines = [...known, "piece Limb", ...LIMB, ...base, line];
    expect(problems(...lines)).toEqual([`${lines.length}: ${message}`]);
  });

  it("still draws the toy", () => {
    const { colors, stitches } = draw(...known, "sew Spot to Body 5:up");
    expect(colors).toContain(RED);
    expect(stitches.every(Number.isFinite)).toBe(true);
  });
});

describe("limits", () => {
  it("draws the largest pattern with sides in a fraction of a second", () => {
    const names = Array.from({ length: MAX_PIECES }, (_, i) => `a${i}`);
    const lines = [...names.flatMap((name) => [`piece ${name}`, "1: 5 sc in mc", `2-${MAX_STITCHES / MAX_PIECES / 5}: sc around`]),
      "top a0 1", "front a0 5:1", ...names.slice(1).map((name, i) => `sew ${name} to a${i >> 2} 20:${i % 2 ? "back" : "left"} turn ${name} 5:1 front`)];
    const start = performance.now();
    const { stitches } = draw(...lines);
    // The shapes take most of the time, with or without the sides.
    expect(performance.now() - start).toBeLessThan(5000);
    expect(stitches.every(Number.isFinite)).toBe(true);
    expect(stitches).toEqual(draw(...lines).stitches);
  });

  it("finds a side on a piece of single stitches", () => {
    const { stitches } = toy("piece A x2", "1: sc in mc", "2: sc around", "top A.1 1", "front A.1 2:1", "sew A.2 to A.1 2:left");
    expect(stitches.every(Number.isFinite)).toBe(true);
  });
});

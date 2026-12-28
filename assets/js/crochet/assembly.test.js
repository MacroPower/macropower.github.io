import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { MAX_PIECES, MAX_STITCHES, parsePattern } from "./notation.js";

/** @typedef {import("./vector.js").Vec3} Vec3 */
/** @typedef {import("./geometry.js").Model} Model */
/** @typedef {import("./notation.js").Piece} Piece */

const CUP = "1: 12 sc in mc\n2: inc x12\n3-8: sc around";
const BALL = "1: 6 sc in mc\n2: inc x6\n3: (sc, inc) x6\n4: (2 sc, inc) x6\n5: (3 sc, inc) x6\n6-10: sc around\n11: (3 sc, dec) x6\n12: (2 sc, dec) x6\n13: (sc, dec) x6\n14: dec x6";
const LIMB = "1: 6 sc in mc\n2: (sc, inc) x3\n3-12: sc around";
// Round 8 is the widest one of the ball. Its stitches 29 and 30 are at the
// right of the ball, because the increases turn the rounds.
const TOY = `piece Ball @#aaaaaa\n${BALL}\npiece Limb @#ff0000\n${LIMB}\n`;

/** @param {string} text @returns {Model} */
const toy = (text) => {
  const pattern = parsePattern(text);
  expect(pattern.problems).toEqual([]);
  return /** @type {Model} */ (assemble(pattern));
};

/** One column of the matrix of each stitch in one yarn, in the order of work.
 *  @param {Model} model @param {string} color @param {number} column
 *  @returns {Vec3[]} */
const columns = ({ stitches, colors }, color, column) => colors.flatMap((c, i) =>
  c === color ? [/** @type {Vec3} */ ([...stitches.subarray(16 * i + 4 * column, 16 * i + 4 * column + 3)])] : []);

/** The feet of the stitches in one yarn.
 *  @param {Model} model @param {string} color */
const feet = (model, color) => columns(model, color, 3);

/** The directions that the stitches in one yarn face, away from their piece.
 *  @param {Model} model @param {string} color */
const faces = (model, color) => columns(model, color, 2).map(unit);

/** @param {Vec3[]} points @returns {Vec3} */
const mean = (points) => /** @type {Vec3} */ ([0, 1, 2].map((axis) => points.reduce((sum, p) => sum + (p[axis] ?? 0), 0) / points.length));

/** @param {Vec3} a @param {Vec3} b @returns {Vec3} */
const between = (a, b) => /** @type {Vec3} */ (b.map((x, axis) => x - (a[axis] ?? 0)));

/** @param {Vec3} v @returns {Vec3} */
const unit = (v) => /** @type {Vec3} */ (v.map((x) => x / Math.hypot(...v)));

const RED = "#ff0000";
const GRAY = "#aaaaaa";

/** The middle of the widest rounds of the ball, whose feet start after 6,
 *  12, 18, 24, and 30 stitches.
 *  @param {Model} model */
const equator = (model) => mean(feet(model, GRAY).slice(150, 210));

/** The direction from the seam of the limb to its tip, from its third
 *  round before the seam on.
 *  @param {string} seam */
const limb = (seam) => {
  const points = feet(toy(TOY + seam), RED);
  // Round 1 is the tip. The last nine feet are the loops at the seam.
  return unit(between(mean(points.slice(15, 24)), mean(points.slice(0, 6))));
};

/** @param {Vec3} direction @param {Vec3} goal @param {number} [digits] */
const expectNear = (direction, goal, digits = 1) => {
  for (const axis of [0, 1, 2]) expect(direction[axis]).toBeCloseTo(goal[axis] ?? 0, digits);
};

describe("a sewn piece", () => {
  it("starts at its place and points away from the surface", () => {
    const model = toy(`${TOY}sew Limb to Ball 8:29-30`);
    const ball = feet(model, GRAY);
    const points = feet(model, RED);
    const middle = equator(model);
    const right = Math.max(...ball.map((p) => p[0]));
    const seam = mean(points.slice(-9));
    // The middle of the seam lies on the ball, and the tip is as far away
    // as the limb is long.
    expectNear(seam, [right - 0.3, middle[1], middle[2]], 0);
    const tip = mean(points.slice(0, 6));
    expect(Math.hypot(...between(seam, tip))).toBeGreaterThan(9);
    expectNear(unit(between(seam, tip)), [1, 0, 0]);
  });

  it("points away from the end of a piece", () => {
    expectNear(limb("sew Limb to Ball"), [0, -1, 0]);
    expectNear(limb("sew Limb to Ball 1"), [0, 1, 0]);
  });

  it("continues a piece from round 1", () => {
    const model = toy(`piece A @${RED}\n${LIMB}\npiece B @${GRAY}\n1: 12 sc in mc\n2-3: sc around\nsew B 1 to A`);
    const end = mean(feet(model, RED).slice(-9));
    const start = mean(feet(model, GRAY).slice(0, 12));
    const last = mean(feet(model, GRAY).slice(-12));
    expect(Math.hypot(...between(end, start))).toBeLessThan(1);
    expect(last[1]).toBeLessThan(start[1] - 1);
  });

  it("follows the surface with its edge", () => {
    const model = toy(`piece Ball @${GRAY}\n${BALL}\npiece Cup @${RED}\n${CUP}\nsew Cup to Ball 8:29-30`);
    const middle = equator(model);
    const radius = Math.max(...feet(model, GRAY).map((p) => p[0])) - middle[0];
    // A flat edge of this width leaves the ball by more than a stitch.
    for (const point of feet(model, RED).slice(-24)) {
      expect(Math.abs(Math.hypot(...between(middle, point)) - radius)).toBeLessThan(0.6);
    }
  });

  it("lies on the surface when it is flat", () => {
    const model = toy(`piece Ball @${GRAY}\n${BALL}\npiece Eye @${RED}\n1: 6 sc in mc\nsew Eye to Ball 8:29-30`);
    const middle = equator(model);
    const radius = Math.max(...feet(model, GRAY).map((p) => p[0])) - middle[0];
    for (const point of feet(model, RED)) {
      const far = Math.hypot(...between(middle, point));
      expect(far).toBeGreaterThan(radius + 0.3);
      expect(far).toBeLessThan(radius + 1);
    }
  });

  it("lies on the front of a piece of one round", () => {
    const eye = `piece Ball @#0000ff\n${BALL}\npiece Eye @${GRAY}\n1: 8 sc in mc\npiece Pupil @${RED}\n1: 4 sc in mc\nsew Eye to Ball 8:29-30\n`;
    for (const place of ["Eye 1", "Eye"]) {
      const model = toy(`${eye}sew Pupil to ${place}`);
      expect(mean(feet(model, RED))[0]).toBeGreaterThan(mean(feet(model, GRAY))[0] + 0.3);
    }
    const base = `piece Disc @${GRAY}\n1: 6 sc in mc\npiece Limb @${RED}\n${LIMB}\nsew Limb to Disc 1\n`;
    for (const side of ["", "top Disc 1"]) {
      const points = feet(toy(base + side), RED);
      expectNear(unit(between(mean(points.slice(-9)), mean(points.slice(0, 6)))), [0, 1, 0]);
    }
  });

  it.each([[5, 60, 1], [10, 210, -1]])("starts at the height of round %i", (round, first, up) => {
    const model = toy(`${TOY}sew Limb to Ball ${round}`);
    // The stitches of the round and of the next one stand on the two edges
    // of the round.
    const height = mean(feet(model, GRAY).slice(first, first + 60))[1];
    const points = feet(model, RED);
    const seam = mean(points.slice(-9));
    expect(Math.abs(seam[1] - height)).toBeLessThan(0.3);
    expectNear(unit(between(seam, mean(points.slice(0, 6)))), [0, up, 0]);
  });

  it("follows the dome at the end of a piece with its edge", () => {
    const model = toy(`piece Ball @${GRAY}\n${BALL}\npiece Cup @${RED}\n${CUP}\nsew Cup to Ball 1`);
    const ball = feet(model, GRAY);
    // Rounds 5 and 6 of the ball start on rings that are a little narrower
    // and a little wider than the edge of the cup.
    const [inner = { r: 0, y: 0 }, outer = { r: 0, y: 0 }] = [60, 90].map((first) => {
      const [x = 0, y = 0, z = 0] = ball[first] ?? [];
      return { r: Math.hypot(x, z), y };
    });
    for (const [x, y, z] of feet(model, RED).slice(-24)) {
      const part = (Math.hypot(x, z) - inner.r) / (outer.r - inner.r);
      expect(part).toBeGreaterThan(0);
      expect(part).toBeLessThan(1);
      expect(Math.abs(y - inner.y - part * (outer.y - inner.y))).toBeLessThan(0.2);
    }
  });

  it("lays its long side along the long side of its place", () => {
    const flat = `piece Ball @${GRAY}\n${BALL}\npiece Spike @${RED} stuff 0%\n1: 6 sc in mc\n2: (sc, inc) x3\n3: (2 sc, inc) x3\n4: (3 sc, inc) x3\n`;
    /** @param {string} seam */
    const size = (seam) => {
      const points = feet(toy(flat + seam), RED);
      return [1, 2].map((axis) => Math.max(...points.map((p) => p[axis] ?? 0)) - Math.min(...points.map((p) => p[axis] ?? 0)));
    };
    const [tall = 0, narrow = 0] = size("sew Spike to Ball 6-9:29-30");
    expect(tall).toBeGreaterThan(1.5 * narrow);
    const [low = 0, wide = 0] = size("sew Spike to Ball 8:28-1");
    expect(wide).toBeGreaterThan(1.5 * low);
    const [turned = 0, thin = 0] = size("sew Spike to Ball 8:28-1 turn 90");
    expect(turned).toBeGreaterThan(1.5 * thin);
  });

  it("points along the average direction of a place that bends around an edge", () => {
    const model = toy(`piece Slab @${GRAY} stuff 0%\n1: 26 sc in ch 12\n2-9: sc around\npiece Limb @${RED}\n${LIMB}\nsew Limb to Slab 6:10-15`);
    const points = feet(model, RED);
    // Round 6 starts after five rounds of 26 stitches.
    const average = unit(mean(faces(model, GRAY).slice(139, 145)));
    expectNear(unit(between(mean(points.slice(-9)), mean(points.slice(0, 6)))), average);
    // The place lies on both sides of the edge, but not evenly.
    expect(Math.abs(average[0])).toBeGreaterThan(0.2);
    expect(Math.abs(average[2])).toBeGreaterThan(0.2);
  });

  it("wraps the edge around a limb that is narrower than it", () => {
    const model = toy(`piece Limb @${GRAY}\n${LIMB}\npiece Cup @${RED}\n${CUP}\nsew Cup to Limb 8:2`);
    // The axis of the limb is the y axis.
    const radius = Math.max(...feet(model, GRAY).map(([x, , z]) => Math.hypot(x, z)));
    const [x, , z] = mean(feet(model, RED).slice(0, 12));
    const out = unit([x, 0, z]);
    const edge = feet(model, RED).slice(-24);
    const half = (Math.max(...edge.map((p) => p[1])) - Math.min(...edge.map((p) => p[1]))) / 2;
    let deepest = 0;
    for (const point of edge) {
      const behind = radius - point[0] * out[0] - point[2] * out[2];
      const beside = point[0] * out[2] - point[2] * out[0];
      deepest = Math.max(deepest, behind);
      // The edge follows the parabola through the two sides of the limb, but
      // it does not reach deeper than half the width of the cup.
      expect(Math.abs(behind - Math.min(half, beside ** 2 / radius))).toBeLessThan(0.2);
    }
    expect(deepest).toBeCloseTo(half, 1);
  });

  it("folds the edge over the thin side at the end of a flat piece", () => {
    const model = toy(`piece Slab @${GRAY} stuff 0%\n1: 26 sc in ch 12\n2-9: sc around\npiece Cup @${RED}\n${CUP}\nsew Cup to Slab`);
    const end = Math.min(...feet(model, GRAY).map((p) => p[1]));
    const edge = feet(model, RED).slice(-24);
    const half = Math.max(...edge.map((p) => p[0]));
    // The slab is wide along x and thin along z.
    for (const [x, y] of edge) expect(y).toBeCloseTo(Math.abs(x) > half - 0.01 ? end : end + half, 1);
  });

  it("joins by its side", () => {
    const model = toy(`${TOY}sew Limb 6-8:1-2 to Ball 8:29-30`);
    const middle = mean(feet(model, GRAY));
    const nearest = Math.min(...feet(model, RED).map((p) => Math.hypot(...between(middle, p))));
    const radius = Math.max(...feet(model, GRAY).map((p) => Math.hypot(...between(middle, p))));
    expect(nearest).toBeGreaterThan(radius - 0.7);
    expect(nearest).toBeLessThan(radius + 0.7);
  });

  it("lays the long side of its place along the long side of the other place", () => {
    // At the right of the ball, the rounds run from the front to the back.
    expectNear(limb("sew Limb 8:1-4 to Ball 8:29-30"), [0, 1, 0], 0);
    expectNear(limb("sew Limb 6-9:1-2 to Ball 8:29-30"), [0, 0, -1], 0);
  });

  describe("on a place with as many stitches as rounds", () => {
    const body = (/** @type {string} */ stitch) => `piece Body @${GRAY}\n${BALL.split("\n").slice(0, 5).join("\n")}\n6-16: ${stitch} around\n`;

    it.each(["sc", "hdc", "dc"])("lays its long side along each round of %s", (stitch) => {
      const ear = `piece Ear @${RED} stuff 0%\n1: 6 sc in mc\n2: inc x6\n3-8: sc around\n`;
      for (const size of [1, 2, 4]) {
        for (let round = 3; round + size <= 16; round++) {
          const place = `Body ${round}-${round + size - 1}:1-${size}`;
          const points = feet(toy(`${body(stitch)}${ear}front ${place}\nsew Ear to ${place}`), RED);
          const [wide = 0, high = 0] = [0, 1].map((axis) =>
            Math.max(...points.map((p) => p[axis] ?? 0)) - Math.min(...points.map((p) => p[axis] ?? 0)));
          expect(wide, place).toBeGreaterThan(1.5 * high);
        }
      }
    });

    it.each(["sc", "hdc", "dc"])("does not turn a piece that joins by such a place of %s", (stitch) => {
      // The body joins the ball by its side, so its round 1 points up.
      for (let round = 6; round <= 15; round++) {
        const points = feet(toy(`piece Ball @#0000ff\n${BALL}\n${body(stitch)}sew Body ${round}:1 to Ball 8:29-30`), GRAY);
        expect(unit(between(mean(points.slice(-30)), mean(points.slice(0, 6))))[1], `round ${round}`).toBeGreaterThan(0.7);
      }
    });
  });

  it("keeps the first of two seams", () => {
    expect(feet(toy(`${TOY}sew Limb to Ball 8:29-30\nsew Limb to Ball 1`), RED)).toEqual(feet(toy(`${TOY}sew Limb to Ball 8:29-30`), RED));
  });

  it("takes the first seam that joins it to the toy", () => {
    const text = `${TOY}piece Head @#0000ff\n${BALL}\n`;
    const head = "sew Head to Ball 1\n";
    const first = "sew Limb to Head 8:29-30 down\n";
    const model = toy(`${text}${head}${first}`);
    expect(mean(feet(model, RED).slice(-9))[1]).toBeGreaterThan(Math.max(...feet(model, GRAY).map((p) => p[1])));
    expect(toy(`${text}${head}${first}sew Limb to Ball 8:29-30 up`)).toEqual({ ...model, problems: [expect.objectContaining({ seam: 2 })] });
    // The head joins the toy after the line of the limb.
    expect(toy(`${text}${first}${head}`)).toEqual(model);
  });

  it("reaches a piece that a seam names second", () => {
    // The first seam leaves the ball in place, so the limb joins the ball
    // through the second seam and takes its pose.
    const text = `${TOY}piece Base @#0000ff\n${BALL}\nsew Ball to Base\nsew Ball 8:29-30 to Limb`;
    /** @param {string} pose */
    const tip = (pose) => {
      const points = feet(toy(text + pose), RED);
      return unit(between(mean(points.slice(15, 24)), mean(points.slice(0, 6))));
    };
    expect(tip("")[1]).toBeCloseTo(0, 1);
    expectNear(tip(" up"), [0, 1, 0]);
  });
});

describe("a pose", () => {
  const at = "sew Limb to Ball 8:29-30";

  it.each(/** @type {[string, Vec3][]} */ ([
    ["down", [0, -1, 0]],
    ["up", [0, 1, 0]],
    ["front", [0, 0, 1]],
    ["back", [0, 0, -1]],
    ["left", [-1, 0, 0]],
    ["right", [1, 0, 0]],
    ["down 30", [Math.cos(Math.PI / 6), -0.5, 0]],
    ["down 170", [0, -1, 0]],
    ["down 0", [1, 0, 0]],
    ["down front 45", [0, -Math.SQRT1_2, Math.SQRT1_2]],
    ["turn 90", [1, 0, 0]],
  ]))("leans the limb %s", (pose, direction) => {
    expectNear(limb(`${at} ${pose}`), direction);
  });

  it("ends its bend within a piece that is wide and short", () => {
    const { stitches, colors, skin } = toy(`piece Ball @${GRAY}\n${BALL}\npiece Cup @${RED}\n1: 12 sc in mc\n2: inc x12\n3-4: sc around\n${at.replace("Limb", "Cup")} down`);
    // The normals of a round add up to the direction that the round faces.
    const first = colors.indexOf(RED);
    const normals = [...skin.stitch.entries()].filter(([, owner]) => owner >= first && owner < first + 12)
      .map(([i]) => /** @type {Vec3} */ ([...skin.normals.subarray(3 * i, 3 * i + 3)]));
    expectNear(unit(mean(normals)), [0, -1, 0]);
    // A bend that is too sharp pulls the stitches at its outer side long.
    let longest = 0;
    for (let i = 4; i < stitches.length; i += 16) longest = Math.max(longest, Math.hypot(...stitches.subarray(i, i + 3)));
    expect(longest).toBeLessThan(4);
  });

  it("turns the stitches and the skin of the limb with it", () => {
    const model = toy(`${TOY}${at} down`);
    const { stitches, colors, skin } = model;
    // The straight end of the limb starts after its rounds 1 and 2.
    const first = colors.indexOf(RED) + 15;
    const [middleX, , middleZ] = mean(feet(model, RED).slice(15, 42));
    /** The part of a direction that points away from the axis of the limb.
     *  @param {ArrayLike<number>} point @param {ArrayLike<number>} way */
    const outward = (point, way) => {
      const x = (point[0] ?? 0) - middleX;
      const z = (point[2] ?? 0) - middleZ;
      const [a = 0, b = 0, c = 0] = Array.from(way);
      return (x * a + z * c) / Math.hypot(x, z) / Math.hypot(a, b, c);
    };
    for (let i = first; i < first + 27; i++) {
      expect(outward(stitches.subarray(16 * i + 12), stitches.subarray(16 * i + 8, 16 * i + 11))).toBeGreaterThan(0.8);
    }
    for (const [i, owner] of skin.stitch.entries()) {
      if (owner < first || owner >= first + 27) continue;
      expect(outward(skin.positions.subarray(3 * i), skin.normals.subarray(3 * i, 3 * i + 3))).toBeGreaterThan(0.8);
    }
  });

  it("leaves the seam where it is", () => {
    const [still, bent] = ["", " down"].map((pose) => mean(feet(toy(`${TOY}${at}${pose}`), RED).slice(-9)));
    const middle = (/** @type {string} */ pose) => mean(feet(toy(`${TOY}${at}${pose}`), GRAY));
    const offsets = [between(middle(""), /** @type {Vec3} */ (still)), between(middle(" down"), /** @type {Vec3} */ (bent))];
    expectNear(/** @type {Vec3} */ (offsets[1]), /** @type {Vec3} */ (offsets[0]));
  });

  it("does not stretch the limb", () => {
    const rounds = (/** @type {string} */ pose) => {
      const points = feet(toy(`${TOY}${at}${pose}`), RED);
      const centers = Array.from({ length: 11 }, (_, i) => mean(points.slice(6 + 9 * i, 15 + 9 * i)));
      return centers.slice(1).reduce((sum, c, i) => sum + Math.hypot(...between(/** @type {Vec3} */ (centers[i]), c)), 0);
    };
    expect(rounds(" down") / rounds("")).toBeCloseTo(1, 1);
  });

  it("turns clockwise as you look at the seam from outside", () => {
    // From the right of the toy, the front is on the left and up is up, so
    // a quarter turn takes the front to the top.
    const striped = `${TOY.replace("3-12: sc around", `3-12: 2 sc, @#00ff00 sc, @${RED} 6 sc`)}${at}`;
    const [before, after] = ["", " turn 90"].map((pose) => {
      const model = toy(striped + pose);
      const offset = between(mean(feet(model, RED).slice(-8)), mean(feet(model, "#00ff00").slice(-1)));
      return unit([0, offset[1], offset[2]]);
    });
    const [, y = 0, z = 0] = before ?? [];
    expectNear(/** @type {Vec3} */ (after), [0, z, -y]);
  });

  it("carries the pieces on the limb along", () => {
    const text = `${TOY}piece Tip @#0000ff\n1: 6 sc in mc\nsew Tip to Limb 1\n${at} down`;
    const model = toy(text);
    const tip = mean(feet(model, "#0000ff"));
    const end = mean(feet(model, RED).slice(0, 6));
    expect(Math.hypot(...between(end, tip))).toBeLessThan(1.5);
    expect(tip[1]).toBeLessThan(end[1]);
  });
});

describe("the sides of the toy", () => {
  it("face up and to the front", () => {
    const points = feet(toy(`${TOY}sew Limb to Ball\ntop Limb 1\nfront Ball 8:29-30`), RED);
    expectNear(unit(between(mean(points.slice(-9)), mean(points.slice(0, 6)))), [0, 1, 0]);
    expectNear(limb("sew Limb to Ball 8:29-30\ntop Ball\nfront Ball 8:29-30"), [0, 0, 1]);
  });

  it("each work alone", () => {
    expectNear(limb("sew Limb to Ball 8:29-30\ntop Ball 8:29-30"), [0, 1, 0]);
    expectNear(limb("sew Limb to Ball 8:29-30\nfront Ball 8:29-30"), [0, 0, 1]);
    expectNear(limb("sew Limb to Ball 1\ntop Ball"), [0, -1, 0]);
  });

  it.each(["8:7", "8:15", "6:7", "6:22"])("keep the first round as high as they can with only a front at %s", (place) => {
    const [x, y] = limb(`sew Limb to Ball 1\nfront Ball ${place}`);
    expect(x).toBeCloseTo(0, 1);
    expect(y).toBeGreaterThan(0.9);
    const model = toy(`${TOY}sew Limb to Ball ${place}\nfront Ball ${place}`);
    const points = feet(model, RED);
    expectNear(unit(between(mean(points.slice(-9)), mean(points.slice(0, 6)))), [0, 0, 1]);
  });

  it("turn the first round to the front when a front names it", () => {
    expectNear(limb("sew Limb to Ball 1\nfront Ball 1"), [0, 0, 1]);
    const heights = feet(toy(`${TOY}sew Limb to Ball 1\nfront Ball 1`), GRAY).map((p) => p[1]);
    expect(Math.max(...heights) - Math.min(...heights)).toBeGreaterThan(8);
  });

  it("follow a piece that a pose turns around its axis", () => {
    const model = toy(`${TOY}sew Limb to Ball 8:29-30 turn 90\ntop Limb 6:2`);
    // Round 6 starts after 42 stitches.
    expectNear(/** @type {Vec3} */ (faces(model, RED)[43]), [0, 1, 0]);
  });

  it("let the top win over a front that is not at a right angle to it", () => {
    expectNear(limb("sew Limb to Ball 1\ntop Ball 1\nfront Ball 3:4"), [0, 1, 0]);
    expectNear(limb("sew Limb to Ball 1\ntop Ball 1\nfront Ball"), [0, 1, 0]);
  });

  it("set the directions of a pose, and a pose does not change them", () => {
    // The ball lies on its side, so a limb at its end points right.
    const side = "top Ball 8:29-30\nsew Limb to Ball";
    expectNear(limb(`${side} down`), [0, -1, 0]);
    expectNear(limb(`top Limb 1\nsew Limb to Ball 8:29-30 left`), [-1, 0, 0]);
  });
});

describe("the model", () => {
  it("holds every stitch of every piece", () => {
    const pattern = parsePattern(readFileSync(new URL("example.txt", import.meta.url), "utf8"));
    const model = /** @type {Model} */ (assemble(pattern));
    const shapes = pattern.pieces.map((piece) => shapePiece(piece));
    expect(model.colors).toHaveLength(shapes.reduce((sum, shape) => sum + shape.colors.length, 0));
    expect(model.stitches).toHaveLength(16 * model.colors.length);
    expect(new Set(model.skin.stitch).size).toBeGreaterThan(200);
    const vertices = model.skin.positions.length / 3;
    expect(model.skin.stitch).toHaveLength(vertices);
    expect(Math.max(...model.skin.indices)).toBe(vertices - 1);
    for (const color of ["#ffffff", "#c8322b", "#f3e6cf"]) {
      const count = shapes.flatMap((shape) => shape.colors).filter((c) => c === color).length;
      expect(feet(model, color)).toHaveLength(count);
    }
  });

  it("gives each copy its yarn", () => {
    const model = toy(`piece Ball @${GRAY}\n${BALL}\npiece Eye x2 @${RED} @#0000ff\n1: 6 sc in mc\nsew Eye to Ball 8:29-30, 8:14-15`);
    expect(mean(feet(model, RED))[0]).toBeGreaterThan(3);
    expect(mean(feet(model, "#0000ff"))[0]).toBeLessThan(-3);
  });

  it("lays the pieces without a seam beside the toy", () => {
    const model = toy(`${TOY}piece Spare x9 @#0000ff\n1: 6 sc in mc\n2: inc x6\n3: sc around\nsew Limb to Ball 8:29-30`);
    const joined = [...feet(model, GRAY), ...feet(model, RED)];
    const spare = feet(model, "#0000ff");
    expect(Math.min(...spare.map((p) => p[0]))).toBeGreaterThan(Math.max(...joined.map((p) => p[0])) + 1);
    // They stand in columns instead of in one long row.
    const [width, height] = [0, 1].map((axis) => Math.max(...spare.map((p) => p[axis] ?? 0)) - Math.min(...spare.map((p) => p[axis] ?? 0)));
    expect(width).toBeLessThan(9 * 4);
    expect(height).toBeGreaterThan(5);
    const middles = Array.from({ length: 9 }, (_, i) => mean(spare.slice((i * spare.length) / 9, ((i + 1) * spare.length) / 9)));
    for (const [i, a] of middles.entries()) {
      for (const b of middles.slice(i + 1)) expect(Math.hypot(...between(a, b))).toBeGreaterThan(3);
    }
  });

  it("lays the loose pieces at the middle of the depth of the toy", () => {
    const model = toy(`${TOY}piece Spare @#0000ff\n${LIMB}\nsew Limb to Ball 8:29-30 front`);
    const [joined = 0, spare = 0] = [[...feet(model, GRAY), ...feet(model, RED)], feet(model, "#0000ff")]
      .map((points) => points.map((p) => p[2])).map((z) => (Math.min(...z) + Math.max(...z)) / 2);
    expect(joined).toBeGreaterThan(2);
    expect(Math.abs(spare - joined)).toBeLessThan(0.3);
  });

  it("starts a new column when the loose pieces are taller than the toy", () => {
    const model = toy(`${TOY}piece Spare x4 @#0000ff\n${LIMB}\nsew Limb to Ball 8:29-30`);
    const joined = [...feet(model, GRAY), ...feet(model, RED)].map((p) => p[1]);
    const spare = feet(model, "#0000ff").map((p) => p[1]);
    expect(Math.min(...spare)).toBeGreaterThan(Math.min(...joined) - 2);
    expect(Math.max(...spare)).toBeLessThan(Math.max(...joined) + 2);
  });

  it("takes the pieces that a side names as the toy", () => {
    /** @param {string} side */
    const offset = (side) => {
      const model = toy(TOY + side);
      return mean(feet(model, GRAY))[0] - mean(feet(model, RED))[0];
    };
    expect(offset("")).toBeLessThan(-3);
    expect(offset("top Limb 1")).toBeGreaterThan(3);
    expect(offset("front Limb 5:1")).toBeGreaterThan(3);
  });

  it("keeps the piece that is not sewn down still, even when it is small", () => {
    expectNear(limb("sew Ball 8:29-30 to Limb"), [0, 1, 0]);
  });

  it("holds the toy in its bounds", () => {
    const model = toy(`${TOY}sew Limb to Ball 8:29-30 down 40`);
    for (const point of [...feet(model, GRAY), ...feet(model, RED)]) {
      expect(Math.hypot(...between(model.center, point))).toBeLessThan(model.radius);
    }
  });

  it("is the same for the same pattern", () => {
    const text = `${TOY}sew Limb to Ball 8:29-30 down 40 turn 20`;
    expect(toy(text)).toEqual(toy(text));
  });

  it("is null without a round", () => {
    expect(assemble(parsePattern(""))).toBeNull();
    expect(assemble(parsePattern("piece A"))).toBeNull();
  });

  it("leaves out a piece without a round that it can read", () => {
    const pattern = parsePattern("piece A\n1: foo\npiece B\n1: 6 sc in mc\nsew A to B");
    expect(assemble(pattern)?.colors).toHaveLength(12);
  });
});

describe("limits", () => {
  const names = Array.from({ length: MAX_PIECES }, (_, i) => `a${i}`);
  const thin = names.map((name) => `piece ${name}\n1: sc in mc\n2-${MAX_STITCHES / MAX_PIECES}: sc around`).join("\n");
  /** Sews each thin piece to the one before it.
   *  @param {string} place The place on the piece before, with a pose. */
  const chain = (place) => `${thin}\n${names.slice(1).map((name, i) => `sew ${name} to a${i} ${place}`).join("\n")}`;
  it.each([
    ["a chain of thin pieces", chain("down")],
    ["a chain on single stitches", chain("100:1")],
    ["a chain on single stitches with turns", chain("100:1 turn 30")],
    ["pieces sewn in a circle", "piece A x2\n1: 6 sc in mc\nsew A.1 to A.2\nsew A.2 to A.1"],
    ["single stitches", "piece A x2\n1: sc in mc\nsew A.1 to A.2 1:1 up back 20"],
    ["wide rounds", "piece A x2\n1: 1000 sc in mc\n2-9: sc around\nsew A.1 to A.2 down"],
    ["a long tube", `piece A\n1: sc in mc\n2-${MAX_STITCHES - 20}: sc around\npiece B\n1: 6 sc in mc\nsew B to A 500:1`],
    ["a pose into the surface", `${TOY}sew Limb to Ball down`.replace("down", "up")],
  ])("assembles %s", (_, text) => {
    const { stitches, skin, center, radius } = toy(text);
    for (const numbers of [stitches, skin.positions, skin.normals, [...center, radius]]) {
      expect(numbers.every(Number.isFinite)).toBe(true);
    }
    // The shader divides by the length of each axis of a stitch.
    let shortest = Infinity;
    for (let i = 0; i < stitches.length; i += 4) {
      if (i % 16 < 12) shortest = Math.min(shortest, Math.hypot(...stitches.subarray(i, i + 3)));
    }
    expect(shortest).toBeGreaterThan(0.001);
  });

  it("shares the work of the model between its pieces", () => {
    const model = toy(thin);
    const pieces = parsePattern(thin).pieces;
    expect(model.skin.stitch.length).toBeLessThan(600_000);
    // The first piece keeps still, so its stitches show how far its shape
    // settled.
    const shared = { pieces: MAX_PIECES, rounds: MAX_STITCHES };
    const last = 16 * (MAX_STITCHES / MAX_PIECES) - 3;
    const [ours = 0, lone = 0] = [shared, undefined].map((size) => shapePiece(/** @type {Piece} */ (pieces[0]), size).stitches[last]);
    expect(Math.abs(ours - lone)).toBeGreaterThan(0.01);
    expect(model.stitches[last]).toBeCloseTo(ours, 3);
  });
});

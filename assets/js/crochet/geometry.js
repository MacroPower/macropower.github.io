// The 3D shape of one crocheted piece, computed from its stitch counts.
// Each round is a ring whose length is its count of stitches, and
// neighboring rings sit one stitch apart along the surface. torus.js closes
// the rings of a tube whose two ends meet, such as a donut. The module does
// not use random numbers, so the same piece always gives the same shape. It
// does not touch the DOM or Three.js, so its tests run in Node.

import { bendTube, folds, foldTube } from "./torus.js";
import { add, cross, scale, subtract, unit } from "./vector.js";

/**
 * @typedef {import("./notation.js").Piece} Piece
 * @typedef {import("./notation.js").StitchType} StitchType
 * @typedef {import("./torus.js").Frame} Frame
 * @typedef {import("./vector.js").Vec3} Vec3
 *
 * @typedef {object} Ring The upper edge of a round. Lengths are in widths
 *   of a single crochet.
 * @property {number} radius The radius of a circle as long as the ring.
 * @property {number} y The height. Round 1 is at the top of a piece with two
 *   ends. On a bent tube, it is the height that the ring has before the bend.
 * @property {number} width The extent of the ring along x.
 * @property {number} depth The extent of the ring along z.
 *
 * @typedef {object} Model What the viewer draws.
 * @property {Float32Array} stitches One affine matrix of 16 numbers for each
 *   stitch in the order of work, in columns. It places a stitch that is 1 wide along x, that
 *   rises from the round before it at y = 0 to its own round at y = 1, and
 *   that faces outward along z. An open piece adds the loops along its last
 *   edge, one for each stitch of the last round. A last round of one stitch
 *   does not add a loop, and a tube that closes into a ring does not have an
 *   edge. A panel has each stitch on both of its faces.
 * @property {string[]} colors The yarn of each matrix, as `#rrggbb`.
 * @property {Skin} skin The fabric behind the stitches, which closes the
 *   gaps between them.
 * @property {Vec3} center
 * @property {number} radius The radius around the center that holds the
 *   whole model.
 *
 * @typedef {object} Surface Where the rounds of a piece lie. Ring 0 is the
 *   start of the piece, and ring 1 and later are the rounds in their order.
 * @property {Ring[]} rings
 * @property {Section[]} sections The outline of each ring.
 * @property {number[]} offsets Where stitch 1 of each ring starts, in turns.
 *   The ring of a panel runs along its right side, which faces away from z,
 *   and then back along its wrong side.
 * @property {"folded" | "bent" | null} torus How a tube closes into a ring, or
 *   null for a piece with two ends. The last ring of a closed tube lies on
 *   ring 0. The rounds of a folded tube lie around the hole, and the ones of a
 *   bent tube lie around the fabric.
 *
 * @typedef {Model & Surface} Shape
 *
 * @typedef {object} Skin A mesh of triangles.
 * @property {Float32Array} positions
 * @property {Float32Array} normals
 * @property {Uint32Array} indices
 * @property {Uint32Array} stitch The index of the stitch that colors each
 *   vertex.
 *
 * @typedef {object} Section A ring with its outline.
 * @property {number} y
 * @property {Frame | null} frame Where the ring of a bent tube lies, or null
 *   for a ring that lies level around the y axis.
 * @property {Float64Array} outline The x, the z, and the distance along the
 *   ring of each sample.
 * @property {number} length
 */

/** How tall each stitch stands, in widths of a single crochet. Six
 *  increases in each round of single crochet then lie almost flat.
 *  @type {Readonly<Record<StitchType, number>>} */
const HEIGHTS = { slst: 0.4, sc: 0.93, inc: 0.93, dec: 0.93, hdc: 1.35, dc: 1.9 };

const TAU = 2 * Math.PI;
/** The radius of the hole that a magic circle leaves. */
const MAGIC_CIRCLE = 0.12;
/** Half the width of a chain. */
const CHAIN = 0.15;
/** The most stitches in a last round that the yarn tail draws closed. */
const DRAWN = 8;
/** The radius of a last round that the yarn tail draws closed. */
const DRAWN_RADIUS = 0.45;
/** Half the thickness of an empty piece that lies flat. */
const FLAT = 0.55;
/** Half the thickness of a panel, without the yarn that stands out from it. */
export const PANEL = 0.3;
/** How far the skin lies behind the stitches. */
const INSET = 0.1;
/** The samples along the outline of a ring. */
export const SAMPLES = 64;
/** The most updates of a ring before the profile of a piece settles. They
 *  take about a tenth of a second. */
const MAX_STEPS = 1_000_000;
/** The most updates for all pieces of a model. */
export const MODEL_STEPS = 3_000_000;
/** The most rounds of a model whose skin follows each ring closely. */
const FINE_ROUNDS = 500;
/** The rounds that each end of a bent tube takes from the other end while its
 *  profile settles. */
const LAP = 8;

const COS = Array.from({ length: SAMPLES + 1 }, (_, i) => Math.cos((TAU * i) / SAMPLES));
const SIN = Array.from({ length: SAMPLES + 1 }, (_, i) => Math.sin((TAU * i) / SAMPLES));

/**
 * Turns the rows of a panel into rings, so that a panel is a tube without a
 * space inside. The hook works each row back over the row before it, so every
 * second row runs the other way.
 * @param {Piece} piece @returns {Piece} The same piece when it is not a panel.
 */
function bothFaces(piece) {
  if (!piece.panel) return piece;
  return {
    ...piece,
    rounds: piece.rounds.map((round) => {
      const back = round.stitches.toReversed();
      const stitches = isTurned(round.number) ? [...back, ...round.stitches] : [...round.stitches, ...back];
      return { ...round, stitches, count: 2 * round.count };
    }),
  };
}

/** Whether a row of a panel runs against its row 1.
 *  @param {number} number */
export function isTurned(number) {
  return number % 2 === 0;
}

/**
 * @param {Piece} made A piece with at least one round.
 * @param {{ pieces: number, rounds: number }} [model] The size of the model
 *   that the piece belongs to. The pieces of a large model share the limits
 *   on the time and the memory that one model can take.
 * @returns {Shape}
 */
export function shapePiece(made, { pieces, rounds } = { pieces: 1, rounds: made.rounds.length }) {
  const piece = bothFaces(made);
  const { radii, sections, torus } = arrange(piece, pieces);
  const { stitches, offsets } = placeStitches(piece, sections, torus);
  return {
    rings: sections.map(({ y, outline }, i) => ({
      radius: radii[i] ?? 0,
      y,
      width: 2 * (outline[0] ?? 0),
      depth: 2 * Math.abs(outline[3 * (SAMPLES / 4) + 1] ?? 0),
    })),
    sections,
    offsets,
    torus,
    stitches,
    colors: stitchColors(made),
    skin: buildSkin(piece, sections, offsets, rounds > FINE_ROUNDS ? 12 : 48),
    ...bounds(sections),
  };
}

/** Finds the radius and the outline of every ring.
 *  @param {Piece} piece @param {number} pieces The pieces of the model.
 *  @returns {{ radii: Float64Array, sections: Section[], torus: Shape["torus"] }} */
function arrange(piece, pieces) {
  const { rounds, stuffing } = piece;
  const n = rounds.length;
  if (!piece.torus) {
    const { radii, heights } = settle(piece, countSweeps(n, pieces));
    return { radii, sections: outlines(piece, radii, heights), torus: null };
  }
  const { rest, rise, bend } = measureRounds(rounds);
  // The seam joins the edge of the last round to the edge under round 1.
  rest[0] = rest[n] = ((rest[1] ?? 0) + (rest[n] ?? 0)) / 2;
  if (folds(rounds.map(({ count }) => count), rise.reduce((sum, h) => sum + h, 0))) {
    const { radii, heights } = foldTube({ rest, rise, bend }, stuffing, countSweeps(n, pieces));
    return { radii, sections: Array.from(radii, (radius, i) => section(radius, radius, 1, -(heights[i] ?? 0))), torus: "folded" };
  }
  // Each end continues with the rounds of the other one, so the profile does
  // not change where the two ends meet.
  const more = Math.min(n, LAP);
  const lapped = { ...piece, chain: 0, rounds: [...rounds.slice(-more), ...rounds, ...rounds.slice(0, more)] };
  const settled = settle(lapped, countSweeps(n + 2 * more, pieces));
  const radii = settled.radii.slice(more, more + n + 1);
  radii[0] = radii[n] = ((radii[0] ?? 0) + (radii[n] ?? 0)) / 2;
  const tube = outlines({ ...piece, chain: 0 }, radii, settled.heights.slice(more, more + n + 1));
  const frames = bendTube(tube.map(({ y }) => -y), Math.max(...tube.map(({ outline }) => Math.abs(outline[3 * (SAMPLES / 4) + 1] ?? 0))));
  return { radii, sections: tube.map((ring, i) => ({ ...ring, frame: frames[i] ?? null })), torus: "bent" };
}

/** How often the profile of a piece updates each of its rings. Every piece
 *  updates each ring at least one time.
 *  @param {number} rounds The rounds of the piece.
 *  @param {number} pieces The pieces of the model. */
export function countSweeps(rounds, pieces) {
  const steps = Math.min(MAX_STEPS, MODEL_STEPS / pieces);
  return Math.ceil(Math.min(40 + 4 * rounds * rounds, steps / rounds));
}

/** Whether the yarn tail draws the last round closed.
 *  @param {Piece} piece */
function drawnClosed({ rounds, panel, torus }) {
  if (panel || torus) return false;
  const last = rounds.at(-1)?.count ?? 0;
  return last <= DRAWN && last < (rounds.at(-2)?.count ?? 0);
}

/** How many loops lie along the last edge of a piece.
 *  @param {Piece} piece */
function edgeLoops(piece) {
  const last = piece.rounds.at(-1)?.count ?? 0;
  return last < 2 || piece.torus || drawnClosed(piece) ? 0 : last;
}

/** The yarn of each matrix of a Shape, as `#rrggbb`.
 *  @param {Piece} made @returns {string[]} */
export function stitchColors(made) {
  const piece = bothFaces(made);
  const colors = piece.rounds.flatMap(({ stitches }) =>
    stitches.flatMap(({ type, color }) => type === "inc" ? [color, color] : [color]));
  return colors.concat(colors.slice(colors.length - edgeLoops(piece)));
}

/** Finds the goals of a profile. The first ring does not have a radius yet.
 *  @param {Piece["rounds"]} rounds
 *  @returns {{ rest: Float64Array, rise: Float64Array, bend: Float64Array }} The
 *    radius of each ring, its distance from the ring before it, and how much
 *    it evens out a fold. */
function measureRounds(rounds) {
  const rest = new Float64Array(rounds.length + 1);
  const rise = new Float64Array(rounds.length + 1);
  const bend = new Float64Array(rounds.length + 1);
  for (const [i, round] of rounds.entries()) {
    rest[i + 1] = round.count / TAU;
    rise[i + 1] = round.stitches.reduce((sum, s) => sum + HEIGHTS[s.type], 0) / round.stitches.length;
    // Fabric folds sharply along a round that works into single loops.
    const creased = round.stitches.filter((s) => s.loop !== "both").length / round.stitches.length;
    bend[i] = 0.05 * (1 - creased);
  }
  return { rest, rise, bend };
}

/**
 * Finds the radius of every ring and its distance below the top, from ring 0
 * on. The loop pulls each ring toward the length of its stitches and each
 * pair of neighbors toward the height of the stitches between them. The stuffing pushes the surface
 * outward, so the flat disc at the start of a ball turns into a dome. The rows
 * of a panel do not settle, because its fabric lies flat.
 * @param {Piece} piece @param {number} sweeps How often to update each ring.
 * @returns {{ radii: Float64Array, heights: Float64Array }}
 */
function settle(piece, sweeps) {
  const { rounds, stuffing, chain } = piece;
  const n = rounds.length;
  const { rest, rise, bend } = measureRounds(rounds);
  const first = rest[1] ?? 0;
  // A long first round leaves a hole that its stitches cannot reach across.
  rest[0] = chain ? Math.min((2 * chain) / TAU, first) : Math.max(MAGIC_CIRCLE, first - (rise[1] ?? 0));
  const drawn = drawnClosed(piece);
  if (drawn) rest[n] = Math.min(rest[n] ?? 0, DRAWN_RADIUS);
  // Fabric gathers more easily than it stretches, so a ring is never wider
  // than the stitches between it and a narrower ring can reach.
  for (let i = 1; i <= n; i++) rest[i] = Math.min(rest[i] ?? 0, (rest[i - 1] ?? 0) + (rise[i] ?? 0));
  for (let i = n; i > 0; i--) rest[i - 1] = Math.min(rest[i - 1] ?? 0, (rest[i] ?? 0) + (rise[i] ?? 0));

  const r = Float64Array.from(rest);
  const y = new Float64Array(n + 1);
  if (piece.panel) {
    for (let i = 1; i <= n; i++) y[i] = (y[i - 1] ?? 0) + (rise[i] ?? 0);
    return { radii: r, heights: y };
  }
  for (let i = 1; i <= n; i++) {
    const h = rise[i] ?? 0;
    const across = (r[i] ?? 0) - (r[i - 1] ?? 0);
    y[i] = (y[i - 1] ?? 0) + Math.sqrt(Math.max(h * h - across * across, 0.0025 * h * h));
  }
  const widest = rest.reduce((a, b) => Math.max(a, b), 0);
  // The loop pulls a wide ring back more weakly than a narrow one, up to a
  // limit. The push follows that rule, so stuffing stretches every size of
  // piece alike.
  const push = 0.2 * stuffing * Math.min(1 / widest, widest / 3);
  for (let sweep = 0; sweep < sweeps; sweep++) {
    for (let i = 0; i <= n; i++) {
      const a = Math.max(i - 1, 0);
      const b = Math.min(i + 1, n);
      const dr = (r[b] ?? 0) - (r[a] ?? 0);
      const dy = (y[b] ?? 0) - (y[a] ?? 0);
      const length = Math.hypot(dr, dy) || 1;
      y[i] = (y[i] ?? 0) - (push * dr) / length;
      if (i === 0) continue;
      const goal = rest[i] ?? 0;
      let radius = (r[i] ?? 0) + (push * dy) / length;
      radius += Math.min(0.5, 1.5 / (goal * goal)) * (goal - radius);
      r[i] = Math.max(radius, 0.05);
      if (i < n) {
        const k = bend[i] ?? 0;
        r[i] = (r[i] ?? 0) + k * (((r[i - 1] ?? 0) + (r[i + 1] ?? 0)) / 2 - (r[i] ?? 0));
        y[i] = (y[i] ?? 0) + k * (((y[i - 1] ?? 0) + (y[i + 1] ?? 0)) / 2 - (y[i] ?? 0));
      }
    }
    for (let i = 1; i <= n; i++) {
      const dr = (r[i] ?? 0) - (r[i - 1] ?? 0);
      const dy = (y[i] ?? 0) - (y[i - 1] ?? 0);
      const length = Math.hypot(dr, dy) || 1;
      const pull = (0.9 * (length - (rise[i] ?? 0))) / length;
      // The smaller ring holds less yarn, so it gives way more.
      const inner = (r[i] ?? 0) / ((r[i] ?? 0) + (r[i - 1] ?? 0));
      if (i > 1) r[i - 1] = (r[i - 1] ?? 0) + inner * pull * dr;
      y[i - 1] = (y[i - 1] ?? 0) + inner * pull * dy;
      r[i] = Math.max((r[i] ?? 0) - (1 - inner) * pull * dr, 0.05);
      y[i] = (y[i] ?? 0) - (1 - inner) * pull * dy;
    }
    if (drawn) r[n] = rest[n] ?? 0;
    // The push lifts a round that widens. Without this limit, a round after
    // a neck folds up around the rounds before it.
    for (let i = 1; i <= n; i++) y[i] = Math.max(y[i] ?? 0, y[i - 1] ?? 0);
  }
  return { radii: r, heights: y };
}

/**
 * Bends each ring into its outline. A stuffed ring is round. Without
 * stuffing, a tube lies flat in two layers, and a shallow pouch sinks along
 * its axis. The rings after a chain start long and thin, because the first
 * round works around both sides of the chain.
 * @param {Piece} piece @param {Float64Array} radii @param {Float64Array} heights
 * @returns {Section[]}
 */
function outlines({ rounds, stuffing, chain, panel }, radii, heights) {
  if (panel) return Array.from(radii, (radius, i) => section(radius, Math.min(radius, PANEL), 0.15, -(heights[i] ?? 0)));
  const widest = radii.reduce((a, b) => Math.max(a, b), 0);
  const top = heights[0] ?? 0;
  const tall = smoothstep(0.3, 0.8, ((heights.at(-1) ?? 0) - top) / (2 * widest));
  const limp = (1 - stuffing) ** 4;
  const flat = limp * tall;
  const closed = rounds.length > 1 ? 1 - (radii.at(-1) ?? 0) / widest : 0;
  const sink = 1 - 0.5 * limp * (1 - tall) * closed;
  // Stuffing turns the corners of a flat outline into an ellipse.
  const soft = 0.15 + 1.5 * stuffing;
  const straight = chain ? (2 * chain) / TAU - CHAIN : 0;
  // The first round of a mat lies beside its chain instead of standing on it.
  const drop = chain ? 0.85 * (1 - tall) * ((heights[1] ?? 0) - top) : 0;
  const spread = 0.6 * Math.max(stuffing, 1 - tall);
  let along = 0;
  return Array.from(radii, (radius, i) => {
    if (i > 0) along += Math.hypot(radius - (radii[i - 1] ?? 0), (heights[i] ?? 0) - (heights[i - 1] ?? 0));
    let depth = radius;
    if (chain) depth = Math.min(radius, Math.max(radius - straight, CHAIN + spread * along, Math.min(CHAIN + along, FLAT)));
    depth += flat * (Math.min(depth, FLAT) - depth);
    return section(radius, depth, soft, -sink * ((heights[i] ?? 0) - top - (i > 0 ? drop : 0)));
  });
}

/**
 * @param {number} radius @param {number} depth Half of the extent along z,
 *   up to the radius. The width follows, so that the ring keeps its length.
 * @param {number} soft @param {number} y @returns {Section}
 */
function section(radius, depth, soft, y) {
  const outline = new Float64Array(3 * (SAMPLES + 1));
  const reach = (TAU * (radius - depth)) / 4;
  let length = 0;
  for (let i = 0; i <= SAMPLES; i++) {
    const cos = COS[i] ?? 0;
    const x = depth * cos + (reach * cos * Math.sqrt(1 + soft * soft)) / Math.sqrt(cos * cos + soft * soft);
    const z = -depth * (SIN[i] ?? 0);
    if (i > 0) length += Math.hypot(x - (outline[3 * i - 3] ?? 0), z - (outline[3 * i - 2] ?? 0));
    outline[3 * i] = x;
    outline[3 * i + 1] = z;
    outline[3 * i + 2] = length;
  }
  const fit = (TAU * radius) / length;
  for (let i = 0; i < outline.length; i++) outline[i] = (outline[i] ?? 0) * fit;
  return { y, frame: null, outline, length: length * fit };
}

/** Finds a point in the plane of a ring.
 *  @param {Section} section @param {number} x @param {number} z @returns {Vec3} */
function place({ y, frame }, x, z) {
  return frame ? add(frame.at, add(scale(frame.x, x), scale(frame.z, z))) : [x, y, z];
}

/**
 * @param {Section} section
 * @param {number} turn How far along the ring, where 1 is a whole turn.
 * @returns {Vec3}
 */
export function pointOn(section, turn) {
  const { outline, length } = section;
  const target = (turn - Math.floor(turn)) * length;
  let low = 0;
  let high = SAMPLES;
  while (high - low > 1) {
    const mid = (low + high) >> 1;
    if ((outline[3 * mid + 2] ?? 0) <= target) low = mid;
    else high = mid;
  }
  const from = outline[3 * low + 2] ?? 0;
  const t = (target - from) / ((outline[3 * high + 2] ?? 0) - from || 1);
  const x = outline[3 * low] ?? 0;
  const z = outline[3 * low + 1] ?? 0;
  return place(section, x + t * ((outline[3 * high] ?? 0) - x), z + t * ((outline[3 * high + 1] ?? 0) - z));
}

/**
 * Stands each stitch on the stitches that it works into. The stitches of a
 * round share its ring evenly, and the round turns so that its stitches
 * lean as little as possible.
 * @param {Piece} piece @param {Section[]} sections @param {Shape["torus"]} torus
 * @returns {{ stitches: Float32Array, offsets: number[] }}
 *   The offsets hold where stitch 1 of each ring starts, in turns.
 */
function placeStitches(piece, sections, torus) {
  const { rounds } = piece;
  const total = rounds.reduce((sum, round) => sum + round.count, 0);
  const edge = edgeLoops(piece);
  const stitches = new Float32Array(16 * (total + edge));
  // The middle of stitch 1 of a bent tube faces exactly along the axis of the
  // ring, so a pattern can lay the ring level by that stitch.
  const offsets = [torus === "bent" ? -0.5 / (rounds[0]?.count ?? 1) : 0];
  let first = 0;
  for (const [i, round] of rounds.entries()) {
    const below = /** @type {Section} */ (sections[i]);
    const ring = /** @type {Section} */ (sections[i + 1]);
    const uses = round.stitches.reduce((sum, s) => sum + (s.type === "dec" ? 2 : 1), 0);
    // Where each stitch stands in the round before, and how much of that
    // round it takes, both in stitches.
    /** @type {{ root: number, takes: number }[]} */
    const feet = [];
    let used = 0;
    for (const { type } of round.stitches) {
      if (type === "inc") {
        feet.push({ root: used + 0.3, takes: 0.5 }, { root: used + 0.7, takes: 0.5 });
      } else {
        const takes = type === "dec" ? 2 : 1;
        feet.push({ root: used + takes / 2, takes });
      }
      used += type === "dec" ? 2 : 1;
    }
    const start = offsets[i] ?? 0;
    const lean = feet.reduce((sum, { root }, j) => sum + root / uses - (j + 0.5) / round.count, 0) / round.count;
    const offset = start + (i === 0 ? 0 : lean);
    offsets.push(offset);

    const width = ring.length / round.count;
    const step = Math.min(0.5 / round.count, 0.02);
    for (const [j, { root, takes }] of feet.entries()) {
      const at = offset + (j + 0.5) / round.count;
      const foot = pointOn(below, i === 0 ? at : start + root / uses);
      const up = subtract(pointOn(ring, at), foot);
      const side = unit(subtract(pointOn(ring, at - step), pointOn(ring, at + step)));
      const out = unit(cross(side, up));
      // A decrease spreads over both of the stitches that it closes.
      const wide = Math.max(width, (width + (below.length * takes) / uses) / 2);
      put(first + j, foot, scale(side, wide), up, out, wide);
      if (edge && i === rounds.length - 1) {
        // The loops lie flat on the edge and face away from the piece.
        const from = pointOn(ring, at - 0.5 / round.count);
        put(total + j, from, scale(out, -0.7), subtract(pointOn(ring, at + 0.5 / round.count), from), unit(up), 0.7 * width);
      }
    }
    first += round.count;
  }
  return { stitches, offsets };

  /** Writes the matrix of a stitch.
   *  @param {number} index @param {Vec3} foot @param {Vec3} side
   *  @param {Vec3} up @param {Vec3} out @param {number} wide */
  function put(index, foot, side, up, out, wide) {
    const front = scale(out, Math.min(1.1, Math.max(0.35, wide)));
    stitches.set([...side, 0, ...up, 0, ...front, 0, ...foot, 1], 16 * index);
  }
}

/**
 * Spans the rings with triangles, a band for each round, so that a change
 * of yarn between two rounds keeps a sharp edge.
 * @param {Piece} piece @param {Section[]} sections @param {number[]} offsets
 * @param {number} columns The quads around each ring.
 * @returns {Skin}
 */
function buildSkin(piece, sections, offsets, columns) {
  const { rounds } = piece;
  /** @type {number[]} */
  const positions = [];
  /** @type {number[]} */
  const normals = [];
  /** @type {number[]} */
  const indices = [];
  /** @type {number[]} */
  const stitch = [];

  /** @param {number} ring @param {number} turn @param {number} owner */
  const vertex = (ring, turn, owner) => {
    const at = /** @type {Section} */ (sections[ring]);
    // The two ends of a closed tube are the same ring.
    const before = sections[ring - 1] ?? (piece.torus ? sections.at(-2) : at) ?? at;
    const after = sections[ring + 1] ?? (piece.torus ? sections[1] : at) ?? at;
    const point = pointOn(at, turn);
    const side = subtract(pointOn(at, turn - 0.01), pointOn(at, turn + 0.01));
    const out = unit(cross(side, subtract(pointOn(after, turn), pointOn(before, turn))));
    positions.push(point[0] - INSET * out[0], point[1] - INSET * out[1], point[2] - INSET * out[2]);
    normals.push(...out);
    stitch.push(owner);
  };
  /** Closes a ring of the skin whose vertices start at the index.
   *  @param {number} from @param {number} ring @param {number} facing 1 at
   *    the top and -1 at the bottom. */
  const cap = (from, ring, facing) => {
    const middle = stitch.length;
    positions.push(0, sections[ring]?.y ?? 0, 0);
    normals.push(0, facing, 0);
    stitch.push(stitch[from] ?? 0);
    for (let c = 0; c < columns; c++) {
      indices.push(middle, from + (facing > 0 ? c : c + 1), from + (facing > 0 ? c + 1 : c));
    }
  };

  let first = 0;
  for (const [i, { count }] of rounds.entries()) {
    const start = stitch.length;
    for (const ring of [i, i + 1]) {
      for (let c = 0; c <= columns; c++) {
        const turn = c / columns;
        const along = turn - (offsets[i + 1] ?? 0);
        vertex(ring, turn, first + Math.min(Math.floor((along - Math.floor(along)) * count), count - 1));
      }
    }
    for (let c = 0; c < columns; c++) {
      const a = start + c;
      const b = a + columns + 1;
      indices.push(a, b, a + 1, a + 1, b, b + 1);
    }
    if (i === 0 && !piece.torus && (piece.chain || count <= 2 * DRAWN)) cap(start, 0, 1);
    if (i === rounds.length - 1 && (piece.panel || drawnClosed(piece))) cap(start + columns + 1, i + 1, -1);
    first += count;
  }
  return {
    positions: Float32Array.from(positions),
    normals: Float32Array.from(normals),
    indices: Uint32Array.from(indices),
    stitch: Uint32Array.from(stitch),
  };
}

/** @param {Section[]} sections @returns {{ center: Vec3, radius: number }} */
function bounds(sections) {
  const heights = sections.map(({ y }) => y);
  // A bent tube lies around the origin.
  const middle = sections[0]?.frame ? 0 : (Math.min(...heights) + Math.max(...heights)) / 2;
  let radius = 0;
  for (const section of sections) {
    const { outline } = section;
    for (let i = 0; i < outline.length; i += 3) {
      const [x, y, z] = place(section, outline[i] ?? 0, outline[i + 1] ?? 0);
      radius = Math.max(radius, Math.hypot(x, y - middle, z));
    }
  }
  // The yarn of the stitches stands out from the rings.
  return { center: [0, middle, 0], radius: radius + 0.4 };
}

/** @param {number} from @param {number} to @param {number} x */
export function smoothstep(from, to, x) {
  const t = Math.min(1, Math.max(0, (x - from) / (to - from)));
  return t * t * (3 - 2 * t);
}

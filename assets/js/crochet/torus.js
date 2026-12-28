// The two ways in which a tube closes into a ring. A tube that is wider than
// it is long folds, so that its two edges meet in the hole, as on a donut. A
// longer tube bends until its two ends meet, as on a wreath. The module does
// not touch the DOM or Three.js, so its tests run in Node.

/**
 * @typedef {import("./vector.js").Vec3} Vec3
 *
 * @typedef {object} Frame Where a round of a bent tube lies. The directions
 *   are unit vectors at right angles.
 * @property {Vec3} at The middle of the round.
 * @property {Vec3} x The direction along the axis of the ring.
 * @property {Vec3} y The direction to earlier rounds.
 * @property {Vec3} z The direction to the middle of the ring.
 */

const TAU = 2 * Math.PI;
/** The least radius of the hole. It leaves room for the yarn around it. */
const HOLE = 0.6;
/** How strongly a round resists stitches that gather, where 1 is how strongly
 *  it resists a stretch. */
const GATHER = 0.2;
/** The least push from the inside. It keeps the two layers of an empty ring
 *  apart. */
const HOLLOW = 0.3;

/**
 * Whether a tube folds into a ring instead of bending into one. A tube bends
 * when it is longer than the round of its average stitch, because the ring of
 * a shorter tube does not have room for a hole.
 * @param {number[]} counts The stitches of each round.
 * @param {number} length The length of the tube, in stitches.
 */
export function folds(counts, length) {
  const total = counts.reduce((sum, count) => sum + count, 0);
  return length * total < counts.reduce((sum, count) => sum + count * count, 0);
}

/**
 * Finds the profile of a tube whose two edges meet, as `settle` of geometry.js
 * finds the one of an open piece. The widest rounds lie on the outside of the
 * ring. When every round is equally wide, the two edges meet in the hole.
 * @param {{ rest: Float64Array, rise: Float64Array, bend: Float64Array }} rounds
 *   The radius of each ring of the tube, the distance of the ring from the one
 *   before it, and how much the ring evens out a fold. The last ring is the
 *   first one again.
 * @param {number} stuffing @param {number} sweeps How often to update each ring.
 * @returns {{ radii: Float64Array, heights: Float64Array }}
 */
export function foldTube({ rest, rise, bend }, stuffing, sweeps) {
  const n = rest.length - 1;
  const at = (/** @type {Float64Array} */ list, /** @type {number} */ i) => list[i] ?? 0;
  const length = rise.reduce((sum, h) => sum + h, 0);
  const mean = rest.subarray(0, n).reduce((sum, r) => sum + r, 0) / n;
  // Start from a round profile whose outer side holds the widest rounds.
  const angles = new Float64Array(n);
  let [across, along] = [-0.05 * mean, 0];
  for (let i = 0; i < n; i++) {
    if (i > 0) angles[i] = at(angles, i - 1) + (TAU * at(rise, i)) / length;
    across += (2 * (at(rest, i) - mean) * Math.cos(at(angles, i))) / n;
    along += (2 * (at(rest, i) - mean) * Math.sin(at(angles, i))) / n;
  }
  const outer = Math.atan2(along, across);
  const round = length / TAU;
  const middle = Math.max(mean, round + HOLE);
  const r = new Float64Array(n + 1);
  const y = new Float64Array(n + 1);
  for (let i = 0; i < n; i++) {
    r[i] = middle + round * Math.cos(at(angles, i) - outer);
    y[i] = round * Math.sin(at(angles, i) - outer);
  }

  const widest = rest.reduce((a, b) => Math.max(a, b), 0);
  const push = 0.2 * Math.max(stuffing, HOLLOW) * Math.min(1 / widest, widest / 3);
  for (let sweep = 0; sweep < sweeps; sweep++) {
    for (let i = 0; i < n; i++) {
      const a = (i + n - 1) % n;
      const b = (i + 1) % n;
      const dr = at(r, b) - at(r, a);
      const dy = at(y, b) - at(y, a);
      const long = Math.hypot(dr, dy) || 1;
      const goal = at(rest, i);
      const radius = at(r, i) + (push * dy) / long;
      const pull = Math.min(0.5, 1.5 / (goal * goal)) * (radius < goal ? GATHER : 1);
      const k = at(bend, i);
      r[i] = (1 - k) * (radius + pull * (goal - radius)) + (k * (at(r, a) + at(r, b))) / 2;
      y[i] = (1 - k) * (at(y, i) - (push * dr) / long) + (k * (at(y, a) + at(y, b))) / 2;
    }
    for (let i = 0; i < n; i++) {
      const b = (i + 1) % n;
      const dr = at(r, b) - at(r, i);
      const dy = at(y, b) - at(y, i);
      const long = Math.hypot(dr, dy) || 1;
      const part = (0.45 * (long - at(rise, i + 1))) / long;
      r[i] = Math.max(at(r, i) + part * dr, HOLE);
      y[i] = at(y, i) + part * dy;
      r[b] = Math.max(at(r, b) - part * dr, HOLE);
      y[b] = at(y, b) - part * dy;
    }
  }
  r[n] = at(r, 0);
  y[n] = at(y, 0);
  const top = y.reduce((a, b) => Math.min(a, b), Infinity);
  return { radii: r, heights: y.map((height) => height - top) };
}

/**
 * Bends a tube until its two ends meet. The ring faces the viewer. Its round 1
 * starts at the top, and the later rounds follow clockwise. Each round starts at
 * the side that faces the viewer and leads around the outer side of the ring.
 * @param {number[]} along The distance of each ring from the start of the tube.
 * @param {number} thick How far the tube reaches from its middle to the hole.
 * @returns {Frame[]}
 */
export function bendTube(along, thick) {
  const length = along.at(-1) || 1;
  const radius = Math.max(length / TAU, thick + HOLE);
  return along.map((far) => {
    const angle = (TAU * far) / length;
    const [cos, sin] = [Math.cos(angle), Math.sin(angle)];
    return { at: [radius * sin, radius * cos, 0], x: [0, 0, 1], y: [-cos, sin, 0], z: [-sin, -cos, 0] };
  });
}

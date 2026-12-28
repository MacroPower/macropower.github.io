// The curve that a piece with two sewn ends follows, such as the handle of a
// mug. The curve is as long as the piece, and it leaves the surface at both
// ends at a right angle. The module does not simulate the fabric. It does not
// touch the DOM or Three.js, so its tests run in Node.

import { add, cross, dot, rotate, scale, subtract, turnBetween, unit } from "./vector.js";

/**
 * @typedef {import("./vector.js").Vec3} Vec3
 *
 * @typedef {object} End One end of a curve. The directions are unit vectors.
 * @property {Vec3} at
 * @property {Vec3} out The direction away from the surface.
 * @property {Vec3} toward The direction that the curve leans toward after it
 *   leaves the surface.
 *
 * @typedef {object} Station A point on a curve.
 * @property {Vec3} at
 * @property {Vec3} ahead The unit vector along the curve.
 * @property {Vec3} side A unit vector at a right angle to the curve. It turns
 *   around the curve only as far as the curve bends.
 * @property {Vec3} bend The direction to the inner side of the bend. Its
 *   length is the inverse of the radius.
 *
 * @typedef {object} Curve
 * @property {number} length
 * @property {(far: number) => Station} station The point at a distance from
 *   the start along the curve. The curve continues straight past its ends.
 */

const UP = /** @type {Vec3} */ ([0, 1, 0]);
const RIGHT = /** @type {Vec3} */ ([1, 0, 0]);
/** The samples of the curve. */
const STEPS = 128;
/** The least distance between two ends that tells the direction from one to
 *  the other. */
const NEAR = 0.5;
/** How far a curve that leans to the side runs away from the surface before it
 *  turns. */
const STEM = 2.5;
/** How much each of the 6 control points of a curve adds to each sample. */
const WEIGHTS = Array.from({ length: STEPS + 1 }, (_, i) => {
  const t = i / STEPS;
  return [1, 5, 10, 10, 5, 1].map((times, j) => times * t ** j * (1 - t) ** (5 - j));
});

/**
 * Finds a smooth curve between two ends. The curve is longer than the length
 * when the ends are too far apart for it. When neither end leans to a side of
 * the line between them, a curve that needs room rises over that line.
 * @param {End} from @param {End} to @param {number} length
 * @param {Vec3} beside The unit vector along which a loop opens whose two
 *   ends are at the same place. It is at a right angle to `from.out`.
 * @param {Vec3} [side] The side of the curve at its start.
 * @returns {Curve}
 */
export function curveBetween(from, to, length, beside, side = beside) {
  const gap = subtract(to.at, from.at);
  const distance = Math.hypot(...gap);
  const chord = distance > NEAR ? unit(gap) : beside;

  // Two ends that point along the line between them leave the side open.
  const lean = Math.max(...[from, to].map(({ toward }) => Math.hypot(...cross(toward, chord))));
  const level = subtract(UP, scale(chord, chord[1]));
  const rise = Math.hypot(...level) > 0.5 ? unit(level) : unit(subtract(RIGHT, scale(chord, chord[0])));
  const open = 1 - Math.min(1, Math.max(0, (lean - 0.5) / 0.3));

  // A loop is wider than the distance between its ends.
  const middle = unit(add(from.toward, to.toward));
  const [wide = beside, spare = beside] = [chord, beside].map((way) => subtract(way, scale(middle, dot(way, middle))));
  const apart = unit(Math.hypot(...wide) > 0.3 ? wide : spare);

  // A curve between two ends that face each other is straight up to here.
  const straight = distance / 5;
  let low = distance / 10;
  let high = length + distance;
  let points = trace(controls(low));
  if (measure(points) < length) {
    for (let i = 0; i < 30; i++) {
      const reach = (low + high) / 2;
      points = trace(controls(reach));
      if (measure(points) < length) low = reach;
      else high = reach;
    }
  }
  return follow(points, from.out, scale(to.out, -1), side);

  /** @param {number} reach How far the curve reaches away from its ends.
   *  @returns {Vec3[]} The control points of a Bezier curve. */
  function controls(reach) {
    const spread = scale(apart, 2.5 * Math.max(0, reach - distance / 2));
    return [...end(from, chord, -1), ...end(to, scale(chord, -1), 1).reverse()];

    /** @param {End} end @param {Vec3} across The direction to the other end.
     *  @param {number} sign @returns {Vec3[]} */
    function end({ at, out, toward: goal }, across, sign) {
      // An end that points away from the other one leads around the side. An
      // end that points at the other one bulges only where it has yarn left.
      const away = dot(goal, across) < 0;
      const toward = away ? unit(add(scale(goal, 1 - open), scale(rise, open))) : goal;
      const lift = away ? 0 : 3 * open * Math.max(0, reach - straight);
      const bent = Math.min(1, turnBetween(out, toward).angle / (Math.PI / 2));
      const first = add(at, scale(out, reach + bent * (Math.min(reach, STEM) - reach)));
      // The curve turns back toward the other end after it left the surface.
      // An end that bends away from the other end keeps that lean.
      const on = subtract(toward, scale(across, Math.min(0, dot(toward, across)) * (1 - bent)));
      const next = add(scale(on, reach * (1 + bent)), add(scale(rise, lift), scale(spread, sign)));
      return [at, first, add(first, next)];
    }
  }
}

/** Samples a Bezier curve.
 *  @param {Vec3[]} controls @returns {Vec3[]} */
function trace(controls) {
  return WEIGHTS.map((weights) => {
    /** @type {Vec3} */
    const sum = [0, 0, 0];
    for (const [j, [x, y, z]] of controls.entries()) {
      const weight = weights[j] ?? 0;
      sum[0] += weight * x;
      sum[1] += weight * y;
      sum[2] += weight * z;
    }
    return sum;
  });
}

/** @param {Vec3[]} points */
function measure(points) {
  let length = 0;
  for (let i = 1; i < points.length; i++) {
    length += Math.hypot(...subtract(/** @type {Vec3} */ (points[i]), /** @type {Vec3} */ (points[i - 1])));
  }
  return length;
}

/** Spaces the samples of a curve evenly and finds their directions.
 *  @param {Vec3[]} points @param {Vec3} first The direction at the start.
 *  @param {Vec3} last The direction at the end.
 *  @param {Vec3} start The side at the start.
 *  @returns {Curve} */
function follow(points, first, last, start) {
  const length = measure(points);
  const step = length / STEPS || 1;
  /** @type {Vec3[]} */
  const at = [];
  let i = 0;
  let passed = 0;
  for (let k = 0; k <= STEPS; k++) {
    for (;;) {
      const a = /** @type {Vec3} */ (points[i]);
      const way = subtract(/** @type {Vec3} */ (points[i + 1]), a);
      const long = Math.hypot(...way);
      const left = k * step - passed;
      if (left <= long || i === STEPS - 1) {
        at.push(add(a, scale(way, long > 0 ? Math.min(1, left / long) : 0)));
        break;
      }
      passed += long;
      i++;
    }
  }
  /** @param {readonly Vec3[]} list @param {number} k */
  const pick = (list, k) => /** @type {Vec3} */ (list[Math.min(STEPS, Math.max(0, k))]);
  const ahead = at.map((_, k) => {
    if (k === 0) return first;
    return k === STEPS ? last : unit(subtract(pick(at, k + 1), pick(at, k - 1)));
  });
  const side = [start];
  for (let k = 1; k <= STEPS; k++) {
    const { axis, angle } = turnBetween(pick(ahead, k - 1), pick(ahead, k));
    side.push(rotate(pick(side, k - 1), axis, angle));
  }
  const bend = at.map((_, k) => scale(subtract(pick(ahead, k + 1), pick(ahead, k - 1)), 1 / (2 * step)));
  return {
    length,
    station(far) {
      const held = Math.min(length, Math.max(0, far)) / step;
      const k = Math.min(STEPS - 1, Math.floor(held));
      const part = held - k;
      /** @param {readonly Vec3[]} list */
      const mix = (list) => add(scale(pick(list, k), 1 - part), scale(pick(list, k + 1), part));
      const way = unit(mix(ahead));
      const across = mix(side);
      return {
        at: add(mix(at), scale(way, far - held * step)),
        ahead: way,
        side: unit(subtract(across, scale(way, dot(across, way)))),
        bend: far >= 0 && far <= length ? mix(bend) : [0, 0, 0],
      };
    },
  };
}

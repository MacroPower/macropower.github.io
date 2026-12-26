// The vector math that the shape of a piece and the assembly of a toy
// share.

/** @typedef {[x: number, y: number, z: number]} Vec3 */

/** @param {Vec3} a @param {Vec3} b @returns {Vec3} */
export function add(a, b) {
  return [a[0] + b[0], a[1] + b[1], a[2] + b[2]];
}

/** @param {Vec3} a @param {Vec3} b @returns {Vec3} */
export function subtract(a, b) {
  return [a[0] - b[0], a[1] - b[1], a[2] - b[2]];
}

/** @param {Vec3} a @param {number} by @returns {Vec3} */
export function scale(a, by) {
  return [a[0] * by, a[1] * by, a[2] * by];
}

/** @param {Vec3} a @param {Vec3} b */
export function dot(a, b) {
  return a[0] * b[0] + a[1] * b[1] + a[2] * b[2];
}

/** @param {Vec3} a @param {Vec3} b @returns {Vec3} */
export function cross(a, b) {
  return [a[1] * b[2] - a[2] * b[1], a[2] * b[0] - a[0] * b[2], a[0] * b[1] - a[1] * b[0]];
}

/** @param {Vec3} a @returns {Vec3} */
export function unit(a) {
  return scale(a, 1 / (Math.hypot(...a) || 1));
}

/**
 * @param {Vec3} a @param {Vec3} axis The unit vector to turn around,
 *   counterclockwise when it points at the viewer.
 * @param {number} angle In radians.
 * @returns {Vec3}
 */
export function rotate(a, axis, angle) {
  const cos = Math.cos(angle);
  const along = scale(axis, dot(a, axis) * (1 - cos));
  return add(add(scale(a, cos), scale(cross(axis, a), Math.sin(angle))), along);
}

/**
 * The shortest turn from one direction to another.
 * @param {Vec3} from A unit vector. @param {Vec3} to A unit vector.
 * @returns {{ axis: Vec3, angle: number }} The axis is a unit vector.
 */
export function turnBetween(from, to) {
  const normal = cross(from, to);
  const sin = Math.hypot(...normal);
  const angle = Math.atan2(sin, dot(from, to));
  if (sin > 1e-6) return { axis: scale(normal, 1 / sin), angle };
  // Opposite directions do not name an axis, so take a fixed one.
  const across = Math.abs(from[0]) < 0.9 ? cross(from, [1, 0, 0]) : cross(from, [0, 0, 1]);
  return { axis: unit(across), angle };
}

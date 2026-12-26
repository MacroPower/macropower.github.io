// Puts the pieces of a pattern together at the places that its seams name.
// The first piece of each seam starts at the surface of the second one and
// points away from it. The pose on the seam leans it from there. The module
// does not simulate gravity or test for pieces that cross. It does not touch
// the DOM or Three.js, so its tests run in Node.

import { pointOn, shapePiece, smoothstep, stitchColors } from "./geometry.js";
import { add, cross, dot, rotate, scale, subtract, turnBetween, unit } from "./vector.js";

/**
 * @typedef {import("./notation.js").Pattern} Pattern
 * @typedef {import("./notation.js").Piece} Piece
 * @typedef {import("./notation.js").Place} Place
 * @typedef {import("./notation.js").Pose} Pose
 * @typedef {import("./notation.js").Direction} Direction
 * @typedef {import("./geometry.js").Model} Model
 * @typedef {import("./geometry.js").Shape} Shape
 * @typedef {import("./vector.js").Vec3} Vec3
 *
 * @typedef {object} Spot The middle of a place, in the coordinates of its
 *   piece. The three directions are unit vectors at right angles.
 * @property {Vec3} at
 * @property {Vec3} out The direction away from the piece.
 * @property {Vec3} along The direction from later stitches to earlier ones.
 * @property {Vec3} later The direction from earlier rounds to later ones.
 * @property {boolean} whole Whether the place is a whole round, so that the
 *   piece starts or ends there.
 * @property {number} ring The index of the ring, with a fraction between
 *   two rings.
 * @property {number} turn How far along the ring.
 * @property {number} length The extent of the place along the ring.
 * @property {number} height The extent of the place across its rounds.
 * @property {boolean} wide Whether the place counts as longer along the ring
 *   than across its rounds. A place does when it has at least as many
 *   stitches as rounds. The two extents of a single stitch are nearly equal,
 *   so a comparison of them changes from round to round.
 *
 * @typedef {object} Position Where a piece is in the toy. A pose bends a
 *   piece, so the direction depends on the point.
 * @property {(point: Vec3) => Vec3} move Maps a point of the piece.
 * @property {(point: Vec3, direction: Vec3) => Vec3} turn Maps a direction
 *   at a point of the piece.
 *
 * @typedef {{ low: Vec3, high: Vec3 }} Box
 */

/** @type {Readonly<Record<Direction, Readonly<Vec3>>>} */
const DIRECTIONS = {
  up: [0, 1, 0], down: [0, -1, 0], front: [0, 0, 1], back: [0, 0, -1], left: [-1, 0, 0], right: [1, 0, 0],
};
/** How far a flat piece, such as an eye, lies in front of the surface under
 *  it. The yarn of both takes that much room. */
const LIFT = 0.6;
/** The space between two parts that no seam joins. */
const GAP = 2;

/**
 * @param {Pattern} pattern
 * @returns {Model | null} The toy with its front along z and its top along
 *   y, or null when no piece has a round. The parts that no seam joins to
 *   the toy lie beside it.
 */
export function assemble({ pieces, seams, top, front }) {
  const drawn = [...pieces.keys()].filter((i) => pieces[i]?.rounds.length);
  if (drawn.length === 0) return null;
  // The copies of a piece differ only in their colors.
  /** @type {Map<string, Shape>} */
  const shapes = new Map();
  const size = {
    pieces: new Set(pieces.map((piece) => piece.name)).size,
    rounds: drawn.reduce((sum, i) => sum + pieceAt(i).rounds.length, 0),
  };
  for (const i of drawn) {
    const piece = pieceAt(i);
    if (!shapes.has(piece.name)) shapes.set(piece.name, shapePiece(piece, size));
  }
  const groups = joined();
  const main = groups[0] ?? [];

  // The first pass finds which way the toy stands without the leans, whose
  // directions depend on it.
  const still = position(main, (v) => v, false);
  const upright = stand(facing(top, still), facing(front, still));
  /** @type {{ stitches: Float32Array, colors: string[], skin: Model["skin"] }[]} */
  const parts = [];
  /** @type {Box | null} */
  let whole = null;
  // The parts beside the toy stand in columns that are as tall as the toy.
  let x = 0;
  let y = 0;
  let next = 0;
  for (const group of groups) {
    const places = position(group, group === main ? upright : (v) => v, true);
    const placed = group.map((i) => {
      const piece = pieceAt(i);
      return { ...moveShape(shapeOf(i), /** @type {Position} */ (places.get(i))), colors: stitchColors(piece) };
    });
    const box = boxOf(placed);
    if (whole === null) {
      whole = box;
      x = next = box.high[0] + GAP;
      y = box.high[1];
    } else {
      const [width, height] = subtract(box.high, box.low);
      if (y < whole.high[1] && y - height < whole.low[1]) {
        x = next;
        y = whole.high[1];
      }
      const middle = (whole.low[2] + whole.high[2] - box.low[2] - box.high[2]) / 2;
      const shift = /** @type {Vec3} */ ([x - box.low[0], y - box.high[1], middle]);
      for (const part of placed) shiftPart(part, shift);
      next = Math.max(next, x + width + GAP);
      y -= height + GAP;
    }
    parts.push(...placed);
  }
  return merge(parts);

  /** @param {number} i @returns {Piece} */
  function pieceAt(i) {
    return /** @type {Piece} */ (pieces[i]);
  }

  /** @param {number} i @returns {Shape} */
  function shapeOf(i) {
    return /** @type {Shape} */ (shapes.get(pieceAt(i).name));
  }

  /** @param {Place} place @param {boolean} sewn @returns {Spot} */
  function spotOf(place, sewn) {
    return findSpot(pieceAt(place.piece), shapeOf(place.piece), place, sewn);
  }

  /** Sorts the pieces into groups that the seams join. The first group is
   *  the toy. Each group starts with the piece that keeps still, which is
   *  the largest one that the pattern does not sew to another piece.
   *  @returns {number[][]} */
  function joined() {
    /** @type {Map<number, number[]>} */
    const groupOf = new Map(drawn.map((i) => [i, [i]]));
    for (const { from, to } of seams) {
      const a = groupOf.get(from.piece);
      const b = groupOf.get(to.piece);
      if (!a || !b || a === b) continue;
      a.push(...b);
      for (const i of b) groupOf.set(i, a);
    }
    const sewn = new Set(seams.map(({ from }) => from.piece));
    const weigh = (/** @type {number} */ i) => shapeOf(i).colors.length;
    const groups = [...new Set(groupOf.values())];
    for (const group of groups) {
      group.sort((a, b) => Number(sewn.has(a)) - Number(sewn.has(b)) || weigh(b) - weigh(a) || a - b);
    }
    const named = groupOf.get((top ?? front)?.piece ?? -1);
    const weight = (/** @type {number[]} */ group) =>
      group === named ? Infinity : group.reduce((sum, i) => sum + weigh(i), 0);
    const first = groups.reduce((a, b) => weight(b) > weight(a) ? b : a);
    return [first, ...groups.filter((group) => group !== first)];
  }

  /** Places the first piece of a group and then the others. Each step takes
   *  the first seam of the pattern that joins a new piece to the placed ones,
   *  so later seams of that piece do not move it.
   *  @param {number[]} group @param {(v: Vec3) => Vec3} start
   *  @param {boolean} leaning
   *  @returns {Map<number, Position>} */
  function position(group, start, leaning) {
    /** @type {Map<number, Position>} */
    const places = new Map();
    for (const i of group.slice(0, 1)) places.set(i, { move: start, turn: (_, v) => start(v) });
    for (;;) {
      const seam = seams.find(({ from, to }) => places.has(from.piece) !== places.has(to.piece)
        && pieceAt(from.piece).rounds.length && pieceAt(to.piece).rounds.length);
      if (!seam) return places;
      const { from, to, pose } = seam;
      const [here, there] = places.has(to.piece) ? [to, from] : [from, to];
      const anchor = /** @type {Position} */ (places.get(here.piece));
      places.set(there.piece, attach(
        { shape: shapeOf(here.piece), spot: spotOf(here, here === from), anchor },
        { shape: shapeOf(there.piece), spot: spotOf(there, there === from) },
        leaning ? pose : pose.filter(({ toward }) => toward === "turn"),
      ));
    }
  }

  /** @param {Place | null} place @param {Map<number, Position>} places
   *  @returns {Vec3 | null} The direction that the place faces. */
  function facing(place, places) {
    const at = place && places.get(place.piece);
    if (!at) return null;
    const spot = spotOf(place, false);
    return at.turn(spot.at, spot.out);
  }
}

/** Turns the toy so that its top faces up and its front faces the front.
 *  When the two are not at right angles, the top wins. A front without a top
 *  keeps the y axis as high as it can.
 *  @param {Vec3 | null} top @param {Vec3 | null} front
 *  @returns {(v: Vec3) => Vec3} */
function stand(top, front) {
  if (top && front) {
    const across = cross(top, front);
    if (Math.hypot(...across) > 1e-3) {
      const right = unit(across);
      const ahead = cross(right, top);
      return (v) => [dot(v, right), dot(v, top), dot(v, ahead)];
    }
  }
  if (front && !top) {
    const across = cross([0, 1, 0], front);
    if (Math.hypot(...across) > 1e-3) {
      const right = unit(across);
      const up = cross(front, right);
      return (v) => [dot(v, right), dot(v, up), dot(v, front)];
    }
  }
  const { axis, angle } = top ? turnBetween(top, [0, 1, 0]) : turnBetween(front ?? [0, 0, 1], [0, 0, 1]);
  return (v) => rotate(v, axis, angle);
}

/** Finds a place on the surface of a piece.
 *  @param {Piece} piece @param {Shape} shape @param {Place} place
 *  @param {boolean} sewn Whether a seam sews this place down. In a piece of
 *    one round, such a place is on the back, and every other whole round is
 *    on the front.
 *  @returns {Spot} */
function findSpot({ rounds }, shape, place, sewn) {
  const [from, to] = place.rounds.map((number) => rounds.findIndex((round) => round.number === number));
  const first = from ?? 0;
  const last = to ?? 0;
  const { sections, offsets, rings } = shape;
  if (!place.stitches) {
    const end = last === rounds.length - 1 && (rounds.length > 1 || sewn);
    const ring = end ? rounds.length : first === 0 ? 0 : (first + last + 1) / 2;
    const facing = end || ring > rounds.length / 2 ? -1 : 1;
    const { width = 0, depth = 0 } = rings[Math.round(ring)] ?? {};
    return {
      at: [0, surfaceAt(shape, ring, 0)[1], 0], out: [0, facing, 0], along: [1, 0, 0], later: [0, 0, -facing],
      whole: true, ring, turn: 0, length: width, height: depth, wide: true,
    };
  }
  const { count } = /** @type {Piece["rounds"][number]} */ (rounds[first]);
  const [a, b] = place.stitches;
  const span = ((b - a + count) % count) + 1;
  const ring = (first + last + 1) / 2;
  const turn = (offsets[first + 1] ?? 0) + (a - 1 + span / 2) / count;
  // A wide place can bend around an edge, so its direction is the average
  // over its width.
  const samples = [-0.4, -0.2, 0, 0.2, 0.4].map((part) => facingAt(shape, ring, turn + (part * span) / count));
  const sum = samples.reduce(add);
  const middle = facingAt(shape, ring, turn);
  const out = Math.hypot(...sum) > 0.1 ? unit(sum) : middle;
  const side = subtract(surfaceAt(shape, ring, turn - 0.01), surfaceAt(shape, ring, turn + 0.01));
  const along = unit(subtract(side, scale(out, dot(side, out))));
  let height = 0;
  for (let i = first; i <= last; i++) {
    height += Math.hypot(...subtract(surfaceAt(shape, i + 1, turn), surfaceAt(shape, i, turn)));
  }
  return {
    at: surfaceAt(shape, ring, turn), out, along, later: cross(out, along),
    whole: false, ring, turn, length: ((sections[first + 1]?.length ?? 0) * span) / count, height,
    wide: span >= last - first + 1,
  };
}

/** @param {Shape} shape @param {number} ring @param {number} turn
 *  @returns {Vec3} */
function surfaceAt({ sections }, ring, turn) {
  const held = Math.min(sections.length - 1, Math.max(0, ring));
  const low = Math.floor(held);
  const [a, b] = [low, Math.ceil(held)].map((i) => pointOn(/** @type {Shape["sections"][number]} */ (sections[i]), turn));
  const from = /** @type {Vec3} */ (a);
  return add(from, scale(subtract(/** @type {Vec3} */ (b), from), held - low));
}

/** @param {Shape} shape @param {number} ring @param {number} turn
 *  @returns {Vec3} The direction away from the surface. */
function facingAt(shape, ring, turn) {
  const side = subtract(surfaceAt(shape, ring, turn - 0.01), surfaceAt(shape, ring, turn + 0.01));
  return unit(cross(side, subtract(surfaceAt(shape, ring + 0.5, turn), surfaceAt(shape, ring - 0.5, turn))));
}

/**
 * Finds how sharply a surface curves away from a spot.
 * @param {Shape} shape @param {Spot} spot
 * @param {"along" | "later"} way @param {number} reach How far from the
 *   spot to measure.
 * @returns {number} The inverse of the radius, negative for a hollow.
 */
function curvature(shape, spot, way, reach) {
  const { ring, turn } = spot;
  let drops = 0;
  let spread = 0;
  /** @param {number} drop @param {number} across */
  const measure = (drop, across) => {
    drops += drop;
    spread += across * across;
  };
  if (spot.whole) {
    // Look for the ring that is as wide as the piece on it.
    const step = spot.out[1] < 0 ? -1 : 1;
    const half = (/** @type {number} */ i) => (shape.rings[i]?.[way === "along" ? "width" : "depth"] ?? 0) / 2;
    let i = Math.round(ring);
    while (half(i) < reach && half(i + step) > half(i)) i += step;
    measure(Math.abs((shape.rings[i]?.y ?? 0) - spot.at[1]), half(i));
  } else {
    const around = shape.sections[Math.round(ring)]?.length ?? 1;
    const spacing = Math.hypot(...subtract(surfaceAt(shape, ring + 0.5, turn), surfaceAt(shape, ring - 0.5, turn)));
    for (const sign of [-1, 1]) {
      const point = way === "along"
        ? surfaceAt(shape, ring, turn + sign * Math.min(reach / around, 0.25))
        : surfaceAt(shape, ring + (sign * reach) / (spacing || 1), turn);
      const offset = subtract(point, spot.at);
      const drop = -dot(offset, spot.out);
      measure(drop, Math.sqrt(Math.max(dot(offset, offset) - drop * drop, 0)));
    }
  }
  return spread > 0.01 ? (2 * drops) / spread : 0;
}

/**
 * Joins a piece to one that has its position. The edge of the piece follows
 * the surface under it, and a leaning piece bends out of its seam, as a limb
 * does when its end is sewn down.
 * @param {{ shape: Shape, spot: Spot, anchor: Position }} base
 * @param {{ shape: Shape, spot: Spot }} added
 * @param {Pose[]} pose
 * @returns {Position}
 */
function attach({ shape: ground, spot: on, anchor }, { shape, spot }, pose) {
  const origin = anchor.move(on.at);
  const out = anchor.turn(on.at, on.out);
  const along = anchor.turn(on.at, on.along);
  const later = anchor.turn(on.at, on.later);

  // The long side of the end lies along the long side of the place.
  const goal = on.wide ? along : later;
  const long = spot.whole ? spot.along : spot.wide ? scale(spot.along, -1) : spot.later;
  const inward = scale(spot.out, -1);
  const third = cross(long, inward);
  const degrees = pose.reduce((sum, { toward, degrees }) => toward === "turn" ? sum + degrees : sum, 0);
  // Clockwise, seen from outside.
  const spin = (-degrees * Math.PI) / 180;
  const goalLong = rotate(goal, out, spin);
  const goalThird = cross(goalLong, out);
  const [halfLong, halfThird] = spot.wide
    ? [spot.length / 2, spot.height / 2]
    : [spot.height / 2, spot.length / 2];
  /** The extent of the end from its middle in a direction of the toy.
   *  @param {Vec3} way */
  const extent = (way) => Math.max(0.5, Math.hypot(halfLong * dot(way, goalLong), halfThird * dot(way, goalThird)));

  const bends = {
    along: curvature(ground, on, "along", extent(along)),
    later: curvature(ground, on, "later", extent(later)),
  };
  const most = Math.max(halfLong, halfThird, 0.5);
  /** How far the surface lies behind the plane of the seam.
   *  @param {Vec3} side An offset from the middle of the seam. */
  const drop = (side) => {
    const depth = (bends.along * dot(side, along) ** 2 + bends.later * dot(side, later) ** 2) / 2;
    return Math.min(most, Math.max(-most, depth));
  };
  const deepest = Math.max(
    Math.abs(drop(scale(goalLong, halfLong))),
    Math.abs(drop(scale(goalThird, halfThird))),
  );
  const fade = 4 * deepest + 1;

  // How far the piece reaches from its seam, and how flat it is.
  const reach = shape.sections.reduce((far, { y }) => Math.max(far, (y - spot.at[1]) * inward[1]), 0);
  const lift = spot.whole ? LIFT * (1 - smoothstep(0.1, 0.35, reach / (2 * most))) : 0;

  let points = out;
  for (const { toward, degrees } of pose) {
    if (toward === "turn") continue;
    const [dx, dy, dz] = DIRECTIONS[toward];
    const { axis, angle } = turnBetween(points, [dx, dy, dz]);
    points = unit(rotate(points, axis, Math.min(angle, (degrees * Math.PI) / 180)));
  }
  const { axis, angle } = turnBetween(out, points);
  const toward = cross(axis, out);
  // A bend that is tighter than the piece is thick folds its inner side.
  const bend = spot.whole ? Math.min(1.2 * Math.max(extent(toward), 1) * angle, 0.6 * reach) : 0;

  /** Splits a point into its distance from the seam and its offset
   *  across it.
   *  @param {Vec3} point @returns {{ far: number, side: Vec3 }} */
  const locate = (point) => {
    const from = subtract(point, spot.at);
    const side = add(scale(goalLong, dot(from, long)), scale(goalThird, dot(from, third)));
    const far = dot(from, inward);
    const left = Math.min(1, Math.max(0, 1 - far / fade));
    return { far: far + lift - drop(side) * left * left, side };
  };
  /** @param {number} far */
  const angleAt = (far) => bend > 0 ? angle * Math.min(1, Math.max(0, far / bend)) : angle;
  return {
    move(point) {
      const { far, side } = locate(point);
      if (bend <= 0) return add(origin, rotate(add(side, scale(out, far)), axis, angle));
      const at = angleAt(far);
      const round = bend / angle;
      const straight = far - (at / angle) * bend;
      const middle = add(scale(out, round * Math.sin(at)), scale(toward, round * (1 - Math.cos(at))));
      return add(origin, add(middle, rotate(add(side, scale(out, straight)), axis, at)));
    },
    turn(point, way) {
      const turned = add(
        scale(out, dot(way, inward)),
        add(scale(goalLong, dot(way, long)), scale(goalThird, dot(way, third))),
      );
      return rotate(turned, axis, angleAt(locate(point).far));
    },
  };
}

/** @param {Shape} shape @param {Position} position */
function moveShape({ stitches, skin }, { move, turn }) {
  const moved = new Float32Array(stitches.length);
  for (let i = 0; i < stitches.length; i += 16) {
    const [side, up, front, foot] = [0, 4, 8, 12].map((column) => vector(stitches, i + column));
    if (!side || !up || !front || !foot) continue;
    const middle = add(foot, scale(up, 0.5));
    const half = scale(side, 0.5);
    const start = move(foot);
    moved.set(subtract(move(add(middle, half)), move(subtract(middle, half))), i);
    moved.set(subtract(move(add(foot, up)), start), i + 4);
    moved.set(turn(middle, front), i + 8);
    moved.set(start, i + 12);
    moved[i + 15] = 1;
  }
  const positions = new Float32Array(skin.positions.length);
  const normals = new Float32Array(skin.normals.length);
  for (let i = 0; i < positions.length; i += 3) {
    const point = vector(skin.positions, i);
    positions.set(move(point), i);
    normals.set(turn(point, vector(skin.normals, i)), i);
  }
  return { stitches: moved, skin: { ...skin, positions, normals } };
}

/** @param {Float32Array} numbers @param {number} i @returns {Vec3} */
function vector(numbers, i) {
  return [numbers[i] ?? 0, numbers[i + 1] ?? 0, numbers[i + 2] ?? 0];
}

/** Every foot of a stitch and every vertex of a skin.
 *  @param {{ stitches: Float32Array, skin: Model["skin"] }[]} parts
 *  @returns {Generator<Vec3>} */
function* pointsOf(parts) {
  for (const { stitches, skin } of parts) {
    for (let i = 12; i < stitches.length; i += 16) yield vector(stitches, i);
    for (let i = 0; i < skin.positions.length; i += 3) yield vector(skin.positions, i);
  }
}

/** @param {{ stitches: Float32Array, skin: Model["skin"] }[]} parts @returns {Box} */
function boxOf(parts) {
  /** @type {Vec3} */
  const low = [Infinity, Infinity, Infinity];
  /** @type {Vec3} */
  const high = [-Infinity, -Infinity, -Infinity];
  for (const point of pointsOf(parts)) {
    for (const axis of /** @type {const} */ ([0, 1, 2])) {
      low[axis] = Math.min(low[axis], point[axis]);
      high[axis] = Math.max(high[axis], point[axis]);
    }
  }
  return { low, high };
}

/** @param {{ stitches: Float32Array, skin: Model["skin"] }} part @param {Vec3} by */
function shiftPart({ stitches, skin: { positions } }, by) {
  for (let i = 12; i < stitches.length; i += 16) stitches.set(add(vector(stitches, i), by), i);
  for (let i = 0; i < positions.length; i += 3) positions.set(add(vector(positions, i), by), i);
}

/** @param {{ stitches: Float32Array, colors: string[], skin: Model["skin"] }[]} parts
 *  @returns {Model} */
function merge(parts) {
  /** @param {(part: typeof parts[number]) => ArrayLike<number>} pick */
  const size = (pick) => parts.reduce((sum, part) => sum + pick(part).length, 0);
  const stitches = new Float32Array(size((part) => part.stitches));
  const skin = {
    positions: new Float32Array(size((part) => part.skin.positions)),
    normals: new Float32Array(size((part) => part.skin.normals)),
    indices: new Uint32Array(size((part) => part.skin.indices)),
    stitch: new Uint32Array(size((part) => part.skin.stitch)),
  };
  let [stitch, vertex, index] = [0, 0, 0];
  for (const part of parts) {
    stitches.set(part.stitches, 16 * stitch);
    skin.positions.set(part.skin.positions, 3 * vertex);
    skin.normals.set(part.skin.normals, 3 * vertex);
    for (const [i, corner] of part.skin.indices.entries()) skin.indices[index + i] = corner + vertex;
    for (const [i, owner] of part.skin.stitch.entries()) skin.stitch[vertex + i] = owner + stitch;
    stitch += part.colors.length;
    vertex += part.skin.stitch.length;
    index += part.skin.indices.length;
  }
  const { low, high } = boxOf(parts);
  const center = scale(add(low, high), 0.5);
  let radius = 0;
  for (const point of pointsOf(parts)) radius = Math.max(radius, Math.hypot(...subtract(point, center)));
  // The yarn of the stitches stands out from the surface.
  return { stitches, colors: parts.flatMap((part) => part.colors), skin, center, radius: radius + 0.4 };
}

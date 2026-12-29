// Puts the pieces of a pattern together at the places that its seams name.
// The first piece of each seam starts at the surface of the second one and
// points away from it. The pose on the seam leans it from there. A piece with
// both ends sewn, such as a handle, follows a curve between its two places. A
// panel folds sharply at its seam, so that panels build a box. A place can name
// a side of the finished toy, and the module finds its stitch. The module does
// not simulate gravity or test for pieces that cross. It does not touch the DOM
// or Three.js, so its tests run in Node.

import { curveBetween } from "./curve.js";
import { isTurned, PANEL, pointOn, SAMPLES, shapePiece, smoothstep, stitchColors } from "./geometry.js";
import { NEEDS, sidesOf, towards } from "./notation.js";
import { add, cross, dot, rotate, scale, subtract, turnBetween, unit } from "./vector.js";

/**
 * @typedef {import("./notation.js").Pattern} Pattern
 * @typedef {import("./notation.js").Piece} Piece
 * @typedef {import("./notation.js").Place} Place
 * @typedef {import("./notation.js").Pose} Pose
 * @typedef {import("./notation.js").Seam} Seam
 * @typedef {import("./notation.js").Direction} Direction
 * @typedef {import("./notation.js").Facing} Facing
 * @typedef {import("./geometry.js").Model} Model
 * @typedef {import("./geometry.js").Shape} Shape
 * @typedef {import("./torus.js").Frame} Frame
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
 * @property {"edge" | "face"} [panel] Which part of a panel the place is on.
 *   A place on another piece does not set it.
 *
 * @typedef {object} Position Where a piece is in the toy. A pose bends a
 *   piece, so the direction depends on the point.
 * @property {(point: Vec3) => Vec3} move Maps a point of the piece.
 * @property {(point: Vec3, direction: Vec3) => Vec3} turn Maps a direction
 *   at a point of the piece.
 *
 * @typedef {object} Seat How the end of a piece sits on a surface. The
 *   vectors after the first three are directions of the toy.
 * @property {Spot} spot The end, in the coordinates of its piece.
 * @property {Vec3} long The long side of the end, in the same coordinates.
 * @property {Vec3} third The direction at right angles to the long side and
 *   to the axis of the piece, in the same coordinates.
 * @property {Vec3} origin The middle of the seam in the toy.
 * @property {Vec3} out Away from the surface.
 * @property {Vec3} points Where the pose leans the piece.
 * @property {Vec3} goalLong Where the long side lies.
 * @property {Vec3} goalThird
 * @property {number} ease How much the seam stretches the long side.
 * @property {number} most Half the width of the end.
 * @property {(way: Vec3) => number} extent How far the end extends from its
 *   middle in a direction of the toy.
 * @property {(side: Vec3) => number} drop How far the surface lies behind the
 *   plane of the seam at an offset from the middle of the seam.
 * @property {number} fade How far from the seam the piece takes the curves of
 *   the surface.
 *
 * @typedef {{ shape: Shape, spot: Spot, anchor: Position }} Ground A place
 *   on a piece that has its position.
 *
 * @typedef {{ low: Vec3, high: Vec3 }} Box
 *
 * @typedef {object} ToyProblem A line that the toy cannot follow, such as a
 *   seam that does not attach a piece or that names a side that the page
 *   cannot find. The front line is one when it contradicts the top line, or
 *   when it names a piece that no seam joins to the toy.
 * @property {number | null} seam The index into the seams of the pattern, or
 *   null for the front line.
 * @property {string} message
 *
 * @typedef {Model & { problems: ToyProblem[] }} Toy
 */

/** @type {Readonly<Record<Direction, Readonly<Vec3>>>} */
const DIRECTIONS = {
  up: [0, 1, 0], down: [0, -1, 0], front: [0, 0, 1], back: [0, 0, -1], left: [-1, 0, 0], right: [1, 0, 0],
};
/** How much longer than the distance between its two places a panel can be
 *  and still lie straight between them. A longer one is a strap, which
 *  bends. */
const SLACK = 1.2;
/** How much of its length an edge can differ from the edge of a panel that is
 *  sewn to it, so that sewing evens them out. A panel that differs more, such
 *  as a wide roof, keeps its overhang. */
const EASE = 0.1;
/** How many stitches more two long edges can differ. The counts of a written
 *  pattern can be a stitch or two off. */
const EXTRA = 2;
/** The least length of a long edge. Two more stitches change how a narrow
 *  panel looks, such as a strap. */
const LONG = 7;
/** The least cosine of the angle between the long sides of two ends that a
 *  panel joins without a twist. */
const ALIGNED = 0.9;
/** How far a flat piece, such as an eye, lies in front of the surface under
 *  it. The yarn of both takes that much room. */
const LIFT = 0.6;
/** Where the middle of each face of a panel is along its ring, in turns. */
const [RIGHT_SIDE, WRONG_SIDE] = [0.25, 0.75];
/** The space between two parts that no seam joins. */
const GAP = 2;
/** The least part of a direction that lies across an axis, before a turn
 *  around the axis can face something that way. It is the sine of 30
 *  degrees. */
const ACROSS = 0.5;
/** How far a panel can lead into the side of a round piece and still lie
 *  straight between two places. A line into a surface that bulges runs inside
 *  the piece. It is the sine of 3 degrees. */
const GRAZE = 0.05;
/** The greatest angle between a side and a stitch in the part of a round that
 *  faces it, in radians. It splits a round evenly between four sides. */
const SPREAD = Math.PI / 4;
/** The sine of the least angle between the top and the front, and between the
 *  bottom and the front. The slope of the spiral turns the stitches of a
 *  straight side by up to about 2 degrees. */
const APART = Math.sin(5 * Math.PI / 180);
/** How far a piece between two places stretches before it is too short for
 *  them. */
const STRETCH = 1.25;
/** The most that a piece in a bend takes of the radius of the bend. More of
 *  it folds the inner side. */
const INNER = 0.8;

/**
 * @param {Pattern} pattern
 * @returns {Toy | null} The toy with its front along z and its top along
 *   y, or null when no piece has a round. The parts that no seam joins to
 *   the toy lie beside it. A seam with a problem still joins its pieces, at
 *   a place that the page picks. The toy lists no problems while the pattern
 *   has problems of its own.
 */
export function assemble({ pieces, seams, top, front, frontLine, problems: unread }) {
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
  const curved = bridges();

  // The first pass finds which way the toy stands without the leans, whose
  // directions depend on it.
  const { places: still, via } = position(main, (v) => v, false);
  const [up, ahead] = [facing(top, still), facing(front, still)];
  const upright = stand(up, ahead);
  /** The first problem of each line of the pattern. The seams of all copies
   *  can share one line.
   *  @type {Map<number | null, ToyProblem>} */
  const problems = new Map();
  if (up && ahead && (onOneAxis(up, ahead) || Math.hypot(...cross(up, ahead)) < leastApart())) {
    // Every stitch in the middle of a panel faces the same way, so the advice
    // for a round piece does not help there. Both lines belong on the main
    // piece, so that every seam can name a side.
    const advice = pieceAt(/** @type {number} */ (main[0])).panel
      ? "Name both on the main piece, a middle row or a stitch in one line and row 1 in the other line."
      : "Name another place in one of them, such as a stitch of a middle round. For a flat circle, name round 1 as the top and a stitch as the front, or leave out the top line when no seam names a side.";
    report(null, `The top line and the front line name places that face the same way or opposite ways, so the page cannot tell the front. ${advice}`);
  }
  // The top line decides which pieces are the toy, so only the front line can
  // name a piece beside it.
  if (front && !main.includes(front.piece)) {
    const [loose, root] = [front.piece, /** @type {number} */ (main[0])].map(labelOf);
    report(null, `The front line has no effect, because no seam joins ${loose} to ${root}. Add that seam, or name a place on ${root}.`);
  }
  checkSides();
  /** @type {{ stitches: Float32Array, colors: string[], skin: Model["skin"] }[]} */
  const parts = [];
  /** @type {Box | null} */
  let whole = null;
  // The parts beside the toy stand in columns that are as tall as the toy.
  let x = 0;
  let y = 0;
  let next = 0;
  for (const group of groups) {
    const { places } = position(group, group === main ? upright : (v) => v, true);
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
  return { ...merge(parts), problems: [...problems.values()] };

  /** @param {number} i @returns {Piece} */
  function pieceAt(i) {
    return /** @type {Piece} */ (pieces[i]);
  }

  /** The name of a piece in a problem that is about one copy.
   *  @param {number} i @returns {string} */
  function labelOf(i) {
    const { name, copy, copies } = pieceAt(i);
    return copies > 1 ? `${name}.${copy}` : name;
  }

  /** @param {number} i @returns {Shape} */
  function shapeOf(i) {
    return /** @type {Shape} */ (shapes.get(pieceAt(i).name));
  }

  /** @param {Place} place @param {boolean} sewn
   *  @param {Position} [position] Where the piece is, for a place that names
   *    a side of the toy.
   *  @returns {Spot} */
  function spotOf(place, sewn, position) {
    return findSpot(pieceAt(place.piece), shapeOf(place.piece), place, sewn, position);
  }

  /** The sine of the angle that the top and the front need between them. Two
   *  lines that name a whole round and a stitch of one piece have a limit of
   *  their own. On a flat circle, both places face almost the same way.
   *  @returns {number} */
  function leastApart() {
    if (!top || !front || top.piece !== front.piece || !top.stitches === !front.stitches) return APART;
    // The small slope of a stitch still tells its side of the circle, so the
    // page can turn that side to the front. A stitch as the top instead turns
    // the whole round away from the front.
    if (!front.stitches) return ACROSS;
    // A whole round of a bent tube faces away from the hole, as a stitch does.
    return shapeOf(top.piece).torus === "bent" ? APART : 0;
  }

  /** Finds the end of the piece that a seam names first. A whole panel lies
   *  flat on the other place, unless that is an edge of a panel.
   *  @param {Seam} seam @param {Spot} on The other place. @returns {Spot} */
  function attachedEnd({ from, whole }, on) {
    return whole && on.panel !== "edge" ? wrongSide(shapeOf(from.piece)) : spotOf(from, true);
  }

  /** @param {number | null} seam Null for the front line.
   *  @param {string} message */
  function report(seam, message) {
    const line = seam === null ? frontLine : /** @type {Seam} */ (seams[seam]).line;
    // The parser leaves out most lines that it reports, and it keeps a round
    // with a wrong count. The corrected line can change which way a round
    // faces, so a seam that looks wrong now can be right.
    if (unread.length > 0) return;
    if (!problems.has(line)) problems.set(line, { seam, message });
  }

  /** Reports a problem that depends on which way the toy stands. The page
   *  picks a way when the front line has a problem, and the corrected line
   *  changes it. So a seam that looks wrong now can be right. When the front
   *  line names a piece beside the toy, the toy still stands on the top line.
   *  A problem then remains unless it is about a side that needs the front, or
   *  followsFront() finds that the front can change it.
   *  @param {number} seam @param {string} message
   *  @param {number} piece The piece whose position leads to the problem.
   *  @param {Direction} [toward] The side of that piece that the problem is
   *    about. */
  function reportStanding(seam, message, piece, toward) {
    const known = !ahead && !(toward && needsFront(toward)) && !followsFront(piece);
    if (known || !problems.has(frontLine)) report(seam, message);
  }

  /** Whether the front line can change what is up or down on a piece, or how
   *  far apart its two places are. It can when a seam between the piece and
   *  the main piece names a side that needs the front, or leans a piece that
   *  way. A whole panel on a level surface also turns its row 1 to the front.
   *  That turn keeps up and down as they are for all that the panel carries.
   *  So it counts only when a piece between two places is on the panel,
   *  because the turn can move one of the places away from the other. A panel
   *  that is itself between two places follows its curve and does not turn
   *  that way, so its own seams do not count. They do not count either when
   *  the panel is too short and hangs by one end. The front can turn it then,
   *  but it has a problem of its own. A panel on a wall does not turn that
   *  way, but it counts here.
   *  @param {number} piece @returns {boolean} */
  function followsFront(piece) {
    const chain = new Set([piece]);
    let spans = false;
    // The loop also visits the pieces that it adds. It visits a piece between
    // two places before the pieces that hold it.
    for (const i of chain) {
      spans ||= curved.has(i);
      const step = via.get(i);
      for (const index of step ? curved.get(i) ?? [step.seam] : []) {
        const seam = /** @type {Seam} */ (seams[index]);
        if ((spans && seam.whole && !curved.has(i)) || sidesOf(seam).some(needsFront) || seam.pose.some(({ toward }) => toward !== "turn" && needsFront(toward))) return true;
        chain.add(seam.from.piece).add(seam.to.piece);
      }
    }
    return false;
  }

  /** Reports each seam that names a side that the top line and the front
   *  line do not tell. A front line on a piece beside the toy has a problem
   *  of its own, so it does not count here. */
  function checkSides() {
    const lines = { top, front };
    const root = pieceAt(/** @type {number} */ (main[0])).name;
    for (const [i, seam] of seams.entries()) {
      if (sidesOf(seam).length === 0) continue;
      const base = pieceAt(seam.to.piece);
      if (base.rounds.length > 0 && !main.includes(seam.to.piece)) {
        report(i, `The page cannot tell the sides of ${base.name}, because no seam joins it to ${root}.`);
      }
      // The toy must stand before the page knows its sides, so the seams that
      // lead to the top and the front cannot name one.
      for (const [side, place] of Object.entries(lines)) {
        for (let step = via.get(place?.piece ?? -1); step; step = via.get(step.under)) {
          if (step.seam !== i) continue;
          report(i, `The ${side} line needs this seam to find its place, so the seam cannot name a side. Name a place on ${root} in the ${side} line.`);
        }
      }
    }
  }

  /** Reports a seam that does not attach a piece.
   *  @param {number} index */
  function reportIdle(index) {
    const { from, to } = /** @type {Seam} */ (seams[index]);
    const [added, base] = [from, to].map(({ piece }) => labelOf(piece));
    report(index, `Other seams already join ${added} to ${base}, so this seam does not attach either of them. Remove the seam that you do not need.`);
  }

  /** Reports a place whose round does not face the side that it names.
   *  @param {number} seam @param {Place} place @param {Position} position */
  function checkFacing(seam, { piece, rounds: [first, last], stitches }, position) {
    if (!stitches || Array.isArray(stitches)) return;
    const { name, rounds, panel } = pieceAt(piece);
    const { toward, offset } = stitches;
    const middle = (rounds.findIndex(({ number }) => number === first) + rounds.findIndex(({ number }) => number === last) + 1) / 2;
    /** How far the axis of the piece points to a side, from its last round to
     *  its first one.
     *  @param {Direction} side */
    const along = (side) => lookFrom(shapeOf(piece), middle, side, position)[1];
    if (Math.sqrt(1 - Math.min(1, along(toward) ** 2)) >= ACROSS) {
      if (panel && offset !== 0 && onEdge(panelSide(shapeOf(piece), middle, toward, position))) {
        reportStanding(seam, `${name} has only an edge on that side, so two places do not fit beside each other there. Name other rounds for each place, such as "${name} 1:${toward}, ${rounds.length}:${toward}".`, piece, toward);
      }
      return;
    }
    const end = along(toward) > 0 ? 1 : rounds.at(-1)?.number;
    const other = /** @type {const} */ (["left", "front", "up"])
      .reduce((best, side) => Math.abs(along(side)) < Math.abs(along(best)) - 0.01 ? side : best);
    // A ring does not have an end.
    const instead = shapeOf(piece).torus ? "Name" : `Name the end "${name} ${end}" or`;
    reportStanding(seam, `Round ${first} of ${name} faces sideways, so none of its stitches faces ${towards(toward)}. ${instead} another side, such as "${name} ${first}:${other}".`, piece, toward);
  }

  /** Finds the turn that a seam adds so that a place on the new piece faces
   *  its side.
   *  @param {number} index The index of the seam.
   *  @param {(turn: number) => Position} attached The position of the new
   *    piece after a turn in degrees.
   *  @param {Spot} [end] The end of the piece that the seam attaches.
   *  @returns {number} In degrees, or 0 when no turn helps. */
  function aimed(index, attached, end = spotOf(/** @type {Seam} */ (seams[index]).from, true)) {
    const { aim, from, to, whole } = /** @type {Seam} */ (seams[index]);
    if (!aim) return 0;
    const shape = shapeOf(aim.place.piece);
    const spot = spotOf(aim.place, false);
    // The rounds near the ends face up or down more than sideways, so only
    // the part across the axis of the piece tells where a stitch lies.
    const out = spot.whole || spot.panel ? spot.out : outward(shape, spot.ring, spot.turn);
    const inward = scale(end.out, -1);
    const goal = DIRECTIONS[aim.toward];
    let degrees = 0;
    // The turn can change how a wide piece bends into its lean, so each pass
    // corrects the one before it.
    for (let pass = 0; pass < 3; pass++) {
      const { turn } = attached(degrees);
      const axis = turn(spot.at, inward);
      const [now, then] = [turn(spot.at, out), /** @type {Vec3} */ ([...goal])].map((v) => subtract(v, scale(axis, dot(v, axis))));
      if (!now || !then) return 0;
      const { name, rounds } = pieceAt(from.piece);
      if (Math.hypot(...now) < ACROSS) {
        // Stitch 1 of a bent tube faces along the axis of the ring, and a whole
        // round faces away from the hole.
        const across = shape.torus === "bent" && Math.abs(out[2]) < 0.7;
        const stitch = across ? 1 : Math.ceil(rounds.length / 2);
        const other = across || spot.whole ? `${name} ${stitch}:1` : `${name} 1`;
        // A side of the toy tells whether a whole panel lies on a face of
        // another panel or stands on its edge, and so which way it turns.
        const sided = whole && pieceAt(to.piece).panel && to.stitches && !Array.isArray(to.stitches);
        const message = `${name} turns around the place after "turn", so the place cannot face ${towards(aim.toward)}. Name another place, such as "${other}".`;
        if (sided) reportStanding(index, message, from.piece);
        else report(index, message);
        return 0;
      }
      if (Math.hypot(...then) < ACROSS) {
        reportStanding(index, `${name} turns around an axis that points to that side or away from it, so no turn makes a place on it face ${towards(aim.toward)}. Name another side.`, from.piece);
        return 0;
      }
      // A turn of a pose is clockwise.
      degrees -= (Math.atan2(dot(cross(now, then), axis), dot(now, then)) * 180) / Math.PI;
    }
    return degrees;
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

  /** Finds the pieces that hang between two places of their group. The end of
   *  a piece can also carry another one, as a neck carries a head. So both
   *  places need a way to the first piece of the group that does not pass the
   *  piece between them. Such a way follows each piece to the one that its
   *  own seam attaches it to. A piece without a seam of its own hangs on the
   *  first seam that names it.
   *  @returns {Map<number, [first: number, second: number]>} The seams of
   *    each piece. */
  function bridges() {
    const found = doublySewn({ pieces, seams });
    /** The pieces that each piece carries.
     *  @type {Map<number, number[]>} */
    const carried = new Map();
    if (found.size > 0) {
      const sewn = new Set(seams.map(({ from }) => from.piece));
      for (const { from, to } of seams) {
        carried.set(to.piece, [...(carried.get(to.piece) ?? []), from.piece]);
        if (sewn.has(to.piece)) continue;
        sewn.add(to.piece);
        carried.set(from.piece, [...(carried.get(from.piece) ?? []), to.piece]);
      }
    }
    for (const [piece, ends] of found) {
      const root = groups.find((group) => group.includes(piece))?.[0] ?? piece;
      const held = new Set([root]);
      if (root !== piece) {
        // The loop also visits the pieces that it adds.
        for (const under of held) {
          for (const i of carried.get(under) ?? []) if (i !== piece) held.add(i);
        }
      }
      if (root === piece || !ends.every((i) => held.has(/** @type {Seam} */ (seams[i]).to.piece))) found.delete(piece);
    }
    return found;
  }

  /** Places the first piece of a group and then the others. Each step takes
   *  the first seam of the pattern that joins a new piece to the placed ones,
   *  so other seams of that piece do not move it. A piece between two places
   *  waits until both of them have their position. The page reports each seam
   *  that these steps do not take.
   *  @param {number[]} group @param {(v: Vec3) => Vec3} start
   *  @param {boolean} standing Whether the start gives the toy its sides.
   *    Before that, the pieces do not lean or curve, and a place that names
   *    a side is at stitch 1.
   *  @returns {{ places: Map<number, Position>, via: Map<number, { seam: number, under: number }> }}
   *    The seam that places each piece, and the piece under it. */
  function position(group, start, standing) {
    /** @type {Map<number, Position>} */
    const places = new Map();
    /** @type {Map<number, { seam: number, under: number }>} */
    const via = new Map();
    /** The seams that attach a piece. A seam that attaches one in another way
     *  must be here, too, because the page reports every other seam.
     *  @type {Set<number>} */
    const used = new Set();
    for (const i of group.slice(0, 1)) places.set(i, { move: start, turn: (_, v) => start(v) });
    for (;;) {
      const joins = (/** @type {Seam} */ { from, to }) => places.has(from.piece) !== places.has(to.piece)
        && pieceAt(from.piece).rounds.length > 0 && pieceAt(to.piece).rounds.length > 0;
      /** The two seams of a piece whose first seam has this index, when both
       *  of its places have their position.
       *  @param {number} i */
      const spanned = (i) => {
        const ends = curved.get(seams[i]?.from.piece ?? -1);
        return ends?.[0] === i && ends.every((end) => places.has(seams[end]?.to.piece ?? -1)) ? ends : undefined;
      };
      let index = seams.findIndex((seam, i) => {
        const { from, to } = seam;
        return joins(seam) && (!curved.has(places.has(to.piece) ? from.piece : to.piece) || spanned(i));
      });
      // Two such pieces can wait for each other, so the first one takes only
      // its first seam.
      if (index < 0) index = seams.findIndex(joins);
      const seam = seams[index];
      if (!seam) break;
      const { from, to, pose, aim } = seam;
      const [here, there] = places.has(to.piece) ? [to, from] : [from, to];
      const anchor = /** @type {Position} */ (places.get(here.piece));
      const target = spotOf(to, false, standing && here === to ? anchor : undefined);
      const end = here === from && !seam.whole ? spotOf(from, true, standing ? anchor : undefined) : attachedEnd(seam, target);
      const ground = { shape: shapeOf(here.piece), spot: here === to ? target : end, anchor };
      const added = { shape: shapeOf(there.piece), spot: here === to ? end : target };
      if (standing && there.stitches && !Array.isArray(there.stitches)) {
        const { name } = pieceAt(there.piece);
        report(index, `The sides of ${name} depend on this seam, so name its stitch by number and turn it, such as "sew ${name} ${there.rounds[0]}:1 to ${pieceAt(here.piece).name} turn ${name} 1 front".`);
      }
      if (standing) checkFacing(index, here, anchor);
      if (standing && aim && there !== from) {
        const [name, base] = [pieceAt(there.piece).name, pieceAt(here.piece).name];
        report(index, `This seam puts ${name} in its place, so it cannot turn ${base}. Name ${name} first, as in "sew ${name} to ${base}".`);
      }
      via.set(there.piece, { seam: index, under: here.piece });
      const ends = standing ? spanned(index) : undefined;
      for (const i of ends ?? [index]) used.add(i);
      const curve = ends && between(ends, places);
      if (curve) {
        places.set(there.piece, curve);
        continue;
      }
      const turn = standing && there === from
        ? aimed(index, (degrees) => attach(ground, added, [...pose.filter(({ toward }) => toward !== "turn"), { toward: "turn", degrees }]), end)
        : 0;
      places.set(there.piece, attach(ground, added,
        [...(standing ? pose : pose.filter(({ toward }) => toward === "turn")), { toward: "turn", degrees: turn }]));
    }
    if (standing) {
      const placing = new Set([...via.values()].map(({ seam }) => seam));
      for (const [i, seam] of seams.entries()) {
        const at = places.get(seam.to.piece);
        if (!at || placing.has(i)) continue;
        // The second seam of a piece between two places can name a wrong side.
        if (used.has(i)) checkFacing(i, seam.to, at);
        else reportIdle(i);
      }
    }
    return { places, via };
  }

  /** Bends a piece between the places of two seams.
   *  @param {[first: number, second: number]} ends The indexes of the seams.
   *  @param {Map<number, Position>} places
   *  @returns {Position | null} Null when the piece is too short, so that
   *    only its first seam attaches it. A panel without slack, such as a lid,
   *    leads straight to its second place, unless that way leads through the
   *    fabric at one of the places. */
  function between(ends, places) {
    const [first, second] = /** @type {[Seam, Seam]} */ (ends.map((i) => seams[i]));
    const { name, rounds, panel } = pieceAt(first.from.piece);
    const shape = shapeOf(first.from.piece);
    /** @param {Place} place @returns {Ground} */
    const under = (place) => {
      const anchor = /** @type {Position} */ (places.get(place.piece));
      return { shape: shapeOf(place.piece), spot: spotOf(place, false, anchor), anchor };
    };
    /** How far the straight way can lead into the surface at a place. The
     *  fabric of a panel and the end of a piece do not bulge as the side of a
     *  round piece does, so the way can lean toward them.
     *  @param {Place} place */
    const steepest = (place) => pieceAt(place.piece).panel || under(place).spot.whole ? ACROSS : GRAZE;
    /** @param {number} [aiming] The index of the seam whose own turns do not
     *    count, because they add to its aim. */
    const bend = (aiming) => {
      const [here, there] = /** @type {[Pose[], Pose[]]} */ (ends.map((i) => {
        const { pose } = /** @type {Seam} */ (seams[i]);
        return i === aiming ? pose.filter(({ toward }) => toward !== "turn") : pose;
      }));
      const start = seat(under(first.to), spotOf(first.from, true), here, true);
      const end = seat(under(second.to), spotOf(second.from, true), there, true);
      const across = subtract(end.origin, start.origin);
      const lead = unit(across);
      const stretch = Math.hypot(...across) / Math.abs(end.spot.at[1] - start.spot.at[1]);
      if (!panel || stretch < 1 / SLACK || Math.abs(dot(start.goalLong, end.goalLong)) < ALIGNED ||
        dot(lead, start.out) < -steepest(first.to) || dot(lead, end.out) > steepest(second.to)) return bridge(start, end, isFlat(shape));
      return {
        stretch,
        /** @param {number} degrees @returns {Position} */
        spun: (degrees) => attach(under(first.to), { shape, spot: start.spot }, [...here, { toward: "turn", degrees }], { toward: lead, stretch }),
      };
    };
    const { stretch, spun } = bend();
    if (stretch > STRETCH) {
      const over = pieceAt(second.to.piece).name;
      reportStanding(ends[1], `${name} is too short to reach from its first place to this place on ${over}. It has ${rounds.length} rounds and needs about ${Math.ceil(rounds.length * stretch)}.`, first.from.piece);
      return null;
    }
    if (first.aim && second.aim && JSON.stringify(first.aim) !== JSON.stringify(second.aim)) {
      report(ends[1], `Another seam already turns ${name} to a side, so the turn to a side in this seam has no effect. Remove one of the two turns.`);
    }
    // Clockwise at one end is counterclockwise at the other one.
    const [index, sign] = first.aim || !second.aim ? [ends[0], 1] : [ends[1], -1];
    const still = seams[index]?.aim ? bend(index).spun : spun;
    return spun(sign * aimed(index, (degrees) => still(sign * degrees)));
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

/** Finds the pieces that seams attach by both ends, such as the handle of a
 *  mug. The first seam of such a piece attaches one end, and a later seam
 *  attaches the other end.
 *  @param {Pick<Pattern, "pieces" | "seams">} pattern
 *  @returns {Map<number, [first: number, second: number]>} The indexes of the
 *    two seams of each piece. */
export function doublySewn({ pieces, seams }) {
  /** @type {Map<number, number>} */
  const firsts = new Map();
  /** @type {Map<number, [number, number]>} */
  const found = new Map();
  for (const [i, { from, to }] of seams.entries()) {
    const { piece } = from;
    if (found.has(piece) || !pieces[to.piece]?.rounds.length) continue;
    const first = seams[firsts.get(piece) ?? -1];
    if (!first) firsts.set(piece, i);
    else if (endOf(first.from) * endOf(from) < 0) found.set(piece, [seams.indexOf(first), i]);
  }
  return found;

  /** @param {Place} place @returns {number} 1 for round 1 of a piece, -1 for
   *    its last round, and 0 for another place or for a ring. */
  function endOf({ piece, rounds: [first, last], stitches }) {
    const count = pieces[piece]?.rounds.length ?? 0;
    if (stitches || count < 2 || pieces[piece]?.torus) return 0;
    return last === count ? -1 : Number(last === 1 && first === 1);
  }
}

/** Whether the page needs the front line to find a side of the toy.
 *  @param {Direction} side */
function needsFront(side) {
  return NEEDS[side].includes("front");
}

/** Whether two unit vectors have the same direction or opposite ones.
 *  @param {Vec3} a @param {Vec3} b */
function onOneAxis(a, b) {
  return Math.hypot(...cross(a, b)) <= 1e-3;
}

/** Turns the toy so that its top faces up and its front faces the front.
 *  When the two are not at right angles, the top wins. A front without a top
 *  keeps the y axis as high as it can.
 *  @param {Vec3 | null} top @param {Vec3 | null} front
 *  @returns {(v: Vec3) => Vec3} */
function stand(top, front) {
  if (top && front && !onOneAxis(top, front)) {
    const right = unit(cross(top, front));
    const ahead = cross(right, top);
    return (v) => [dot(v, right), dot(v, top), dot(v, ahead)];
  }
  if (front && !top && !onOneAxis([0, 1, 0], front)) {
    const right = unit(cross([0, 1, 0], front));
    const up = cross(front, right);
    return (v) => [dot(v, right), dot(v, up), dot(v, front)];
  }
  const { axis, angle } = top ? turnBetween(top, [0, 1, 0]) : turnBetween(front ?? [0, 0, 1], [0, 0, 1]);
  return (v) => rotate(v, axis, angle);
}

/** Finds a place on the surface of a piece.
 *  @param {Piece} piece @param {Shape} shape @param {Place} place
 *  @param {boolean} sewn Whether a seam sews this place down. In a piece of
 *    one round, such a place is on the back, and every other whole round is
 *    on the front.
 *  @param {Position} [position] Where the piece is in the toy. Without it, a
 *    place that names a side is at stitch 1. On a panel, it is in the middle
 *    of the right side.
 *  @returns {Spot} */
function findSpot({ rounds, panel }, shape, place, sewn, position) {
  const [from, to] = place.rounds.map((number) => rounds.findIndex((round) => round.number === number));
  const first = from ?? 0;
  const last = to ?? 0;
  const { sections, offsets, rings, torus } = shape;
  if (!place.stitches && torus === "folded") {
    // The rounds lie around the hole, so a whole round stands for the side of
    // the ring that holds it. The widest rounds lie on the outside wherever
    // they are in the piece, so only the height of a round tells its side.
    const heights = rings.map(({ y }) => y);
    const middle = (Math.min(...heights) + Math.max(...heights)) / 2;
    const facing = surfaceAt(shape, (first + last + 1) / 2, 0)[1] > middle - 0.01 ? 1 : -1;
    const ring = rings.reduce((best, { y }, i) => facing * y > facing * (rings[best]?.y ?? 0) ? i : best, 0);
    const { y = 0, width = 0, depth = 0 } = rings[ring] ?? {};
    return {
      at: [0, y, 0], out: [0, facing, 0], along: [1, 0, 0], later: [0, 0, -facing],
      whole: true, ring, turn: 0, length: width, height: depth, wide: true,
    };
  }
  const inside = first !== last || (first > 0 && last < rounds.length - 1);
  if (!place.stitches && !torus && !(panel && inside)) {
    const end = last === rounds.length - 1 && (rounds.length > 1 || sewn);
    const ring = end ? rounds.length : first === 0 ? 0 : (first + last + 1) / 2;
    const facing = end || ring > rounds.length / 2 ? -1 : 1;
    const { width = 0, depth = 0 } = rings[Math.round(ring)] ?? {};
    return {
      at: [0, surfaceAt(shape, ring, 0)[1], 0], out: [0, facing, 0], along: [1, 0, 0], later: [0, 0, -facing],
      whole: true, ring, turn: 0, length: width, height: depth, wide: true, ...(panel ? { panel: "edge" } : {}),
    };
  }
  const { count: made, number } = /** @type {Piece["rounds"][number]} */ (rounds[first]);
  // The ring of a panel runs along both of its faces.
  const count = panel ? 2 * made : made;
  const ring = (first + last + 1) / 2;
  const start = offsets[first + 1] ?? 0;
  let span = 1;
  let turn = panel ? RIGHT_SIDE : start + 0.5 / count;
  // Which side of a panel the place is on.
  let panelTurn = turn;
  if (!place.stitches) {
    if (panel) span = made;
    // A whole round of a bent tube stands for its stitch on the outer side of
    // the ring.
    else turn = 0.25;
  } else if (Array.isArray(place.stitches)) {
    const [from, to] = place.stitches;
    const [a, b] = panel && isTurned(number) ? [made + 1 - to, made + 1 - from] : [from, to];
    span = ((b - a + count) % count) + 1;
    turn = start + (a - 1 + span / 2) / count;
  } else {
    span = place.stitches.width;
    if (position) turn = turnToward(shape, ring, place.stitches, count, position, panel);
    if (position && panel) panelTurn = panelSide(shape, ring, place.stitches.toward, position);
  }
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
  if (panel) {
    // The outline bends into the edges, but the fabric of a panel is flat.
    const flat = panelOut(panelTurn);
    const edge = onEdge(panelTurn);
    return {
      at: surfaceAt(shape, ring, turn), out: flat, along: cross([0, -1, 0], flat), later: [0, -1, 0],
      whole: false, ring, turn, length: edge ? 2 * PANEL : span, height, wide: !edge && span >= last - first + 1,
      panel: edge ? "edge" : "face",
    };
  }
  return {
    at: surfaceAt(shape, ring, turn), out, along, later: cross(out, along),
    whole: false, ring, turn, length: ((sections[first + 1]?.length ?? 0) * span) / count, height,
    // The long side of a bent tube follows the ring.
    wide: place.stitches !== null && span >= last - first + 1,
  };
}

/** Finds the wrong side of a whole panel, which the fabric under it hides.
 *  @param {Shape} shape @returns {Spot} */
function wrongSide(shape) {
  const { rings } = shape;
  const ring = (rings.length - 1) / 2;
  return {
    at: surfaceAt(shape, ring, WRONG_SIDE), out: panelOut(WRONG_SIDE), along: [-1, 0, 0], later: [0, -1, 0],
    whole: true, ring, turn: WRONG_SIDE, length: Math.max(...rings.map(({ width }) => width)),
    height: Math.abs(rings.at(-1)?.y ?? 0), wide: true, panel: "face",
  };
}

/** Finds which side of a panel faces a side of the toy.
 *  @param {Shape} shape @param {number} ring @param {Direction} toward
 *  @param {Position} position
 *  @returns {number} The middle of the side along the ring, in turns. The
 *    edges are at 0 and 0.5, and the faces are between them. */
function panelSide(shape, ring, toward, position) {
  const [x, , z] = lookFrom(shape, ring, toward, position);
  if (Math.abs(x) > Math.abs(z)) return x > 0 ? 0 : 0.5;
  return z < 0 ? RIGHT_SIDE : WRONG_SIDE;
}

/** @param {number} side A side of a panel, as panelSide returns it. */
function onEdge(side) {
  return side === 0 || side === 0.5;
}

/** @param {number} side A side of a panel, as panelSide returns it.
 *  @returns {Vec3} The direction away from it. */
function panelOut(side) {
  if (onEdge(side)) return [side === 0 ? 1 : -1, 0, 0];
  return [0, 0, side === RIGHT_SIDE ? -1 : 1];
}

/** Finds the ring of an index that can pass the ends of a piece. A closed tube
 *  continues at its other end.
 *  @param {Shape} shape @param {number} ring */
function holdRing({ sections, torus }, ring) {
  const last = sections.length - 1;
  return torus ? ring - last * Math.floor(ring / last) : Math.min(last, Math.max(0, ring));
}

/** The middle of a ring and the directions of its piece there. The y axis
 *  leads to earlier rounds, and the other two lie in the plane of the ring.
 *  @param {Shape} shape @param {number} ring @returns {Frame} */
function frameAt(shape, ring) {
  const held = holdRing(shape, ring);
  const low = shape.sections[Math.floor(held)]?.frame;
  const high = shape.sections[Math.ceil(held)]?.frame;
  if (!low || !high) return { at: [0, surfaceAt(shape, ring, 0)[1], 0], x: [1, 0, 0], y: [0, 1, 0], z: [0, 0, 1] };
  /** @param {(frame: Frame) => Vec3} pick */
  const mix = (pick) => add(scale(pick(low), Math.ceil(held) - held), scale(pick(high), held - Math.floor(held)));
  if (low === high) return low;
  return { at: mix(({ at }) => at), x: unit(mix(({ x }) => x)), y: unit(mix(({ y }) => y)), z: unit(mix(({ z }) => z)) };
}

/** @param {Shape} shape @param {number} ring @param {number} turn
 *  @returns {Vec3} */
function surfaceAt(shape, ring, turn) {
  const { sections } = shape;
  const held = holdRing(shape, ring);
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

/** The direction from a stitch to later ones, across the axis of the piece.
 *  A step of one sample on both sides makes it change evenly along the ring.
 *  @param {Shape} shape @param {number} ring @param {number} turn
 *  @returns {Vec3} */
function onward(shape, ring, turn) {
  return subtract(surfaceAt(shape, ring, turn + 1 / SAMPLES), surfaceAt(shape, ring, turn - 1 / SAMPLES));
}

/** The direction in which a stitch lies from the axis of the piece.
 *  @param {Shape} shape @param {number} ring @param {number} turn
 *  @returns {Vec3} A unit vector at a right angle to the axis. */
function outward(shape, ring, turn) {
  return unit(cross(onward(shape, ring, turn), frameAt(shape, ring).y));
}

/** Finds a direction of the toy as a ring of a piece sees it.
 *  @param {Shape} shape @param {number} ring @param {Direction} toward
 *  @param {Position} position @returns {Vec3} In the directions of the frame
 *    of the ring. */
function lookFrom(shape, ring, toward, { turn }) {
  const { at, x, y, z } = frameAt(shape, ring);
  const goal = /** @type {Vec3} */ ([...DIRECTIONS[toward]]);
  return [dot(turn(at, x), goal), dot(turn(at, y), goal), dot(turn(at, z), goal)];
}

/** Finds the middle of the part of a ring that faces a side of the toy. The
 *  place can lie between two stitches, so that the left side and the right
 *  side mirror each other.
 *  @param {Shape} shape @param {number} ring @param {Facing} facing
 *  @param {number} count The stitches that the offset counts.
 *  @param {Position} position
 *  @param {boolean} panel
 *  @returns {number} How far along the ring, in turns. */
function turnToward(shape, ring, { toward, offset }, count, position, panel) {
  const [x, , z] = lookFrom(shape, ring, toward, position);
  const frame = frameAt(shape, ring);
  // Every stitch of a flat side faces almost the same way, so a small tilt of
  // the toy moves the stitch that faces the side best by several stitches. The
  // two ends of the flat side curve away, so a tilt barely moves them.
  const [one, two] = [placeAt(-SPREAD), placeAt(SPREAD)];
  const turn = panel ? panelSide(shape, ring, toward, position) : one + (two - one - Math.round(two - one)) / 2;
  if (offset === 0) return turn;
  // A negative offset leads to the left, up, or to the front.
  const later = position.turn(surfaceAt(shape, ring, turn), onward(shape, ring, turn));
  const [right, up, front] = later;
  const most = Math.max(...later.map(Math.abs));
  const back = Math.abs(right) === most ? right : Math.abs(up) === most ? -up : -front;
  return turn + (Math.sign(back) * offset) / count;

  /** Finds the place that faces a direction near the side.
   *  @param {number} tilt The angle between the direction and the side. */
  function placeAt(tilt) {
    const [ahead, , aside] = rotate([x, 0, z], [0, 1, 0], tilt);
    const goal = add(scale(frame.x, ahead), scale(frame.z, aside));
    // The place on a circle is less than a quarter turn from the one on any
    // other outline. Later stitches lie further toward the direction only
    // before the place.
    const guess = Math.atan2(-aside, ahead) / (2 * Math.PI);
    let low = guess - 0.25;
    let high = guess + 0.25;
    for (let i = 0; i < 30; i++) {
      const middle = (low + high) / 2;
      if (dot(onward(shape, ring, middle), goal) > 0) low = middle;
      else high = middle;
    }
    return (low + high) / 2;
  }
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

/** Finds how a panel that lies flat turns on its surface. Its last row is
 *  then above its row 1. On a level surface, its row 1 is at the front.
 *  @param {Vec3} out Away from the surface.
 *  @returns {Vec3} Where the row of stitches runs. */
function uprightOn(out) {
  /** @param {Vec3} way */
  const across = (way) => subtract(way, scale(out, dot(way, out)));
  const up = across([0, 1, 0]);
  return cross(out, unit(Math.hypot(...up) > ACROSS ? up : across([0, 0, -1])));
}

/** Whether a piece bends more easily to its flat sides than to its edges.
 *  @param {Shape} shape */
function isFlat({ rings }) {
  const { width = 0, depth = 0 } = rings[Math.floor(rings.length / 2)] ?? {};
  return width > 1.5 * depth;
}

/**
 * Puts the end of a piece on a surface. The edge of the end follows the
 * surface under it.
 * @param {Ground} ground
 * @param {Spot} spot The end of the piece.
 * @param {Pose[]} pose
 * @param {boolean} [level] Whether the pose starts from the direction in which
 *   the place lies from the axis of the ground, not from the direction away
 *   from the surface. A wall that slopes outward then does not lead the piece
 *   down. The more the surface faces up, the less this changes the start.
 * @param {Vec3} [goto] Where the piece points in place of the leans.
 * @returns {Seat}
 */
function seat({ shape: ground, spot: on, anchor }, spot, pose, level = false, goto) {
  const origin = anchor.move(on.at);
  // The position of a piece builds on the one under it. Without unit vectors
  // at right angles here, the rounding error grows with each piece of a chain.
  const out = unit(anchor.turn(on.at, on.out));
  const beside = anchor.turn(on.at, on.along);
  const along = unit(subtract(beside, scale(out, dot(beside, out))));
  const later = cross(out, along);

  // The long side of the end lies along the long side of the place.
  const goal = on.wide ? along : later;
  const long = spot.whole ? spot.along : spot.wide ? scale(spot.along, -1) : spot.later;
  const third = cross(long, scale(spot.out, -1));
  const degrees = pose.reduce((sum, { toward, degrees }) => toward === "turn" ? sum + degrees : sum, 0);
  let points = out;
  if (level && !on.whole) {
    const up = Math.max(0, out[1]);
    points = unit(add(scale(unit(anchor.turn(on.at, outward(ground, on.ring, on.turn))), 1 - up), scale(out, up)));
  }
  for (const { toward, degrees } of pose) {
    if (toward === "turn") continue;
    const [dx, dy, dz] = DIRECTIONS[toward];
    const { axis, angle } = turnBetween(points, [dx, dy, dz]);
    points = unit(rotate(points, axis, Math.min(angle, (degrees * Math.PI) / 180)));
  }
  if (goto) points = goto;
  // Clockwise, seen from outside.
  const spin = (-degrees * Math.PI) / 180;
  let start = goal;
  if (spot.panel === "face" && spot.whole) start = uprightOn(out);
  else if (spot.panel === "edge") {
    // The wrong side of a panel that folds is inside the fold.
    const right = scale(cross(goal, out), -third[2]);
    if (dot(right, points) > 1e-3) start = scale(goal, -1);
  }
  const goalLong = rotate(start, out, spin);
  const goalThird = cross(goalLong, out);
  const [halfLong, halfThird] = spot.wide
    ? [spot.length / 2, spot.height / 2]
    : [spot.height / 2, spot.length / 2];
  /** @param {Vec3} way */
  const extent = (way) => Math.max(0.5, Math.hypot(halfLong * dot(way, goalLong), halfThird * dot(way, goalThird)));

  const bends = {
    along: on.panel ? 0 : curvature(ground, on, "along", extent(along)),
    later: on.panel ? 0 : curvature(ground, on, "later", extent(later)),
  };
  const most = Math.max(halfLong, halfThird, 0.5);
  /** @param {Vec3} side */
  const drop = (side) => {
    const depth = (bends.along * dot(side, along) ** 2 + bends.later * dot(side, later) ** 2) / 2;
    return Math.min(most, Math.max(-most, depth));
  };
  const deepest = Math.max(
    Math.abs(drop(scale(goalLong, halfLong))),
    Math.abs(drop(scale(goalThird, halfThird))),
  );

  let ease = 1;
  if (spot.panel === "edge" && on.panel === "edge") {
    // The seam of the panel under this one can change the length of its edge.
    const half = scale(on.wide ? on.along : on.later, (on.wide ? on.length : on.height) / 2);
    const edge = Math.hypot(...subtract(anchor.move(add(on.at, half)), anchor.move(subtract(on.at, half))));
    const room = EASE * edge + (Math.min(edge, spot.length) >= LONG ? EXTRA : 0);
    if (Math.abs(edge - spot.length) <= room) ease = edge / spot.length;
  }
  return { spot, long, third, origin, out, points, goalLong, goalThird, ease, most, extent, drop, fade: 4 * deepest + 1 };
}

/**
 * Joins a piece to one that has its position. A leaning piece bends out of
 * its seam, as a limb does when its end is sewn down. A panel folds along its
 * seam.
 * @param {Ground} ground
 * @param {{ shape: Shape, spot: Spot }} added
 * @param {Pose[]} pose
 * @param {{ toward: Vec3, stretch: number }} [lead] Where the piece points in
 *   place of the leans, and how much longer it becomes.
 * @returns {Position}
 */
function attach(ground, { shape, spot }, pose, lead) {
  const { long, third, origin, out, points, goalLong, goalThird, ease, most, extent, drop, fade } = seat(ground, spot, pose, false, lead?.toward);
  const inward = scale(spot.out, -1);

  // How far the piece reaches from its seam, and how flat it is.
  const reach = shape.sections.reduce((far, { y }) => Math.max(far, (y - spot.at[1]) * inward[1]), 0);
  // A folded ring rests on its lower side, because it has no edge to sew down.
  const lift = spot.whole && spot.panel !== "edge" ? LIFT * (shape.torus ? 1 : 1 - smoothstep(0.1, 0.35, reach / (2 * most))) : 0;

  const { axis, angle } = turnBetween(out, points);
  const toward = cross(axis, out);
  // A bend that is tighter than the piece is thick folds its inner side. A
  // ring leans without a bend.
  const bend = spot.whole && !spot.panel && !shape.torus ? Math.min(1.2 * Math.max(extent(toward), 1) * angle, 0.6 * reach) : 0;

  /** Splits a point into its distance from the seam and its offset
   *  across it.
   *  @param {Vec3} point
   *  @returns {{ far: number, side: Vec3, depth: number }} The depth is how far
   *    the edge of a panel follows the surface under it. */
  const locate = (point) => {
    const from = subtract(point, spot.at);
    const side = add(scale(goalLong, ease * dot(from, long)), scale(goalThird, dot(from, third)));
    const far = dot(from, inward) * (lead?.stretch ?? 1);
    const left = Math.min(1, Math.max(0, 1 - far / fade));
    const depth = drop(side) * left * left;
    // A panel folds at its seam, so the fold must not turn the way in which its
    // edge follows the surface. Another piece bends after its edge.
    return spot.panel === "edge" ? { far: far + lift, side, depth } : { far: far + lift - depth, side, depth: 0 };
  };
  /** @param {number} far */
  const angleAt = (far) => bend > 0 ? angle * Math.min(1, Math.max(0, far / bend)) : angle;
  return {
    move(point) {
      const { far, side, depth } = locate(point);
      if (bend <= 0) return add(origin, subtract(rotate(add(side, scale(out, far)), axis, angle), scale(out, depth)));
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

/**
 * Bends a piece along a curve between two seats, one for each end.
 * @param {Seat} first @param {Seat} second
 * @param {boolean} flat Whether the piece bends to its flat sides.
 * @returns {{ stretch: number, spun: (degrees: number) => Position }} How
 *   much longer the curve is than the piece, and the position of the piece
 *   after a turn around its own axis. The turn is clockwise when you look at
 *   the first end from outside.
 */
function bridge(first, second, flat) {
  const { spot, long, third } = first;
  const inward = scale(spot.out, -1);
  const rest = Math.max(dot(subtract(second.spot.at, spot.at), inward), 0.01);
  const [from, to] = [first, second].map(({ origin, out, points }) => ({ at: origin, out, toward: points }));
  const curve = curveBetween(/** @type {NonNullable<typeof from>} */ (from), /** @type {NonNullable<typeof to>} */ (to), rest,
    flat ? first.goalThird : first.goalLong, first.goalLong);
  const stretch = curve.length / rest;
  // Each end has the direction that its own seam gives it. An end looks the
  // same after a half turn, so the piece twists by a quarter turn at most.
  const { side, ahead } = curve.station(curve.length);
  const whole = Math.atan2(dot(cross(side, second.goalLong), ahead), dot(side, second.goalLong));
  const twist = whole - Math.PI * Math.round(whole / Math.PI);

  return { stretch, spun: (degrees) => {
    const spin = (-degrees * Math.PI) / 180;
    /** Finds the directions across the piece at a point of the curve.
     *  @param {number} far */
    const frame = (far) => {
      const { at, ahead, side, bend } = curve.station(far);
      const part = Math.min(1, Math.max(0, far / curve.length));
      const x = rotate(side, ahead, spin + twist * part);
      return { at, ahead, bend, x, z: cross(x, ahead) };
    };
    const [start, end] = [frame(0), frame(curve.length)];
    /** Splits a point into its distance along the curve and its offset across
     *  the piece.
     *  @param {Vec3} point */
    const locate = (point) => {
      const offset = subtract(point, spot.at);
      const [x, z] = [dot(offset, long), dot(offset, third)];
      let far = dot(offset, inward) * stretch;
      // Both edges follow the surfaces under them.
      const [near, left] = [far, curve.length - far];
      for (const [{ drop, fade }, at, distance, sign] of /** @type {const} */ ([[first, start, near, -1], [second, end, left, 1]])) {
        const part = Math.min(1, Math.max(0, 1 - distance / Math.min(fade, curve.length / 2)));
        far += sign * drop(add(scale(at.x, x), scale(at.z, z))) * part * part;
      }
      return { far, x, z };
    };
    return {
      move(point) {
        const { far, x, z } = locate(point);
        const { at, bend, ...on } = frame(far);
        const side = add(scale(on.x, x), scale(on.z, z));
        const inner = dot(side, bend);
        return add(at, inner > INNER ? subtract(side, scale(bend, (inner - INNER) / dot(bend, bend))) : side);
      },
      turn(point, way) {
        const on = frame(locate(point).far);
        return add(scale(on.ahead, dot(way, inward)), add(scale(on.x, dot(way, long)), scale(on.z, dot(way, third))));
      },
    };
  } };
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

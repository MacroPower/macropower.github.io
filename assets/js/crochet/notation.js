// The parser of the crochet notation. prompt.md teaches the notation to a
// language model, so change both together. The module does not touch the
// DOM, so its tests run in Node. The text can come from the link of a
// stranger, so the limits below bound the memory and the time that one
// pattern can take.

/** The most characters in a pattern. */
export const MAX_TEXT = 20_000;
/** The most stitches in a pattern, counted in every copy of every piece. A
 *  stitch of a panel counts twice, because the page draws both of its faces. */
export const MAX_STITCHES = 20_000;
/** The most stitches in one round. */
export const MAX_ROUND = 1_000;
/** The fewest rounds of a tube that closes into a ring. */
const MIN_TORUS = 3;
/** The most pieces in a pattern, counting each copy. */
export const MAX_PIECES = 100;
/** The deepest nesting of groups in a round. */
const MAX_DEPTH = 8;

/** The yarn of a piece without a color. */
export const DEFAULT_COLOR = "#e8dcc8";

/**
 * @typedef {"sc" | "hdc" | "dc" | "slst" | "inc" | "dec"} StitchType
 * @typedef {"both" | "front" | "back"} Loop
 *
 * @typedef {object} Stitch An operation of the hook. An `inc` makes two
 *   stitches of the round, and a `dec` closes two stitches of the round
 *   before it into one.
 * @property {StitchType} type
 * @property {string} color The yarn, as `#rrggbb`.
 * @property {Loop} loop The loops of the round before that it works into.
 *
 * @typedef {object} Round
 * @property {number} number The number that the pattern gives the round.
 * @property {number} line The line of the pattern that holds the round.
 * @property {Stitch[]} stitches In the order of work.
 * @property {number} count How many stitches the round leaves for the next.
 *
 * @typedef {object} Piece One physical piece. A piece with copies in the
 *   pattern gives one Piece for each copy.
 * @property {string} name
 * @property {number} copy The number of the copy, from 1.
 * @property {number} copies How many copies the pattern makes.
 * @property {number} line The line of the pattern that starts the piece.
 * @property {string} color The yarn that the piece starts with, as `#rrggbb`.
 * @property {number} stuffing From 0 for an empty piece to 1 for a firm one.
 * @property {number} chain The length of the chain that round 1 works
 *   around, or 0 for a magic circle.
 * @property {boolean} panel Whether the piece is one flat layer. Its rounds
 *   are then rows, and each row works back over the row before it.
 * @property {boolean} torus Whether the last round joins the start of round 1,
 *   so that the piece is a ring with a hole. Such a piece has at least 3
 *   rounds and does not start around a chain.
 * @property {Round[]} rounds
 *
 * @typedef {[from: number, to: number]} Range Both ends are inclusive.
 *
 * @typedef {object} Place A part of the surface of a piece.
 * @property {number} piece The index into `pieces`.
 * @property {Range} rounds The numbers of the rounds, in ascending order.
 * @property {Range | Facing | null} stitches Stitches of the first round
 *   in `rounds`, counted from 1. A range that ends before it starts passes
 *   the end of the round. Null stands for the whole round. Only a place in
 *   a seam can have a Facing.
 *
 * @typedef {object} Facing The part of a round that faces a side of the
 *   finished toy.
 * @property {Direction} toward
 * @property {number} width In stitches.
 * @property {number} offset The distance from the middle of the side to the
 *   middle of the place, in stitches. A negative offset leads to the left.
 *   On the left and the right side of the toy, it leads up or to the front.
 *
 * @typedef {"up" | "down" | "front" | "back" | "left" | "right"} Direction
 *   A direction of the finished toy. Left and right are the sides that a
 *   person sees from the front.
 *
 * @typedef {object} Pose A step that turns the piece that a seam adds.
 * @property {Direction | "turn"} toward The direction that the piece leans
 *   toward, or "turn" to spin it around its own axis.
 * @property {number} degrees A lean stops when the piece points in its
 *   direction, so 180 always reaches it.
 *
 * @typedef {object} Aim A turn of the piece that a seam adds. The piece
 *   spins around its own axis until a place on it faces a side of the toy.
 * @property {Place} place A place without a Facing.
 * @property {Direction} toward
 *
 * @typedef {object} Seam
 * @property {number} line
 * @property {Place} from
 * @property {Place} to
 * @property {Pose[]} pose In the order of the pattern.
 * @property {Aim} [aim] The turns of the pose add to this one.
 * @property {true} [whole] Set when the seam names a panel without a row as
 *   its first piece. Such a panel lies flat on the second piece, unless the
 *   place there is an edge of a panel.
 *
 * @typedef {object} Problem
 * @property {number} line The line of the pattern, from 1.
 * @property {string} message
 *
 * @typedef {object} Pattern
 * @property {Piece[]} pieces
 * @property {Seam[]} seams
 * @property {Place | null} top The place that faces up on the finished
 *   toy, or null when the pattern does not name one.
 * @property {Place | null} front The place that faces the front.
 * @property {number | null} frontLine The line that names the front, or null
 *   without one.
 * @property {number} stitches The stitches of every round of every piece.
 * @property {Problem[]} problems In the order of their lines. The pieces
 *   and the seams leave out what the parser cannot read.
 */

/** What each stitch takes from the round before and gives to its own.
 *  @type {Readonly<Record<StitchType, Readonly<{ uses: number, makes: number }>>>} */
const STITCHES = {
  sc: { uses: 1, makes: 1 },
  hdc: { uses: 1, makes: 1 },
  dc: { uses: 1, makes: 1 },
  slst: { uses: 1, makes: 1 },
  inc: { uses: 1, makes: 2 },
  dec: { uses: 2, makes: 1 },
};

/** Where a line that names a side of the toy makes its place face. */
const SIDES = /** @type {const} */ ({ top: "up", front: "the front" });

/** The lines that a pattern needs before it can name each side of the toy.
 *  @type {Readonly<Record<Direction, readonly ("top" | "front")[]>>} */
export const NEEDS = {
  up: ["top"], down: ["top"], front: ["front"], back: ["front"], left: ["top", "front"], right: ["top", "front"],
};

const NAME = "[a-z][a-z0-9_-]*";
// Each pattern matches a line whose runs of whitespace are single spaces,
// so no pattern backtracks over a long run.
const COLOR_LINE = new RegExp(`^color (${NAME}) (#\\S+)$`, "i");
const PIECE_LINE = new RegExp(`^piece (${NAME})(?= |$)(.*)$`, "i");
const ROUND_LINE = /^(?:r|rnd|round|row)? ?(\d{1,5})(?: ?- ?(\d{1,5}))? ?:(.*)$/i;
const SEW_LINE = /^sew (.+?) to (.+)$/i;
const POSE = /^(?:up|down|front|back|left|right|turn)$/;
const RANGE = "(\\d{1,5})(?: ?- ?(\\d{1,5}))?";
const FACING = `(${NAME})(?: (\\d{1,5}) wide)?(?: (\\d{1,5}) apart)?`;
const PLACE = new RegExp(`^(?:(${NAME})(?:\\.(\\d{1,5}))?)?(?:(?:^| )${RANGE}(?: ?: ?(?:${RANGE}|${FACING}))?)?$`, "i");
/** The end of a pose that turns a place to a side, without the side. */
const AIM = new RegExp(`^(.+) turn (${NAME}(?:\\.\\d{1,5})?(?: ${RANGE}(?: ?: ?(?:${RANGE}|${NAME}))?)?)$`, "i");
/** The opening or the closing line of a Markdown code block. A person who
 *  copies the raw answer of a language model pastes these lines, too. */
const FENCE_LINE = /^(?:`{3,}|~{3,}) ?[\w+.-]*$/;
const HEX = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;

/** A problem in the pattern that ends the reading of its line. */
class PatternError extends Error {}

/**
 * A node of a round. A leaf changes the yarn or works one stitch, and a
 * group repeats its items. `times` is "around" for an item that repeats to
 * the end of the round.
 * @typedef {{ kind: "color", color: string }} ColorNode
 * @typedef {{ kind: "stitch", type: StitchType, loop: Loop | null, times: number | "around" }} StitchNode
 * @typedef {{ kind: "group", items: Node[], loop: Loop | null, times: number | "around" }} GroupNode
 * @typedef {ColorNode | StitchNode | GroupNode} Node
 *
 * A piece while its lines are read, before the copies split.
 * @typedef {object} Draft
 * @property {string} name
 * @property {number} line
 * @property {number} copies 1 for a broken piece.
 * @property {boolean} broken Whether the line of the piece has a problem.
 *   The pattern leaves out a broken piece and its seams.
 * @property {string[]} colors
 * @property {number} stuffing
 * @property {number} chain
 * @property {boolean} panel
 * @property {boolean} torus
 * @property {{ number: number, line: number, stitches: DraftStitch[], count: number }[]} rounds
 * @property {Map<number, number>} counts The count of each round by its
 *   number, without the rounds that the parser cannot read.
 * @property {number} last The number of the last round, or 0.
 * @property {boolean} empty Whether no line gives the piece a round, not
 *   even a line that the parser cannot read.
 * @property {string | null} yarn The yarn in hand, or null while the
 *   piece still uses its first color, which differs between copies.
 * @property {number} index The index of its first copy in the pieces.
 *
 * @typedef {{ type: StitchType, color: string | null, loop: Loop }} DraftStitch
 */

/**
 * Reads a pattern. It never throws, and it reports every problem that it
 * finds instead of stopping at the first.
 * @param {string} text
 * @returns {Pattern}
 */
export function parsePattern(text) {
  if (text.length > MAX_TEXT) {
    const message = `The pattern is longer than ${MAX_TEXT} characters.`;
    return { pieces: [], seams: [], top: null, front: null, frontLine: null, stitches: 0, problems: [{ line: 1, message }] };
  }
  /** @type {Problem[]} */
  const problems = [];
  /** @type {Map<string, string>} */
  const colors = new Map();
  /** @type {Map<string, Draft>} */
  const named = new Map();
  /** @type {Draft[]} */
  const drafts = [];
  /** @type {{ line: number, from: string, to: string }[]} */
  const sewing = [];
  /** @type {{ line: number, side: "top" | "front", text: string }[]} */
  const facing = [];
  /** @type {Draft | null} */
  let draft = null;
  const budget = { stitches: MAX_STITCHES };
  let copies = 0;

  /** @param {number} line @param {() => void} read */
  const attempt = (line, read) => {
    try {
      read();
    } catch (err) {
      if (!(err instanceof PatternError)) throw err;
      problems.push({ line, message: err.message });
    }
  };

  for (const [i, raw] of text.split(/\r\n|\r|\n/).entries()) {
    const line = i + 1;
    // The parser already reported that the pattern is too long.
    if (budget.stitches < 0) break;
    const source = raw.replace(/\s+/g, " ").replace(/\/\/.*$/, "").trim();
    if (!source || FENCE_LINE.test(source)) continue;
    const keyword = /^[a-z]+(?= |$)/i.exec(source)?.[0].toLowerCase();
    const round = ROUND_LINE.exec(source);
    attempt(line, () => {
      if (keyword === "color") {
        const [, name, hex] = COLOR_LINE.exec(source) ?? [];
        if (!name || !hex) throw new PatternError('Write a color as a name and a hex value, such as "color red #c8322b".');
        colors.set(name.toLowerCase(), readHex(hex));
      } else if (keyword === "piece") {
        // The rounds under a piece line that has a problem still belong to
        // a piece, so the parser reports only the line itself.
        const [, name, options = ""] = PIECE_LINE.exec(source) ?? [];
        const next = newDraft(name ?? "", line);
        draft = next;
        if (!name) throw new PatternError('Name the piece with letters and digits, such as "piece Head".');
        const key = name.toLowerCase();
        if (named.has(key)) throw new PatternError(`The pattern already has a piece named ${name}.`);
        named.set(key, next);
        const count = readOptions(options.trim(), next, colors);
        if (copies + count > MAX_PIECES) throw new PatternError(`The pattern makes more than ${MAX_PIECES} pieces.`);
        copies += count;
        next.copies = count;
        next.broken = false;
        drafts.push(next);
      } else if (keyword === "sew") {
        const [, from, to] = SEW_LINE.exec(source) ?? [];
        if (!from || !to) throw new PatternError('Write a seam as two places, such as "sew Arm to Body 12:1-4".');
        sewing.push({ line, from, to });
      } else if (keyword === "top" || keyword === "front") {
        const text = source.slice(keyword.length + 1);
        if (!text) throw new PatternError(`Name the place that faces ${SIDES[keyword]}, such as "${keyword} Head 1".`);
        if (facing.some(({ side }) => side === keyword)) throw new PatternError(`The pattern already names its ${keyword}.`);
        facing.push({ line, side: keyword, text });
      } else if (round) {
        const [, first = "", last = first, body = ""] = round;
        if (!draft) throw new PatternError('Start a piece before its rounds, such as "piece Head".');
        readRounds(draft, line, Number(first), Number(last), body, colors, budget);
      } else {
        throw new PatternError('This line is not a color, a piece, a round such as "2: inc x6", a seam, a top, or a front.');
      }
    });
  }

  /** @type {Piece[]} */
  const pieces = [];
  for (const d of drafts) {
    d.index = pieces.length;
    if (d.empty) problems.push({ line: d.line, message: `${d.name} has no rounds.` });
    for (let i = 0; i < d.copies; i++) {
      const color = d.colors[i % d.colors.length] ?? DEFAULT_COLOR;
      pieces.push({
        name: d.name, copy: i + 1, copies: d.copies, line: d.line, color, stuffing: d.stuffing, chain: d.chain, panel: d.panel, torus: false,
        rounds: d.rounds.map((r) => ({
          ...r,
          stitches: r.stitches.map((s) => ({ ...s, color: s.color ?? color })),
        })),
      });
    }
  }
  /** @type {Seam[]} */
  const seams = [];
  /** @type {{ top: Place | null, front: Place | null }} */
  const faces = { top: null, front: null };
  if (budget.stitches < 0) sewing.length = facing.length = 0;
  for (const { line, side, text } of facing) {
    attempt(line, () => {
      const place = readPlace(text, null, named);
      needCopy(place);
      if (place.stitches && !Array.isArray(place.stitches)) {
        throw new PatternError(`The ${side} line tells the page which side is which, so name its stitch by number, such as "${side} ${place.draft.name} 5:1".`);
      }
      if (place.rounds) faces[side] = toPlace(place, place.rounds, 0);
    });
  }
  for (const { line, from, to } of sewing) {
    attempt(line, () => {
      const made = readSeam(line, from, to, named);
      for (const toward of made.flatMap(sidesOf)) {
        const missing = NEEDS[toward].find((side) => !faces[side]);
        if (!missing) continue;
        // The parser reported the line that it cannot read.
        if (facing.some(({ side }) => side === missing)) return;
        throw new PatternError(`The page needs a ${missing} line to know what faces ${towards(toward)}, such as "${missing} Body ${missing === "top" ? "1" : "5:1"}".`);
      }
      seams.push(...made);
    });
  }

  for (const d of drafts) {
    if (d.torus) for (const piece of pieces.slice(d.index, d.index + d.copies)) piece.torus = true;
  }

  const stitches = pieces.reduce((sum, p) => p.rounds.reduce((n, r) => n + r.count, sum), 0);
  problems.sort((a, b) => a.line - b.line);
  const frontLine = facing.find(({ side }) => side === "front")?.line ?? null;
  return { pieces, seams, ...faces, frontLine, stitches, problems };
}

/** The sides of the toy that a seam names in its places and its turn. The
 *  leans of a pose do not count, because every toy has directions.
 *  @param {Seam} seam @returns {Direction[]} */
export function sidesOf({ from, to, aim }) {
  const named = [from, to].flatMap(({ stitches }) => stitches && !Array.isArray(stitches) ? [stitches.toward] : []);
  return aim ? [...named, aim.toward] : named;
}

/** A direction as the messages write it after "faces".
 *  @param {Direction} direction */
export function towards(direction) {
  return direction === "up" || direction === "down" ? direction : `the ${direction}`;
}

/** Starts a piece, which is broken until the rest of its line is read.
 *  @param {string} name @param {number} line @returns {Draft} */
function newDraft(name, line) {
  return {
    name, line, copies: 1, broken: true, colors: [], stuffing: 1, chain: 0, panel: false, torus: false,
    rounds: [], counts: new Map(), last: 0, empty: true, yarn: null, index: 0,
  };
}

/** @param {string} hex @returns {string} The color as `#rrggbb`. */
function readHex(hex) {
  if (!HEX.test(hex)) throw new PatternError(`${quote(hex)} is not a hex color such as #c8322b.`);
  const digits = hex.slice(1).toLowerCase();
  return `#${digits.length === 3 ? digits.replace(/./g, "$&$&") : digits}`;
}

/** Resolves the text after an @, which is a name or a hex value.
 *  @param {string} ref @param {Map<string, string>} colors @returns {string} */
function readColor(ref, colors) {
  if (ref.startsWith("#")) return readHex(ref);
  const color = colors.get(ref.toLowerCase());
  if (!color) throw new PatternError(`No line above this one defines the color ${quote(ref)}.`);
  return color;
}

/** Limits the text from the pattern that a message repeats.
 *  @param {string} text @returns {string} */
function quote(text) {
  return JSON.stringify(text.length > 24 ? `${text.slice(0, 24)}...` : text);
}

/**
 * Reads what follows the name of a piece.
 * @param {string} rest @param {Draft} draft @param {Map<string, string>} colors
 * @returns {number} How many copies the line asks for, which can be more
 *   than a pattern can hold.
 */
function readOptions(rest, draft, colors) {
  let copies = 1;
  /** @type {number | null} */
  let stuffed = null;
  while (rest) {
    const option = /^(?:x ?(\d{1,5})|@(\S+)|stuff (\d{1,5}) ?%?|panel)(?= |$) ?/i.exec(rest);
    if (!option) throw new PatternError(`${quote(rest)} is not a number of copies such as x2, a color such as @red, stuffing such as "stuff 50%", or "panel".`);
    const [all, times, color, stuffing] = option;
    if (times) {
      copies = Number(times);
      if (copies < 1) throw new PatternError("A piece needs at least one copy.");
    } else if (color) {
      draft.colors.push(readColor(color, colors));
    } else if (stuffing) {
      stuffed = Number(stuffing) / 100;
      if (stuffed > 1) throw new PatternError("Stuffing runs from 0% to 100%.");
    } else {
      draft.panel = true;
    }
    rest = rest.slice(all.length);
  }
  if (draft.panel && stuffed) throw new PatternError(`${draft.name} is a panel, which is one flat layer, so it cannot hold stuffing.`);
  draft.stuffing = draft.panel ? 0 : stuffed ?? 1;
  if (draft.colors.length > copies) {
    throw new PatternError(`${draft.name} has more colors than copies. Give each copy one color, and change the yarn inside a round.`);
  }
  return copies;
}

/**
 * Reads the rounds that one line holds and adds them to the piece.
 * @param {Draft} draft @param {number} line @param {number} first
 * @param {number} last @param {string} body @param {Map<string, string>} colors
 * @param {{ stitches: number }} budget How many more stitches the pattern
 *   can take. The rounds that the call adds use it up.
 */
function readRounds(draft, line, first, last, body, colors, budget) {
  draft.empty = false;
  if (first < 1) throw new PatternError("Rounds count from 1.");
  if (last < first) throw new PatternError(`Rounds ${first}-${last} run backwards.`);
  if (first <= draft.last) throw new PatternError(`Round ${first} comes after round ${draft.last}.`);
  // The rest of the line still gets checked after the first problem, but
  // the parser reports only the first problem of each line.
  let problem = "";
  if (first > draft.last + 1) {
    problem = draft.last ? `Round ${first} follows round ${draft.last}, so a round is missing.` : "Rounds count from 1.";
  }
  draft.last = last;
  const parsed = new RoundReader(body, colors).read();
  for (let number = first; number <= last; number++) {
    const under = number === 1 ? 0 : draft.counts.get(number - 1) ?? null;
    /** @type {ReturnType<typeof work>} */
    let round;
    try {
      round = work(parsed, number, under, draft.yarn, draft.panel);
    } catch (err) {
      if (problem) break;
      throw err;
    }
    const { stitches, uses, count, yarn } = round;
    draft.yarn = yarn;
    // The parser already reported why it cannot count the round before.
    if (count === null) break;
    budget.stitches -= count * draft.copies * (draft.panel ? 2 : 1);
    if (budget.stitches < 0) throw new PatternError(`The pattern has more than ${MAX_STITCHES} stitches${draft.panel ? ", because each stitch of a panel counts twice" : ""}.`);
    if (number === 1 && typeof parsed.start === "number") draft.chain = parsed.start;
    draft.rounds.push({ number, line, stitches, count });
    draft.counts.set(number, count);
    if (number > 1 && under !== null && uses !== under) {
      problem ||= `Round ${number} works into ${uses} stitches, but round ${number - 1} has ${under}.`;
    } else if (parsed.total !== null && parsed.total !== count) {
      problem ||= `Round ${number} makes ${count} stitches, not ${parsed.total}.`;
    }
  }
  if (problem) throw new PatternError(problem);
}

/**
 * Works one round over the round before it.
 * @param {ParsedRound} parsed @param {number} number
 * @param {number | null} under The count of the round before, or null when
 *   the parser cannot tell it.
 * @param {string | null} yarn
 * @param {boolean} panel Whether the round is a row of a panel.
 * @returns {{ stitches: DraftStitch[], uses: number, count: number | null, yarn: string | null }}
 */
function work(parsed, number, under, yarn, panel) {
  const { items, start } = parsed;
  if (number === 1 && panel && typeof start !== "number") {
    throw new PatternError('Row 1 of a panel starts from a chain, such as "12 sc in ch 12".');
  }
  if (number === 1 && start === null) throw new PatternError('Round 1 needs a start, such as "6 sc in mc" or "26 sc in ch 12".');
  if (number > 1 && start !== null) throw new PatternError(`Only round 1 starts "in mc" or "in ch". This is round ${number}.`);
  const last = items.at(-1);
  let fixed = measure(items);
  /** @type {Node[]} */
  let nodes = items;
  if (last && last.kind !== "color" && last.times === "around") {
    if (number === 1) throw new PatternError('Round 1 has no round to go around. Give a count, such as "6 sc in mc".');
    if (under === null) return { stitches: [], uses: 0, count: null, yarn };
    fixed = measure(items.slice(0, -1));
    const unit = measure([{ ...last, times: 1 }]);
    if (unit.uses > MAX_ROUND) throw new PatternError(`Round ${number} has more than ${MAX_ROUND} stitches.`);
    const left = under - fixed.uses;
    const times = Math.floor(left / unit.uses);
    if (times < 1 || left % unit.uses !== 0) {
      throw new PatternError(`Round ${number} has ${Math.max(left, 0)} stitches left to work into, and one repeat takes ${unit.uses}.`);
    }
    nodes = [...items.slice(0, -1), { ...last, times }];
    fixed = measure(nodes);
  }
  if (fixed.makes > MAX_ROUND || fixed.uses > MAX_ROUND) throw new PatternError(`Round ${number} has more than ${MAX_ROUND} stitches.`);
  if (fixed.makes === 0) throw new PatternError(`Round ${number} has no stitches.`);
  const hand = { yarn };
  /** @type {DraftStitch[]} */
  const stitches = [];
  expand(nodes, "both", hand, stitches);
  if (number === 1) {
    if (stitches.some((s) => s.type === "dec")) throw new PatternError("Round 1 has no stitches to decrease.");
    if (panel && fixed.uses !== start) {
      throw new PatternError(`Row 1 of a panel works along one side of the chain, so ${fixed.uses} stitches need a chain of ${fixed.uses}, not ${start}.`);
    }
    if (!panel && typeof start === "number" && fixed.makes < 2 * start) {
      throw new PatternError(`Round 1 goes around both sides of the chain, so a chain of ${start} needs at least ${2 * start} stitches.`);
    }
  }
  return { stitches, uses: fixed.uses, count: fixed.makes, yarn: hand.yarn };
}

/** Counts the stitches of a list of nodes without expanding it, so a huge
 *  repeat costs nothing before the limit refuses it.
 *  @param {Node[]} nodes @returns {{ uses: number, makes: number }} */
function measure(nodes) {
  let uses = 0;
  let makes = 0;
  for (const node of nodes) {
    if (node.kind === "color") continue;
    const unit = node.kind === "group" ? measure(node.items) : STITCHES[node.type];
    const times = node.times === "around" ? 1 : node.times;
    uses += unit.uses * times;
    makes += unit.makes * times;
  }
  return { uses, makes };
}

/** @param {Node[]} nodes @param {Loop} loop @param {{ yarn: string | null }} hand @param {DraftStitch[]} out */
function expand(nodes, loop, hand, out) {
  for (const node of nodes) {
    if (node.kind === "color") {
      hand.yarn = node.color;
      continue;
    }
    for (let i = 0; i < Number(node.times); i++) {
      if (node.kind === "group") expand(node.items, node.loop ?? loop, hand, out);
      else out.push({ type: node.type, color: hand.yarn, loop: node.loop ?? loop });
    }
  }
}

/**
 * @typedef {object} ParsedRound
 * @property {Node[]} items
 * @property {"mc" | number | null} start The magic circle or the length of
 *   the chain that the round starts from.
 * @property {number | null} total The count that the pattern states.
 */

/** Reads the text after the colon of a round. */
class RoundReader {
  /** @param {string} body @param {Map<string, string>} colors */
  constructor(body, colors) {
    this.colors = colors;
    this.at = 0;
    /** @type {string[]} */
    this.tokens = [];
    const token = /\s*(?:(\d+|[a-z]+|@[#\w-]+|[()[\],])|(\S+))/giy;
    for (let m = token.exec(body); m; m = token.exec(body)) {
      if (m[2]) throw new PatternError(`${quote(m[2])} is not part of a round.`);
      this.tokens.push(/** @type {string} */ (m[1]));
    }
  }

  /** @returns {string} The next token in lower case, or "" at the end. */
  peek(ahead = 0) {
    return (this.tokens[this.at + ahead] ?? "").toLowerCase();
  }

  /** Steps over the next token if it is one of the words.
   *  @param {string[]} words @returns {string} The word, or "". */
  take(...words) {
    const next = this.peek();
    if (!next || !words.includes(next)) return "";
    this.at++;
    return next;
  }

  /** @returns {number | null} */
  number() {
    const token = this.peek();
    if (!/^\d/.test(token)) return null;
    const value = Number(token);
    if (value < 1 || value > MAX_STITCHES) throw new PatternError(`${quote(token)} is not a number from 1 to ${MAX_STITCHES}.`);
    this.at++;
    return value;
  }

  /** @returns {never} */
  fail() {
    const next = this.tokens[this.at];
    if (next === undefined) throw new PatternError("The round ends too early.");
    throw new PatternError(`${quote(next)} does not belong here.`);
  }

  /** @returns {ParsedRound} */
  read() {
    const items = this.items(0);
    /** @type {"mc" | number | null} */
    let start = null;
    if (this.take("in")) {
      if (this.take("mc")) start = "mc";
      else if (this.take("ch")) {
        start = this.number() ?? this.fail();
      } else this.fail();
    }
    let total = null;
    const open = this.take("(", "[");
    if (open) {
      total = this.number() ?? this.fail();
      if (!this.take(open === "(" ? ")" : "]")) this.fail();
    }
    const next = this.peek();
    if (/^\d/.test(next)) throw new PatternError('Write a count before the stitch or after an x, such as "6 sc" or "sc x6".');
    if (/^[a-z@([]/.test(next)) throw new PatternError(`Put a comma before ${quote(next)}.`);
    if (next) this.fail();
    for (const [i, item] of items.entries()) {
      if (item.kind !== "color" && item.times === "around" && i < items.length - 1) {
        throw new PatternError('"around" runs to the end of the round, so nothing can follow it.');
      }
    }
    return { items, start, total };
  }

  /** @param {number} depth @returns {Node[]} */
  items(depth) {
    if (depth > MAX_DEPTH) throw new PatternError(`Groups nest more than ${MAX_DEPTH} deep.`);
    /** @type {Node[]} */
    const items = [];
    do {
      const color = this.peek();
      if (color.startsWith("@")) {
        this.at++;
        items.push({ kind: "color", color: readColor(color.slice(1), this.colors) });
        // A color can stand alone or lead the stitches that it colors.
        if (["", ",", ")", "]", "in"].includes(this.peek())) continue;
      }
      items.push(this.item(depth));
    } while (this.take(","));
    return items;
  }

  /** @param {number} depth @returns {Node} */
  item(depth) {
    let loop = this.loop();
    const open = this.take("(", "[");
    if (open) {
      const items = this.items(depth + 1);
      if (!this.take(open === "(" ? ")" : "]")) this.fail();
      if (items.every((item) => item.kind === "color")) throw new PatternError("A group needs at least one stitch.");
      const times = this.times(depth) ?? 1;
      return { kind: "group", items, loop, times };
    }
    const count = this.number();
    loop ??= this.loop();
    const type = this.stitch();
    const times = this.times(depth);
    if (times === "around" && count !== null) {
      throw new PatternError(`Write "${type} around", or group the stitches, such as "(${count} ${type}, inc) around".`);
    }
    return { kind: "stitch", type, loop, times: times === "around" ? times : (count ?? 1) * (times ?? 1) };
  }

  /** @returns {Loop | null} */
  loop() {
    const word = this.take("blo", "flo");
    if (!word) return null;
    return word === "blo" ? "back" : "front";
  }

  /** @returns {StitchType} */
  stitch() {
    const word = this.peek();
    if (word === "sl" && this.peek(1) === "st") {
      this.at += 2;
      return "slst";
    }
    if (!Object.hasOwn(STITCHES, word)) {
      if (/^[a-z]/.test(word)) {
        throw new PatternError(`The notation has no stitch named ${quote(word)}. It has sc, hdc, dc, sl st, inc, and dec.`);
      }
      this.fail();
    }
    this.at++;
    return /** @type {StitchType} */ (word);
  }

  /** @param {number} depth @returns {number | "around" | null} */
  times(depth) {
    const word = this.take("around", "across");
    if (word) {
      if (depth > 0) throw new PatternError(`"${word}" cannot stand inside a group. Put it after the group.`);
      return "around";
    }
    if (!this.take("x")) return null;
    return this.number() ?? this.fail();
  }
}

/**
 * Closes each copy of a piece into a ring when a seam joins its last round to
 * its round 1.
 * @param {Side} source
 * @param {(Side & { pose: Pose[], aim: unknown })[]} targets
 * @returns {boolean} Whether the seam joins a piece to itself.
 */
function closeTorus(source, targets) {
  const { draft } = source;
  if (!targets.every((side) => side.draft === draft && (side.copy === source.copy || draft.copies === 1))) return false;
  const { name } = draft;
  // The parser reported the round that it cannot read on its own line.
  if ([source, ...targets].some(({ rounds }) => !rounds)) return true;
  const ends = targets.every((side) => [source, side].every(({ stitches }) => !stitches) &&
    [[source, side], [side, source]].some(([a, b]) => a?.rounds?.[0] === draft.last && b?.rounds?.[1] === 1));
  // The copies of a piece differ only in their colors.
  if (!ends || draft.panel || (source.copy !== null && draft.copies > 1)) {
    throw selfSeam(draft);
  }
  if (draft.last < MIN_TORUS) throw new PatternError(`${name} needs at least ${MIN_TORUS} rounds to close into a ring.`);
  if (draft.chain) throw new PatternError(`${name} starts around both sides of a chain, so that end is closed. Start a ring with an open round, such as "36 sc in mc".`);
  if (targets.some(({ pose, aim }) => pose.length > 0 || aim)) throw new PatternError("A seam that closes a ring does not take a pose.");
  if (draft.torus) throw new PatternError(`Another seam already closes ${name} into a ring, so this seam has no effect. Remove one of the two seams.`);
  draft.torus = draft.rounds.length >= MIN_TORUS;
  return true;
}

/** The error for a seam that joins a piece to itself without closing it.
 *  @param {Draft} draft */
function selfSeam({ name, copies, panel }) {
  if (panel) return new PatternError(`The seam joins ${name} to itself, but a panel cannot close into a ring. Work the piece in rounds, such as "36 sc in mc".`);
  return new PatternError(`The seam joins ${name} to itself. To close ${copies > 1 ? "every copy" : "a tube"} into a ring, write "sew ${name} to ${name} 1".`);
}

/**
 * Reads the two sides of a seam. The copies of the first piece take the
 * places of the second side in turn.
 * @param {number} line @param {string} from @param {string} to
 * @param {Map<string, Draft>} named @returns {Seam[]}
 */
function readSeam(line, from, to, named) {
  const source = readPlace(from, null, named);
  if (source.apart !== null) throw new PatternError('Only the places after "to" can be "apart".');
  /** @type {(Side & { pose: Pose[], aim: { place: Side, toward: Direction } | null })[]} */
  const targets = [];
  for (const text of to.split(",")) {
    const { place, pose, aim } = splitPose(text.trim());
    const target = readPlace(place, targets.at(-1) ?? null, named);
    const turned = aim && { place: readPlace(aim.place, null, named), toward: aim.toward };
    if (turned && (turned.place.draft !== source.draft || (turned.place.copy ?? source.copy) !== source.copy)) {
      throw new PatternError(`The seam turns ${source.draft.name}, so the place after "turn" must be on it.`);
    }
    if (turned?.place.stitches && !Array.isArray(turned.place.stitches)) {
      throw new PatternError('Name the place after "turn" by the number of its stitch, such as "turn Head 7:1 front".');
    }
    for (const stitches of spread(target)) targets.push({ ...target, stitches, pose, aim: turned });
  }
  // The parser reported the broken piece on its own line.
  if ([source, ...targets].some((side) => side.draft.broken)) return [];
  if (closeTorus(source, targets)) return [];
  const copies = source.copy === null ? source.draft.copies : 1;
  if (targets.length !== copies) {
    throw new PatternError(`${source.draft.name} has ${copies} ${copies === 1 ? "copy" : "copies"} to sew, but the seam names ${targets.length} ${targets.length === 1 ? "place" : "places"}.`);
  }
  /** @type {Seam[]} */
  const seams = [];
  for (const [i, target] of targets.entries()) {
    needCopy(target);
    /** @type {Seam} */
    const seam = { line, from: toPlace(source, source.rounds ?? [0, 0], i), to: toPlace(target, target.rounds ?? [0, 0], 0), pose: target.pose };
    if (seam.from.piece === seam.to.piece) throw selfSeam(target.draft);
    if (source.draft.panel && !source.named) seam.whole = true;
    const { aim } = target;
    if (aim) seam.aim = { place: toPlace(aim.place, aim.place.rounds ?? [0, 0], i), toward: aim.toward };
    // The parser reported the round that it cannot read on its own line.
    if (source.rounds && target.rounds && (!aim || aim.place.rounds)) seams.push(seam);
  }
  return seams;
}

/** Splits a place into the two that lie "apart" on both sides of its
 *  middle. The first one lies further left.
 *  @param {Side} side @returns {Side["stitches"][]} */
function spread({ stitches, apart }) {
  if (apart === null || !stitches || Array.isArray(stitches)) return [stitches];
  const offset = (apart + stitches.width) / 2;
  return [{ ...stitches, offset: -offset }, { ...stitches, offset }];
}

/** Splits the steps of a pose, such as "down 60 turn 90", from the end of a
 *  place. A piece can have the name of a direction, so the first word always
 *  belongs to the place.
 *  @param {string} text
 *  @returns {{ place: string, pose: Pose[], aim: { place: string, toward: Direction } | null }} */
function splitPose(text) {
  // A side after a colon belongs to the place, so join the two.
  const words = text.replace(/ ?: ?/g, ":").split(" ");
  /** @type {Pose[]} */
  const pose = [];
  /** @type {ReturnType<typeof splitPose>["aim"]} */
  let aim = null;
  for (;;) {
    const degrees = /^\d{1,3}$/.test(words.at(-1) ?? "") ? Number(words.at(-1)) : null;
    const size = degrees === null ? 1 : 2;
    const word = words.at(-size)?.toLowerCase() ?? "";
    if (words.length <= size || !POSE.test(word)) break;
    const toward = /** @type {Pose["toward"]} */ (word);
    const [, before = "", place = ""] = degrees === null ? AIM.exec(words.slice(0, -1).join(" ")) ?? [] : [];
    if (toward !== "turn" && place.includes(" ")) {
      if (aim) throw new PatternError("A piece can turn only one of its places to a side.");
      aim = { place, toward };
      words.splice(0, words.length, ...before.split(" "));
      continue;
    }
    if (degrees === null && (toward === "turn" || place)) {
      throw new PatternError('Write a turn as degrees, such as "turn 90", or as a place and a side, such as "turn Head 7:1 front".');
    }
    const most = toward === "turn" ? 360 : 180;
    if (degrees !== null && degrees > most) throw new PatternError(`"${toward}" takes 0 to ${most} degrees, not ${degrees}.`);
    pose.push({ toward, degrees: degrees ?? 180 });
    words.length -= size;
  }
  return { place: words.join(" "), pose: pose.reverse(), aim };
}

/** Refuses a place that does not tell which copy of its piece it means.
 *  @param {Side} side */
function needCopy({ draft, copy }) {
  if (draft.broken || copy !== null || draft.copies === 1) return;
  throw new PatternError(`${draft.name} has ${draft.copies} copies. Name one, such as ${draft.name}.1.`);
}

/** @param {Omit<Side, "apart" | "named">} side @param {Range} rounds
 *  @param {number} turn The copy, from 0, for a side that does not name one.
 *  @returns {Place} */
function toPlace({ draft, copy, stitches }, rounds, turn) {
  return { piece: draft.index + (copy === null ? turn : copy - 1), rounds, stitches };
}

/**
 * A place as the pattern writes it. A place with an `apart` stands for two
 * places that have that many stitches between them. A place is `named` when
 * the pattern writes its round.
 * @typedef {{ draft: Draft, copy: number | null, rounds: Range | null, stitches: Place["stitches"], apart: number | null, named: boolean }} Side
 *
 * @param {string} text
 * @param {{ draft: Draft, copy: number | null } | null} previous The place
 *   whose piece and copy a place without a name takes.
 * @param {Map<string, Draft>} named
 * @returns {Side}
 *   The rounds are null when the place needs a round that the parser
 *   cannot read, or a broken piece.
 */
function readPlace(text, previous, named) {
  const match = text ? PLACE.exec(text) : null;
  if (!match) throw new PatternError(`${quote(text)} is not a place such as "Body 12:1-4" or "Body 12:left".`);
  const [, name, copyText, firstText, lastText, fromText, toText, sideText, widthText, apartText] = match;
  const draft = name ? named.get(name.toLowerCase()) : previous?.draft;
  if (!draft) throw new PatternError(name ? `The pattern has no piece named ${quote(name)}.` : `Name the piece of the place ${quote(text)}.`);
  const copy = copyText ? Number(copyText) : name ? null : previous?.copy ?? null;
  const toward = /** @type {Direction | undefined} */ (sideText?.toLowerCase());
  if (toward && !Object.hasOwn(NEEDS, toward)) {
    throw new PatternError(`${quote(toward)} is not a side. The sides are up, down, front, back, left, and right.`);
  }
  const apart = apartText ? Number(apartText) : null;
  const written = firstText !== undefined;
  if (draft.broken) return { draft, copy, rounds: null, stitches: null, apart, named: written };
  if (copy !== null && (copy < 1 || copy > draft.copies)) throw new PatternError(`${draft.name} has no copy ${copy}.`);

  // The parser reported the missing or unreadable rounds on their own line.
  if (draft.last === 0) return { draft, copy, rounds: null, stitches: null, apart, named: written };
  const first = firstText ? Number(firstText) : draft.last;
  const last = lastText ? Number(lastText) : first;
  if (last < first) throw new PatternError(`Rounds ${first}-${last} run backwards.`);
  if (first < 1 || last > draft.last) throw new PatternError(`${draft.name} has no round ${first < 1 ? first : last}.`);
  /** @type {Place["stitches"]} */
  let stitches = null;
  if (fromText) {
    const from = Number(fromText);
    stitches = [from, toText ? Number(toText) : from];
  } else if (toward) {
    stitches = { toward, width: widthText ? Number(widthText) : 1, offset: 0 };
  }
  for (let number = first; number <= last; number++) {
    if (!draft.counts.get(number)) return { draft, copy, rounds: null, stitches, apart, named: written };
  }
  const count = draft.counts.get(first) ?? 0;
  if (Array.isArray(stitches)) {
    for (const stitch of stitches) {
      if (stitch < 1 || stitch > count) throw new PatternError(`Round ${first} of ${draft.name} has stitches 1 to ${count}, not ${stitch}.`);
    }
    if (draft.panel && stitches[1] < stitches[0]) {
      throw new PatternError(`Stitches ${stitches.join("-")} pass the end of round ${first}, but the rows of ${draft.name} do not close into a ring.`);
    }
  } else if (stitches) {
    const { width } = stitches;
    if (width < 1) throw new PatternError("A place is at least 1 stitch wide.");
    const needs = apart === null ? width : 2 * width + apart;
    if (needs > count) throw new PatternError(`Round ${first} of ${draft.name} has ${count} stitches, but the place takes ${needs}.`);
  }
  return { draft, copy, rounds: [first, last], stitches, apart, named: written };
}

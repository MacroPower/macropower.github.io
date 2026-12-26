// Checks that the prompt for a language model teaches the notation that
// notation.js parses. Written crochet terms stand in quotes in the prompt,
// and every code span holds notation, so each one must parse.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { MAX_PIECES, MAX_ROUND, MAX_STITCHES, MAX_TEXT, parsePattern } from "./notation.js";

const prompt = readFileSync(new URL("prompt.md", import.meta.url), "utf8");

const FENCE = /^```(\w*)\n([\s\S]*?)^```$/gm;
const fences = [...prompt.matchAll(FENCE)].map(([, label = "", text = ""]) => ({ label, text }));
const patterns = fences.filter(({ label }) => label === "crochet").map(({ text }) => text);
const spans = [...new Set([...prompt.replace(FENCE, "").matchAll(/`([^`]+)`/g)].map(([, span = ""]) => span))];

const COLORS = "color red #f00\ncolor blue #00f\n";
/** The pieces that the seams in the prompt name. */
const PARTS = `${COLORS}${[
  ["Body", 36], ["Head", 36], ["Eye", 36], ["Pupil", 6], ["Arm x2", 12], ["Leg x2", 12], ["Spike x3", 6],
].map(([name, count]) => `piece ${name}\n1: ${count} sc in mc\n2-20: sc around`).join("\n")}\n`;

/** @param {string} pattern */
const parses = (pattern) => parsePattern(pattern).problems.length === 0;

/** Whether a round parses after some count of stitches.
 *  @param {string} round @param {number} [number] */
function fits(round, number = 2) {
  if (number === 1) return parses(`${COLORS}piece A\n1: ${round}`);
  const even = number > 2 ? `2-${number - 1}: sc around\n` : "";
  return Array.from({ length: 60 }, (_, i) => i + 1)
    .some((count) => parses(`${COLORS}piece A\n1: ${count} sc in mc\n${even}${number}: ${round}`));
}

/** Whether a code span is notation, as a line or as a part of one.
 *  @param {string} span */
function isNotation(span) {
  const [, number, round = ""] = /^(?:Rnd )?(\d+)(?:-\d+)?: (.*)$/.exec(span) ?? [];
  if (number) return fits(round, Number(number));
  if (span.startsWith("piece ")) return parses(`${COLORS}${span}\n1: 6 sc in mc`);
  return [
    () => parses(`${PARTS}${span}`),
    () => fits(span),
    () => fits(`${span} sc around`),
    () => fits(`sc ${span}`),
    () => parses(`${COLORS}piece A ${span}\n1: 6 sc in mc`),
    () => parses(`${PARTS}sew Pupil to ${span}`),
    () => parses(`${PARTS}sew Pupil to Body ${span}`),
  ].some((test) => test());
}

describe("the prompt", () => {
  it("holds complete patterns without a problem", () => {
    expect(patterns.length).toBeGreaterThan(0);
    for (const pattern of patterns) {
      expect(parsePattern(pattern).problems).toEqual([]);
      expect(assemble(parsePattern(pattern))).not.toBeNull();
    }
    // Another label would skip the parser.
    expect(new Set(fences.map(({ label }) => label))).toEqual(new Set(["crochet", "text"]));
  });

  it("holds more code spans than the test needs", () => {
    expect(spans.length).toBeGreaterThan(50);
  });

  it.each(spans)("writes `%s` as the parser reads it", (span) => {
    expect(isNotation(span)).toBe(true);
  });

  it.each(["tr", "hdc2tog", "6 sc around", "(sc, inc) * 6", "sew Arm to Body", "Body 21", "sideways 20", "stuff 120%"])(
    "does not mistake `%s` for notation", (span) => {
      expect(isNotation(span)).toBe(false);
    },
  );

  it("names every stitch of the notation", () => {
    const [{ message = "" } = {}] = parsePattern("piece A\n1: 6 sc in mc\n2: tr around").problems;
    const stitches = /It has (.+), and (\w+)\.$/.exec(message);
    const names = [...(stitches?.[1]?.split(", ") ?? []), stitches?.[2]];
    expect(names).toContain("sc");
    for (const name of names) expect(spans).toContain(name);
  });

  it.each([
    ["characters", MAX_TEXT], ["stitches", MAX_STITCHES], ["stitches in one round", MAX_ROUND], ["pieces", MAX_PIECES],
  ])("states the limit on %s", (what, limit) => {
    expect(prompt).toContain(`${limit.toLocaleString("en")} ${what}`);
  });

  it("counts what each stitch uses and makes", () => {
    const rows = [...prompt.matchAll(/^\| `([a-z ]+)` \| [^|]+ \| (\d) \| (\d) \|$/gm)];
    expect(rows).toHaveLength(6);
    for (const [, stitch, uses, makes] of rows) {
      const { pieces, problems } = parsePattern(`piece A\n1: ${6 * Number(uses)} sc in mc\n2: 6 ${stitch}`);
      expect(problems).toEqual([]);
      expect(pieces[0]?.rounds[1]?.count).toBe(6 * Number(makes));
    }
  });

  /** The rounds of a ball that starts with a magic circle. */
  const BALL = [
    "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5-9: sc around", "10: (2 sc, dec) x6",
    "11: (sc, dec) x6", "12: dec x6",
  ];

  /** Finds the side of a toy that a red spot lies on.
   *  @param {string[]} toy The lines of the toy.
   *  @param {string} place The place of the spot.
   *  @param {boolean} [around] Whether to look only at the sides around the
   *    upright axis, for a spot above or below the middle of the toy.
   *  @returns {string} The side that the viewer sees, or nothing when the
   *    spot lies far from the middle of the side. */
  const sideOf = (toy, place, around = false) => {
    const pattern = parsePattern([...toy, "piece Spot @#f00", "1: 6 sc in mc", `sew Spot to ${place}`].join("\n"));
    expect(pattern.problems).toEqual([]);
    const model = assemble(pattern);
    if (!model) throw new Error("The toy has no model.");
    const spots = model.colors.flatMap((color, i) => color === "#ff0000" ? [i] : []);
    const middle = (/** @type {number} */ axis) =>
      spots.reduce((sum, i) => sum + (model.stitches[16 * i + 12 + axis] ?? 0), 0) / spots.length - (model.center[axis] ?? 0);
    const sides = [["Right", "Left"], ["Top", "Bottom"], ["Front", "Back"]].map(([more = "", less = ""], axis) =>
      ({ side: middle(axis) > 0 ? more : less, far: around && axis === 1 ? 0 : Math.abs(middle(axis)) }));
    const [first, second] = sides.sort((a, b) => b.far - a.far);
    return first && second && first.far > 2 * second.far ? first.side : "";
  };

  /** Reads a formula of the prompt for a round of 24 stitches.
   *  @param {string} formula */
  const stitchOf = (formula) => {
    expect(formula).toMatch(/^1(?: \+ \d?N \/ \d)?$/);
    const [, times = "0", parts = 1] = /(\d?)N \/ (\d)/.exec(formula) ?? [];
    return 1 + (Number(times || 1) * 24) / Number(parts);
  };

  /** The rows of the two tables of sides, first the one for upright pieces. */
  const SIDES = [...prompt.matchAll(/^\| (Top|Bottom|Front|Right|Back|Left) \| (1[^|]*) \| (1[^|]*) \|$/gm)]
    .map(([, side = "", first = "", last = ""]) => ({ side, first: stitchOf(first), last: stitchOf(last) }));
  const [upright, lying] = [SIDES.slice(0, 4), SIDES.slice(4)];

  it("tells which stitch lies on which side", () => {
    expect(upright.map(({ side }) => side)).toEqual(["Front", "Right", "Back", "Left"]);
    expect(lying.map(({ side }) => side)).toEqual(["Top", "Right", "Bottom", "Left"]);
    for (const [rows, end, stitch] of /** @type {const} */ ([[upright, "top", "front"], [lying, "front", "top"]])) {
      for (const { side, first, last } of rows) {
        for (const [number, round] of /** @type {const} */ ([[first, 1], [last, 12]])) {
          expect(sideOf(["piece Ball", ...BALL, `${end} Ball ${round}`, `${stitch} Ball 7:1`], `Ball 7:${number}`)).toBe(side);
        }
      }
    }
  });

  it("rounds the sides that lie between two stitches", () => {
    const [, count, right, left, ...places] =
      /In a round of (\d+) stitches, the sides at ([\d.]+) and ([\d.]+) are `(10:[\d-]+)` and `(10:[\d-]+)`/.exec(prompt) ?? [];
    expect([Number(right), Number(left)]).toEqual([1 + Number(count) / 4, 1 + (3 * Number(count)) / 4]);
    expect(places).toEqual([right, left].map((side) => `10:${Math.floor(Number(side))}-${Math.ceil(Number(side))}`));
    const ball = ["piece Ball", ...BALL, "top Ball 1", "front Ball 7:1"];
    expect(parsePattern(ball.join("\n")).pieces[0]?.rounds[9]?.count).toBe(Number(count));
    expect(places.map((place) => sideOf(ball, `Ball ${place}`, true))).toEqual(["Right", "Left"]);
  });

  describe("on the shift of stitch 1", () => {
    /** The rows of the table of moves. The sign is 1 when
     *  the row subtracts B from A, and -1 when it subtracts A from B. */
    const MOVES = [...prompt.matchAll(/^\| Has one `(inc|dec)` \| `([^`]+)` \| \((A - B|B - A) ([+-]) 1\) \/ 2U \|$/gm)]
      .map(([, stitch = "", example = "", sides = "", extra = ""]) =>
        ({ stitch, example, sign: sides === "A - B" ? 1 : -1, extra: extra === "+" ? 1 : -1 }));

    /** Reads the rounds of a piece and where the middle of stitch 1 of each
     *  one lies, in turns. A seam names the middle of a stitch, too.
     *  @param {string[]} lines */
    const measure = (lines) => {
      const { pieces: [piece], problems } = parsePattern(["piece A", ...lines].join("\n"));
      expect(problems).toEqual([]);
      if (!piece) throw new Error("The pattern has no piece.");
      const { offsets } = shapePiece(piece);
      return {
        counts: piece.rounds.map(({ count }) => count),
        middles: piece.rounds.map(({ count }, i) => (offsets[i + 1] ?? 0) + 0.5 / count),
      };
    };

    /** How far the page moves stitch 1 in one round, in its own stitches.
     *  @param {string} round @param {number} count The stitches of the round before. */
    const drawnMove = (round, count) => {
      const { counts, middles } = measure([`1: ${count} sc in mc`, `2: ${round}`]);
      return ((middles[1] ?? 0) - (middles[0] ?? 0)) * (counts[1] ?? 0);
    };

    /** Counts the plain stitches before and after the one `inc` or `dec` of
     *  each repeat, and the stitches that a repeat uses.
     *  @param {string} round */
    const partsOf = (round) => {
      const items = round.replace(/^\((.*)\) x\d+$/, "$1").replace(/^(\w+) (?:x\d+|around)$/, "$1").split(", ");
      const at = items.findIndex((item) => item === "inc" || item === "dec");
      const plain = (/** @type {string[]} */ some) => some.reduce((sum, item) => {
        expect(item).toMatch(/^(\d+ )?sc$/);
        return sum + (Number.parseInt(item, 10) || 1);
      }, 0);
      const [stitch, before, after] = [items[at], plain(items.slice(0, at)), plain(items.slice(at + 1))];
      return { stitch, before, after, uses: before + after + (stitch === "dec" ? 2 : 1) };
    };

    /** How far the table moves stitch 1 in one round, in its own stitches.
     *  @param {string} round */
    const tableMove = (round) => {
      if (!/inc|dec/.test(round)) return 0;
      const { stitch, before, after, uses } = partsOf(round);
      const row = MOVES.find((move) => move.stitch === stitch);
      if (!row) throw new Error(`The table has no row for ${round}.`);
      return (row.sign * (before - after) + row.extra) / (2 * uses);
    };

    /** The moves of the table for each round after round 1.
     *  @param {string[]} lines */
    const tableMoves = (lines) => lines.flatMap((line, i) => {
      const [, from = "", to = from, round = ""] = /^(\d+)(?:-(\d+))?: (.*)$/.exec(line) ?? [];
      return Array.from({ length: Number(to) - Number(from) + 1 }, () => i ? tableMove(round) : 0);
    });

    /** What the rule adds to the result of a table of sides, in stitches.
     *  Both rounds count from 0.
     *  @param {number[]} moves @param {number[]} counts
     *  @param {number} named @param {number} place */
    const correction = (moves, counts, named, place) => {
      let sum = 0;
      for (let i = Math.min(named, place) + 1; i <= Math.max(named, place); i++) {
        sum += ((moves[i] ?? 0) * (counts[place] ?? 0)) / (counts[i] ?? 1);
      }
      return place > named ? -sum : sum;
    };

    /** The rounds of a ball that closes to 12 stitches.
     *  @param {number} widest @param {(plain: number, stitch: string) => string} group */
    const closed = (widest, group) => {
      const wide = widest / 6;
      return ["1: 6 sc in mc", "2: inc x6",
        ...Array.from({ length: wide - 2 }, (_, i) => `${i + 3}: ${group(i + 1, "inc")}`),
        `${wide + 1}-${2 * wide}: sc around`,
        ...Array.from({ length: wide - 2 }, (_, i) => `${2 * wide + 1 + i}: ${group(wide - 2 - i, "dec")}`)];
    };
    const atEnd = (/** @type {number} */ plain, /** @type {string} */ stitch) => `(${plain} sc, ${stitch}) x6`;
    const atStart = (/** @type {number} */ plain, /** @type {string} */ stitch) => `(${stitch}, ${plain} sc) x6`;

    it("tells how far each kind of round moves it", () => {
      expect(MOVES).toHaveLength(2);
      for (const { example, stitch } of MOVES) {
        expect(tableMove(example)).toBeCloseTo(drawnMove(example, stitch === "dec" ? 42 : 36));
      }
    });

    it.each([
      ["(sc, inc) x6", 12], ["(9 sc, inc) x6", 60], ["9 sc, inc", 10], ["(inc, sc) x6", 12], ["inc, 9 sc", 10],
      ["(sc, dec) x6", 18], ["(8 sc, dec) x6", 60], ["22 sc, dec", 24], ["(dec, sc) x6", 18], ["dec, 22 sc", 24],
      ["inc around", 12], ["dec around", 12],
      ["10 sc, inc, sc", 12], ["sc, inc, 10 sc", 12], ["(sc, inc, 8 sc) x4", 40], ["(sc, inc, sc) x6", 18],
      ["(5 sc, dec, sc) x6", 48], ["(sc, dec, 5 sc) x6", 48], ["3 sc, dec, 15 sc", 20], ["(2 sc, dec, 2 sc) x6", 36],
    ])("moves it in `%s` as the page does", (round, count) => {
      expect(tableMove(round)).toBeCloseTo(drawnMove(round, count));
    });

    it("works out the moves of the examples", () => {
      const moves = [...prompt.matchAll(
        /^- `([^`]+)` has A = (\d), B = (\d), and U = (\d), so stitch 1 moves (back|forward) by (\d) \/ (\d+) of a stitch\.$/gm,
      )];
      expect(moves).toHaveLength(4);
      for (const [, round = "", before, after, uses, way, top, bottom] of moves) {
        expect(partsOf(round)).toMatchObject({ before: Number(before), after: Number(after), uses: Number(uses) });
        expect(tableMove(round)).toBeCloseTo(((way === "back" ? -1 : 1) * Number(top)) / Number(bottom));
      }
    });

    it("tells which rounds do not cause it", () => {
      expect(prompt).toContain("It keeps its side through rounds without an `inc` or a `dec`, such as `sc around`.");
      for (const round of ["sc around", "hdc around", "BLO sc around"]) expect(drawnMove(round, 24)).toBeCloseTo(0);
    });

    it("reads a staggered round as one repeated group", () => {
      const [, ...rounds] = /Read `([^`]+)` as `([^`]+)`, and `([^`]+)` as `([^`]+)`\./.exec(prompt) ?? [];
      const [first = "", same = "", second = "", equal = ""] = rounds;
      expect(drawnMove(first, 18)).toBeCloseTo(tableMove(same));
      expect(drawnMove(second, 30)).toBeCloseTo(tableMove(equal));
    });

    it("tells which round the table does not cover", () => {
      const [, round = ""] = /by more than a whole stitch, as `([^`]+)` does\./.exec(prompt) ?? [];
      expect(Math.abs(drawnMove(round, 18))).toBeGreaterThan(1);
    });

    const WIDE = ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6"];
    const spot = (/** @type {(count: number) => string} */ round) =>
      ["1: 6 sc in mc", ...Array.from({ length: 7 }, (_, i) => `${i + 2}: ${round(i + 5)}`)];

    // The third value is a shift, in degrees, that the piece must exceed
    // without the rule, so that the rule has something to correct.
    it.each([
      ["a narrow tube", ["1: 6 sc in mc", "2: inc x6", "3-40: sc around"], 10],
      ["a wide tube", [...WIDE, "6-40: sc around"], 10],
      ["a ball", closed(30, atEnd), 10],
      ["a ball with each increase at the start", closed(30, atStart), 30],
      ["a disc", [...WIDE, "6: (4 sc, inc) x6", "7: (5 sc, inc) x6", "8: (6 sc, inc) x6"], 10],
      ["a cone with each increase at the end", spot((count) => `${count} sc, inc`), 90],
      ["a cone with each increase at the start", spot((count) => `inc, ${count} sc`), 110],
      ["a cone with each increase before the last stitch", spot((count) => `${count - 1} sc, inc, sc`), 50],
      ["a cone with each increase after the first stitch", spot((count) => `sc, inc, ${count - 1} sc`), 50],
      ["a cone that narrows after the first stitch",
        ["1: 24 sc in mc", ...Array.from({ length: 7 }, (_, i) => `${i + 2}: sc, dec, ${21 - i} sc`)], 50],
    ])("corrects it on %s", (_, lines, least) => {
      const { counts, middles } = measure(lines);
      const moves = tableMoves(lines);
      let [shift, miss] = [0, 0];
      for (const named of counts.keys()) {
        for (const [place, count] of counts.entries()) {
          const drawn = ((middles[place] ?? 0) - (middles[named] ?? 0)) * 360;
          const rule = (-correction(moves, counts, named, place) / count) * 360;
          shift = Math.max(shift, Math.abs(drawn));
          miss = Math.max(miss, Math.abs(rule - drawn));
        }
      }
      expect(shift).toBeGreaterThan(least);
      expect(miss).toBeLessThan(1);
    });

    describe.each([["end", atEnd], ["start", atStart]])("with the decreases at the %s of each repeat", (_, group) => {
      it.each([24, 30, 36, 48, 60])("finds the sides of the last round of a ball with %i stitches", (widest) => {
        const lines = closed(widest, group);
        const { counts, middles } = measure(lines);
        const [named, place] = [widest / 6, counts.length - 1];
        expect(counts[place]).toBe(12);
        const change = correction(tableMoves(lines), counts, named, place);
        const small = Number(/change the result by less than 1 \/ (\d) of a stitch, keep the result/.exec(prompt)?.[1]);
        const toy = ["piece Ball", ...lines, "top Ball 1", `front Ball ${named + 1}:1`];
        for (const [i, side] of ["Front", "Right", "Back", "Left"].entries()) {
          const result = 1 + 3 * i;
          const stitch = Math.round(result + (Math.abs(change) < 1 / small ? 0 : change));
          const far = (/** @type {number} */ number) => {
            const turn = (middles[place] ?? 0) + (number - 1) / 12 - (middles[named] ?? 0) - i / 4;
            return Math.abs(turn - Math.round(turn));
          };
          // The rule never names a stitch that lies further away than the one
          // from the table alone.
          expect(far(stitch)).toBeLessThanOrEqual(far(result) + 1e-6);
          expect(sideOf(toy, `Ball ${place + 1}:${((stitch + 11) % 12) + 1}`, true)).toBe(side);
        }
      });
    });

    it("corrects the place of the example", () => {
      const [, front = "", from = "", rounds = "", makes = ""] =
        /the line `(front Body \d+:1)`, and its rounds (\d+) to \d+ are (.+?), which make (.+?) stitches\./.exec(prompt) ?? [];
      const last = [...rounds.matchAll(/`([^`]+)`/g)].map(([, round = ""], i) => `${Number(from) + i}: ${round}`);
      const lines = ["1: 6 sc in mc", "2: 5 sc, inc", "3: 6 sc, inc", "4: 7 sc, inc", "5: 8 sc, inc", ...last];
      const { counts } = measure(lines);
      expect([...makes.matchAll(/\d+/g)].map(Number)).toEqual(counts.slice(-3));

      const [, count = "", side = "", terms = "", result = "", place = ""] =
        /at 1 \+ (\d+) \/ 4 = ([\d.]+)\. The corrected result is [\d.]+ - (.+?) = ([\d.]+), so the place is `(Body [\d:]+)`/.exec(prompt) ?? [];
      expect(Number(count)).toBe(counts.at(-1));
      expect(Number(side)).toBe(1 + Number(count) / 4);
      const sum = terms.split(" - ").reduce((all, term) => {
        const [a = 0, b = 1, n = 0, c = 1] = [...term.matchAll(/\d+/g)].map(Number);
        return all + (a / b) * (n / c);
      }, 0);
      expect(-sum).toBeCloseTo(correction(tableMoves(lines), counts, Number(from) - 2, counts.length - 1));
      expect(result).toBe((Number(side) - sum).toFixed(1));
      expect(place).toBe(`Body ${counts.length}:${Math.round(Number(result))}`);

      const toy = ["piece Body", ...lines, "top Body 1", front];
      expect(sideOf(toy, place, true)).toBe("Right");
      expect(sideOf(toy, `Body ${counts.length}:${Math.round(Number(side))}`, true)).not.toBe("Right");
    });
  });

  describe("on the long side of an end", () => {
    /** Measures a piece on the front of a body, with rounds 4 to 16 of 24
     *  stitches.
     *  @param {string[]} part The lines of the piece, which is red.
     *  @param {string} place @param {string} [step] The step of the pose.
     *  @returns {number} The width over the height. */
    const ratioOf = (part, place, step = "") => {
      const pattern = parsePattern(["piece Body", ...BALL.slice(0, 4), "5-16: sc around", "top Body 1", `front ${place}`,
        ...part, `sew Part to ${place} ${step}`].join("\n"));
      expect(pattern.problems).toEqual([]);
      const model = assemble(pattern);
      if (!model) throw new Error("The toy has no model.");
      const [width = 0, height = 1] = [0, 1].map((axis) => {
        const feet = model.colors.flatMap((color, i) => color === "#ff0000" ? [model.stitches[16 * i + 12 + axis] ?? 0] : []);
        return Math.max(...feet) - Math.min(...feet);
      });
      return width / height;
    };

    describe.each([
      ["a tube", ["piece Part @#f00 stuff 0%", "1: 6 sc in mc", "2: inc x6", "3-8: sc around"]],
      ["a piece around a chain", ["piece Part @#f00", "1: 20 sc in ch 10"]],
    ])("of %s", (_, part) => {
      it("tells which way it lies", () => {
        const [, along = "", across = ""] =
          /at least as many stitches as rounds, such as ([^.]+)\. It crosses the rounds when the place has more rounds than stitches, such as ([^.]+)\./.exec(prompt) ?? [];
        const [wide, tall] = [along, across].map((list) => [...list.matchAll(/`(Body [^`]+)`/g)].map(([, place = ""]) => place));
        expect(wide).toHaveLength(3);
        expect(tall).toHaveLength(1);
        for (const place of wide ?? []) {
          expect(ratioOf(part, place)).toBeGreaterThan(1.5);
          expect(ratioOf(part, place, "turn 90")).toBeLessThan(1 / 1.5);
        }
        for (const place of tall ?? []) {
          expect(ratioOf(part, place)).toBeLessThan(1 / 1.5);
          expect(ratioOf(part, place, "turn 90")).toBeGreaterThan(1.5);
        }
      });
    });
  });

  /** A body with an open end and the front at stitch 1.
   *  @param {number} top */
  const body = (top) => ["piece Body", ...BALL.slice(0, 6), `top Body ${top}`, "front Body 7:1"];

  /** The rows of the table for a sewn head, with a step for each column. */
  const HEADS = [...prompt.matchAll(/^\| `(sew Head[^`]*)`((?: \| (?:`turn \d+`|None)){4}) \|$/gm)]
    .map(([, seam = "", cells = ""]) =>
      ({ seam, steps: cells.split(" | ").slice(1).map((cell) => cell === "None" ? "" : cell.replaceAll("`", "")) }));

  it("turns a sewn head to the front", () => {
    expect(HEADS).toHaveLength(4);
    for (const { seam, steps: [step = ""] } of HEADS) {
      const toy = [...body(seam.endsWith("Body 1") ? 1 : 10), "piece Head", ...BALL.slice(0, 6), `${seam} ${step}`];
      for (const { side, first, last } of upright) {
        // The end of the head that is not sewn is its top.
        expect(sideOf(toy, `Head 7:${seam.includes("Head 1") ? last : first}`, true)).toBe(side);
      }
    }
  });

  describe.each([["(2 sc, inc) x6", 0], ["(inc, 2 sc) x6", 2]])("with increases such as `%s`", (example, column) => {
    /** @param {number} widest */
    const roundsOf = (widest) => {
      const wide = widest / 6;
      return ["1: 6 sc in mc", "2: inc x6",
        ...Array.from({ length: wide - 2 }, (_, i) => `${i + 3}: ${example.replace("2", `${i + 1}`)}`),
        `${wide + 1}-${2 * wide}: sc around`, `${2 * wide + 1}: (${wide - 2} sc, dec) x6`];
    };

    it.each([
      [24, 24], [30, 30], [36, 36], [24, 36], [24, 60], [60, 24], [36, 48], [48, 36], [36, 72], [72, 36],
      [42, 42], [48, 48], [60, 60], [72, 72], [42, 72], [72, 42],
    ])("turns a head on a body of %i stitches to the front when the head has %i", (body, head) => {
      expect(prompt).toContain(`| Seam | Small pair, \`(2 sc, inc) x6\` | Large pair, \`(2 sc, inc) x6\` | Small pair, \`(inc, 2 sc) x6\` | Large pair, \`(inc, 2 sc) x6\` |`);
      for (const { seam, steps } of HEADS) {
        const toy = ["piece Body", ...roundsOf(body), `top Body ${seam.endsWith("Body 1") ? 1 : body / 3 + 1}`,
          `front Body ${body / 6 + 1}:1`, "piece Head", ...roundsOf(head), `${seam} ${steps[column + (Math.min(body, head) < 42 ? 0 : 1)]}`];
        expect(sideOf(toy, `Head ${head / 6 + 1}:1`, true)).toBe("Front");
      }
    });
  });

  it("turns the snout of a sewn head to the front", () => {
    const seams = spans.filter((span) => /^sew Head 7:\d+-\d+ to Body (?:1 )?turn /.test(span));
    expect(seams).toHaveLength(2);
    for (const seam of seams) {
      const toy = [...body(seam.includes("Body 1 ") ? 1 : 10), "piece Head", ...BALL, seam];
      expect(sideOf(toy, "Head 1", true)).toBe("Front");
      expect(sideOf(toy, "Head 7:1")).toBe("Top");
      for (const { side, first } of lying.filter(({ side }) => ["Left", "Right"].includes(side))) {
        expect(sideOf(toy, `Head 7:${first}`, true)).toBe(side);
      }
    }
  });

  it("turns a head on the upper side of a lying body to the front", () => {
    const rows = [...prompt.matchAll(/^\| (Round 1|The last round) \| `(sew Head to [^`]+)` \| `(sew Head 7:[^`]+)` \|$/gm)];
    expect(rows.map(([, front]) => front)).toEqual(["Round 1", "The last round"]);
    for (const [, front, neck = "", snout = ""] of rows) {
      const lyingBody = ["piece Body", ...BALL, `front Body ${front === "Round 1" ? 1 : 12}`, "top Body 7:1", "piece Head"];
      const upHead = [...lyingBody, ...BALL.slice(0, 6), neck];
      expect(sideOf(upHead, "Head 1")).toBe("Top");
      for (const { side, first } of upright) expect(sideOf(upHead, `Head 7:${first}`, true)).toBe(side);

      const snoutHead = [...lyingBody, ...BALL, snout];
      expect(sideOf(snoutHead, "Head 1", true)).toBe("Front");
      expect(sideOf(snoutHead, "Head 7:1")).toBe("Top");
      for (const { side, first } of lying.filter(({ side }) => ["Left", "Right"].includes(side))) {
        expect(sideOf(snoutHead, `Head 7:${first}`, true)).toBe(side);
      }
    }
  });
});

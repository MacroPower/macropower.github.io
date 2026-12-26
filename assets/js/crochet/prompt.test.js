// Checks that the prompt for a language model teaches the notation that
// notation.js parses. Written crochet terms stand in quotes in the prompt,
// and every code span holds notation, so each one must parse.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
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

  describe("on the long side of an end", () => {
    /** Measures a piece on the front of a body, with rounds 4 to 16 of 24
     *  stitches.
     *  @param {string[]} part The lines of the piece, which is red.
     *  @param {string} place @returns {number} The width over the height. */
    const ratioOf = (part, place) => {
      const pattern = parsePattern(["piece Body", ...BALL.slice(0, 4), "5-16: sc around", "top Body 1", `front ${place}`,
        ...part, `sew Part to ${place}`].join("\n"));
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
          /follows the round on `(Body [^`]+)` and crosses the rounds on `(Body [^`]+)`/.exec(prompt) ?? [];
        expect(ratioOf(part, along)).toBeGreaterThan(1.5);
        expect(ratioOf(part, across)).toBeLessThan(1 / 1.5);
      });

      it("warns about the places that turn it either way", () => {
        const [, ...places] = /as many stitches as rounds, such as `Body (\S+)` or `Body (\S+)`/.exec(prompt) ?? [];
        expect(places).toHaveLength(2);
        for (const place of places) {
          const [, first, last = first, from, to = from] = /^(\d+)(?:-(\d+))?:(\d+)(?:-(\d+))?$/.exec(place) ?? [];
          const more = Number(last) - Number(first);
          expect(Number(to) - Number(from)).toBe(more);
          // The same place on two rounds of 24 stitches.
          const [low, high] = [4, 9].map((round) =>
            ratioOf(part, `Body ${more ? `${round}-${round + more}` : round}:${from}-${to}`));
          expect(low).toBeLessThan(1 / 1.5);
          expect(high).toBeGreaterThan(1.5);
        }
      });
    });
  });

  /** A body with an open end and the front at stitch 1.
   *  @param {number} top */
  const body = (top) => ["piece Body", ...BALL.slice(0, 6), `top Body ${top}`, "front Body 7:1"];

  it("turns a sewn head to the front", () => {
    const rows = [...prompt.matchAll(/^\| `(sew Head[^`]*)` \| (?:`(turn \d+)`|None) \|$/gm)];
    expect(rows).toHaveLength(4);
    for (const [, seam = "", step = ""] of rows) {
      const toy = [...body(seam.endsWith("Body 1") ? 1 : 10), "piece Head", ...BALL.slice(0, 6), `${seam} ${step}`];
      for (const { side, first, last } of upright) {
        // The end of the head that is not sewn is its top.
        expect(sideOf(toy, `Head 7:${seam.includes("Head 1") ? last : first}`, true)).toBe(side);
      }
    }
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

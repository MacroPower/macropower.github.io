// Checks that the prompt for a language model teaches the notation that
// notation.js parses. Written crochet terms stand in quotes in the prompt,
// and every code span holds notation, so each one must parse.
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { shapePiece } from "./geometry.js";
import { MAX_PIECES, MAX_ROUND, MAX_STITCHES, MAX_TEXT, NEEDS, parsePattern } from "./notation.js";

const prompt = readFileSync(new URL("prompt.md", import.meta.url), "utf8");

const FENCE = /^```(\w*)\n([\s\S]*?)^```$/gm;
const fences = [...prompt.matchAll(FENCE)].map(([, label = "", text = ""]) => ({ label, text }));
const patterns = fences.filter(({ label }) => label === "crochet").map(({ text }) => text);
const spans = [...new Set([...prompt.replace(FENCE, "").matchAll(/`([^`]+)`/g)].map(([, span = ""]) => span))];

const COLORS = "color red #f00\ncolor blue #00f\n";
/** The pieces that the seams in the prompt name. */
const PARTS = `${COLORS}${[
  ["Body", 36], ["Head", 36], ["Eye", 36], ["Pupil", 6], ["Arm x2", 12], ["Leg x2", 12], ["Spike x3", 6], ["Foot x4", 6],
  ["Cup", 36], ["Basket", 36], ["Bag", 40], ["Handle x2", 6], ["Wheel x4", 6],
  ["Hat", 36], ["Pumpkin", 36], ["Pot", 36], ["Cactus", 12], ["Coffee", 12],
  ["Donut", 36], ["Wreath", 12, 40], ["Ring", 6], ["Sprinkle x2", 4], ["Flower x2", 6], ["Plate", 36],
].map(([name, count, rounds = 20]) => `piece ${name}\n1: ${count} sc in mc\n2-${rounds}: sc around`).join("\n")}\n${[
  "Floor", "Top", "Wall", "End x2", "Side x2", "Lid", "CabFloor", "Roof x2", "Window", "Fin",
].map((name) => `piece ${name} panel\n1: 12 sc in ch 12\n2-10: sc across`).join("\n")}\n`;
/** The same pieces with the lines that make the sides of the toy known. */
const TOY = `${PARTS}top Body 1\nfront Body 9:1\n`;

/** @param {string} pattern */
const parses = (pattern) => parsePattern(pattern).problems.length === 0;

/** Whether a round parses after some count of stitches.
 *  @param {string} round @param {number} [number] */
function fits(round, number = 2) {
  if (number === 1) return ["", " panel"].some((option) => parses(`${COLORS}piece A${option}\n1: ${round}`));
  const even = number > 2 ? `2-${number - 1}: sc around\n` : "";
  return Array.from({ length: 60 }, (_, i) => i + 1)
    .some((count) => parses(`${COLORS}piece A\n1: ${count} sc in mc\n${even}${number}: ${round}`));
}

/** Whether a code span is notation, as a line or as a part of one.
 *  @param {string} span */
function isNotation(span) {
  const [, number, round = ""] = /^(?:Rnd )?(\d+)(?:-\d+)?: (.*)$/.exec(span) ?? [];
  if (number) return fits(round, Number(number));
  if (span.startsWith("piece ")) return ["mc", "ch 6"].some((start) => parses(`${COLORS}${span}\n1: 6 sc in ${start}`));
  return [
    () => parses(`${PARTS}${span}`),
    () => fits(span),
    () => fits(`${span} sc around`),
    () => fits(`sc ${span}`),
    () => ["mc", "ch 6"].some((start) => parses(`${COLORS}piece A ${span}\n1: 6 sc in ${start}`)),
    () => parses(`${TOY}${span}`),
    () => parses(`${TOY}sew Head to Body ${span}`),
    () => parses(`${TOY.replace("Handle x2", "Handle")}${span}`),
    // Two places that are apart need two copies, and two such pairs need four.
    ...["Pupil", "Arm", "Foot"].flatMap((name) => [
      () => parses(`${TOY}sew ${name} to ${span}`),
      () => parses(`${TOY}sew ${name} to Body ${span}`),
    ]),
  ].some((test) => test());
}

describe("the prompt", () => {
  it("holds complete patterns without a problem", () => {
    expect(patterns.length).toBeGreaterThan(0);
    for (const pattern of patterns) {
      expect(parsePattern(pattern).problems).toEqual([]);
      expect(assemble(parsePattern(pattern))?.problems).toEqual([]);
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

  it.each(["tr", "hdc2tog", "6 sc around", "(sc, inc) * 6", "sew Arm to Body", "Body 21", "Body 5:top", "Body 5:left 2", "sideways 20", "stuff 120%"])(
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

  /** The rounds of a ball that starts with a magic circle. Its increases
   *  turn stitch 1 away from the stitch 1 of other rounds. */
  const BALL = [
    "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5-14: sc around", "15: (2 sc, dec) x6",
    "16: (sc, dec) x6",
  ];
  const LIMB = ["1: 6 sc in mc", "2: inc x6", "3-8: sc around"];
  const SPOT = ["piece Spot @#f00", "1: 6 sc in mc"];
  const UPRIGHT = ["piece Body", ...BALL, "top Body 16", "front Body 9:4"];
  const LYING = ["piece Body", ...BALL, "front Body 1", "top Body 9:4"];

  /** Finds where the stitches in one yarn lie, from the middle of the ones
   *  in another yarn.
   *  @param {string[]} lines @param {string} color @param {string} [from]
   *  @returns {number[]} The offset to the right, up, and to the front. */
  const offsetOf = (lines, color, from = "#e8dcc8") => {
    const pattern = parsePattern(lines.join("\n"));
    expect(pattern.problems).toEqual([]);
    const model = assemble(pattern);
    if (!model) throw new Error("The toy has no model.");
    expect(model.problems).toEqual([]);
    /** @param {string} yarn @param {number} axis */
    const middle = (yarn, axis) => {
      const feet = model.colors.flatMap((c, i) => c === yarn ? [model.stitches[16 * i + 12 + axis] ?? 0] : []);
      return feet.reduce((sum, x) => sum + x, 0) / feet.length;
    };
    return [0, 1, 2].map((axis) => middle(color, axis) - middle(from, axis));
  };

  /** The rounds of a piece with a blue start and a red end. Its rounds have
   *  36 stitches from the first widest one to the last, and fewer on both
   *  sides of them.
   *  @param {string} first @param {string} last */
  const widestAt = (first, last) => {
    const [low, high] = [Number(first), Number(last)];
    return ["1: @#00f 6 sc in mc", "2: @#0f0 inc x6", "3: (sc, inc) x6", `4-${low - 3}: sc around`,
      `${low - 2}: (2 sc, inc) x6`, `${low - 1}: (3 sc, inc) x6`, `${low}: (4 sc, inc) x6`, `${low + 1}-${high}: sc around`,
      `${high + 1}: (4 sc, dec) x6`, `${high + 2}: (3 sc, dec) x6`, `${high + 3}: (2 sc, dec) x6`,
      `${high + 4}: (sc, dec) x6`, `${high + 5}: @#f00 dec x6`];
  };

  /** Checks that the blue start of a piece points to the front, level with
   *  its red end.
   *  @param {string[]} lines @param {string} label */
  const expectLevel = (lines, label) => {
    const [x = 0, y = 0, z = 0] = offsetOf(lines, "#0000ff", "#ff0000");
    expect(z, label).toBeGreaterThan(8);
    expect(Math.abs(x), label).toBeLessThan(0.5);
    const tilt = (Math.atan2(y, z) * 180) / Math.PI;
    expect(Math.abs(tilt), `${label} tilts the piece by ${tilt} degrees`).toBeLessThan(5);
  };

  /** Splits a cell of a table into its places, each with its piece.
   *  @param {string} cell */
  const placesOf = (cell) => {
    const [first = "", ...rest] = cell.replaceAll("`", "").split(", ");
    return [first, ...rest.map((place) => `${first.split(" ")[0]} ${place}`)];
  };

  it("asks for a top line and a front line in every pattern", () => {
    expect(prompt).toContain("Write one top line and one front line in every pattern, also in one without a seam.");
    expect(prompt).toContain("The pattern must have a top line and a front line.");
    for (const pattern of patterns) {
      const { top, front } = parsePattern(pattern);
      expect(top).not.toBeNull();
      expect(front).not.toBeNull();
    }
  });

  it("keeps a lying piece level", () => {
    const [, first = "", last = "", front = "", top = ""] =
      /With rounds (\d+) to (\d+) as the widest rounds, write `(front Body 1)` and `(top Body [^`]+)`\./.exec(prompt) ?? [];
    const [, both = "", from = "", to = ""] =
      /in the top line of a lying piece, as in `(top Body [^`]+)` for the widest rounds (\d+) to (\d+)\./.exec(prompt) ?? [];
    expectLevel(["piece Body", ...widestAt(first, last), front, top], top);
    expectLevel(["piece Body", ...widestAt(from, to), front, both], both);
  });

  /** Finds the red stitches of a ball that has them in its widest rounds.
   *  @param {string[]} ball @param {number} count The stitches of a widest round.
   *  @param {number} first @param {number} last @param {string[]} lines */
  const partOf = (ball, count, first, last, lines) => {
    const part = `${first - 1} sc, @#f00 ${last - first + 1} sc, @#0f0 ${count - last} sc`;
    return offsetOf(["piece Body @#0f0", ...ball.map((line) => line.replace("sc around", part)), ...lines], "#ff0000", "#00ff00");
  };

  it("turns a face in another color to the front or up", () => {
    const [, front = "", start = "", end = ""] =
      /When an upright piece has a face or a belly in another color, name the stitches of that part, as in `(front Body \d+:(\d+)-(\d+))`\./.exec(prompt) ?? [];
    const [x = 0, , z = 0] = partOf(BALL, 24, Number(start), Number(end), ["top Body 16", front]);
    expect(z).toBeGreaterThan(3);
    expect(Math.abs(x)).toBeLessThan(0.5);
    const [, top = "", first = "", last = ""] =
      /When a lying piece has a face in another color, name the stitches of that part in the top line, as in `(top Head \d+:(\d+)-(\d+))`\./.exec(prompt) ?? [];
    const [side = 0, up = 0] = partOf(BALL, 24, Number(first), Number(last), ["front Body 1", top.replace("Head", "Body")]);
    expect(up).toBeGreaterThan(3);
    expect(Math.abs(side)).toBeLessThan(0.5);
  });

  it("turns the belly of a lying piece down", () => {
    expect(prompt).toContain("Add half of the count of the round, rounded down, to the first and the last stitch of the belly. When a result is higher than the count, subtract the count from it.");
    /** @param {number} count @param {number} stitch */
    const opposite = (count, stitch) => {
      const result = stitch + Math.floor(count / 2);
      return result > count ? result - count : result;
    };
    const [, first = "", last = "", round, top = ""] =
      /With the belly in stitches (\d+) to (\d+) of round (\d+), which has 24 stitches, write `(top Body [^`]+)`\./.exec(prompt) ?? [];
    expect(top).toBe(`top Body ${round}:${opposite(24, Number(first))}-${opposite(24, Number(last))}`);
    const [side = 0, up = 0] = partOf(BALL, 24, Number(first), Number(last), ["front Body 1", top]);
    expect(up).toBeLessThan(-3);
    expect(Math.abs(side)).toBeLessThan(0.5);
    // Half of an odd count is not a stitch number, so the belly is half a stitch off.
    const odd = ["1: 9 sc in mc", "2: inc x9", "3: (sc, inc) x9", "4-14: sc around", "15: (sc, dec) x9", "16: dec x9"];
    const [aside = 0, height = 0] = partOf(odd, 27, 10, 15, ["front Body 1", `top Body 9:${opposite(27, 10)}-${opposite(27, 15)}`]);
    expect(height).toBeLessThan(-3);
    expect(Math.abs(aside)).toBeLessThan(1);
  });

  it("names every side", () => {
    const [, list = ""] = /^The sides are (.+?)\. They are the sides of the finished object as the viewer sees it/m.exec(prompt) ?? [];
    expect([...list.matchAll(/`(\w+)`/g)].map(([, side]) => side)).toEqual(Object.keys(NEEDS));
  });

  it("gives each part of an object its place", () => {
    const [, table = ""] = /^\| Written pattern \| Upright piece \| Lying piece \|\n.*\n((?:\|.*\n)+)/m.exec(prompt) ?? [];
    const rows = [...table.matchAll(/^\| ("[^|]+") \| ([^|]+) \| ([^|]+) \|$/gm)].map(([, name = "", upright = "", lying = ""]) =>
      ({ name, upright: placesOf(upright), lying: placesOf(lying) }));
    expect(rows).toHaveLength(6);
    /** The axis and the sign of the side that the places of a row lie on.
     *  @type {Record<string, [upright: [number, number], lying: [number, number]]>} */
    const goals = { eyes: [[2, 1], [1, 1]], nose: [[2, 1], [2, 1]], legs: [[2, 1], [1, -1]], tail: [[2, -1], [2, -1]], leaf: [[1, 1], [1, 1]] };
    for (const { name, upright, lying } of rows) {
      for (const [i, places] of [upright, lying].entries()) {
        // The table names the sides of a head and of a body, and both work
        // on the main piece.
        const lines = (i === 0 ? UPRIGHT : LYING).map((line) => line.replace("Body", places[0]?.split(" ")[0] ?? ""));
        /** @param {string} place @param {string} first @param {string} second */
        const pair = (place, first, second) =>
          offsetOf([...lines, `piece Spot x2 ${first} ${second}`, "1: 4 sc in mc", `sew Spot to ${place}`], "#ff0000");
        if (name.startsWith('"ears')) {
          const [left, right] = places.map((place) => offsetOf([...lines, ...SPOT, `sew Spot to ${place}`], "#ff0000"));
          expect(left?.[0]).toBeLessThan(-3);
          expect(right?.[0]).toBeCloseTo(-(left?.[0] ?? 0), 0);
          continue;
        }
        const [, goal] = Object.entries(goals).find(([part]) => name.includes(part)) ?? [];
        const [axis, sign] = goal?.[i] ?? [0, 0];
        for (const place of places) {
          const spots = place.endsWith("apart")
            ? [pair(place, "@#f00", "@#00f"), pair(place, "@#00f", "@#f00")]
            : [offsetOf([...lines, ...SPOT, `sew Spot to ${place}`], "#ff0000")];
          for (const spot of spots) expect((spot[axis] ?? 0) * sign, `${name} at ${place}`).toBeGreaterThan(1.5);
          expect(spots.reduce((sum, [x = 0]) => sum + x, 0), `${name} at ${place}`).toBeCloseTo(0, 0);
          if (spots.length > 1) expect(spots[0]?.[0]).toBeLessThan(-1);
        }
      }
    }
  });

  it("tells which sides a piece does not have", () => {
    const [, upright = "", lying = "", arm = ""] =
      /An upright piece does not have the sides ([^.]+)\.[\s\S]+?A lying piece does not have the sides ([^.]+)\.[\s\S]+?An arm that points to the left or to the right does not have the sides ([^.]+)\./.exec(prompt) ?? [];
    const limb = ["piece Arm", ...LIMB, "sew Arm to Body 9:left"];
    for (const [sides, lines, name] of /** @type {const} */ ([[upright, UPRIGHT, "Body"], [lying, LYING, "Body"], [arm, [...UPRIGHT, ...limb], "Arm"]])) {
      const missing = Object.keys(NEEDS).filter((side) =>
        assemble(parsePattern([...lines, ...SPOT, `sew Spot to ${name} 5:${side}`].join("\n")))?.problems.length);
      expect([...sides.matchAll(/`(\w+)`/g)].map(([, side]) => side)).toEqual(missing);
    }
  });

  it("names the middle of a long side on a piece that starts from a chain", () => {
    const [, count, front = ""] = /With (\d+) stitches, write `(front Body 1:\d+)`/.exec(prompt) ?? [];
    const stitch = Number(front.split(":")[1]);
    expect(stitch).toBe(1 + Number(count) / 4);
    const body = ["piece Body", `1: ${count} sc in ch ${Number(count) / 2}`, "2-9: sc around", "top Body 1", front];
    // The left side and the right side are then the two ends of the chain.
    for (const [side, sign] of /** @type {const} */ ([["left", -1], ["right", 1]])) {
      const [x = 0, , z = 0] = offsetOf([...body, ...SPOT, `sew Spot to Body 5:${side}`], "#ff0000");
      expect(x * sign).toBeGreaterThan(5);
      expect(Math.abs(z)).toBeLessThan(0.5);
    }
    const [, legs = ""] = /the legs sewn to the two ends of its round 1, as in `(sew Leg to Body [^`]+)`/.exec(prompt) ?? [];
    const [x = 0, y = 0] = offsetOf([...body.slice(0, -2), "top Body", front, "piece Leg x2 @#f00 @#00f", ...LIMB, legs], "#ff0000");
    expect(x).toBeLessThan(-5);
    expect(y).toBeLessThan(-3);
  });

  describe("on a box", () => {
    const YARNS = ["#ff0000", "#0000ff"];
    /** The panels that the steps name, on a floor with 10 rows. */
    const box = ["piece Floor panel", "1: 12 sc in ch 12", "2-10: sc across"];
    /** @param {string} name @param {number} stitches */
    const pair = (name, stitches) =>
      [`piece ${name} x2 ${YARNS.map((yarn) => `@${yarn}`).join(" ")} panel`, `1: ${stitches} sc in ch ${stitches}`, "2-8: sc across"];
    const [, top = "", front = ""] = /Name a middle row as the top and row 1 as the front, as in `(top Floor \d+)` and `(front Floor 1)`\./.exec(prompt) ?? [];
    const [, ends = "", sides = ""] =
      /On a floor with 10 rows, `(sew End [^`]+)` adds the front wall and the back wall, and `(sew Side [^`]+)` adds the left wall and the right wall\./.exec(prompt) ?? [];

    it("stands each wall on its edge", () => {
      for (const [lines, axis, first] of /** @type {const} */ ([[[...pair("End", 12), ends], 2, 1], [[...pair("Side", 10), sides], 0, -1]])) {
        for (const [yarn, sign] of /** @type {const} */ ([["#ff0000", first], ["#0000ff", -first]])) {
          const offset = offsetOf([...box, top, front, ...lines], yarn);
          expect((offset[axis] ?? 0) * sign).toBeGreaterThan(4);
          expect(offset[1]).toBeGreaterThan(3);
        }
      }
    });

    it("folds the lid over the box", () => {
      const [, lid = ""] = /Fold the lid from the upper edge of the front wall to the back, as in `(sew Lid [^`]+)`\./.exec(prompt) ?? [];
      const lines = [...box, top, front, ...pair("End", 12).map((line) => line.replace(/ @#\w+/g, "")), ends];
      const offset = offsetOf([...lines, "piece Lid @#0f0 panel", ...box.slice(1), lid], "#00ff00");
      expect(offset[1]).toBeGreaterThan(3);
      expect(Math.abs(offset[2] ?? NaN)).toBeLessThan(0.7);
    });

    it("leans the two halves of a roof against each other", () => {
      const [, roof = ""] = /A sloping roof leans from the upper edge of a wall, as in `(sew Roof [^`]+)`\./.exec(prompt) ?? [];
      const lines = [...box, top, front, ...pair("Side", 10).map((line) => line.replace(/ @#\w+/g, "")), sides, ...pair("Roof", 10), roof];
      const [left, right] = YARNS.map((yarn) => offsetOf(lines, yarn));
      expect(left?.[0]).toBeLessThan(-2);
      expect(right?.[0]).toBeGreaterThan(2);
      expect(left?.[1]).toBeCloseTo(right?.[1] ?? NaN, 1);
    });
  });

  const GREEN = "#00ff00";

  describe("on a handle", () => {
    /** Reads the two seams of a row.
     *  @param {string} row */
    const seamsOf = (row) => new RegExp(`^\\| ${row} \\| \`(sew [^\`]+)\` \\| \`(sew [^\`]+)\` \\|$`, "m").exec(prompt)?.slice(1) ?? [];
    /** An open tube of 20 rounds that stands on its round 1.
     *  @param {string} name @param {number} count */
    const tube = (name, count) => [`piece ${name}`, `1: ${count} sc in mc`, "2-20: sc around", `top ${name} 20`, `front ${name} 12:1`];
    /** @param {number} rounds */
    const handle = (rounds) => ["piece Handle @#f00 stuff 0%", "1: 6 sc in mc", `2-${rounds}: sc around`];

    it("bends it to the side of a mug", () => {
      const seams = seamsOf("The handle of a mug");
      expect(seams).toHaveLength(2);
      const [upper = 0, lower = 0] = seams.map((seam) => Number(/ (\d+):/.exec(seam)?.[1]));
      expect(prompt).toContain("about one and a half times as many rounds as lie between its two places");
      const [x = 0, y = 0, z = 0] = offsetOf([...tube("Cup", 36), ...handle(1.5 * (upper - lower)), ...seams], "#ff0000");
      expect(x).toBeGreaterThan(36 / (2 * Math.PI) + 1);
      expect(y).toBeCloseTo(((upper + lower) / 2 - 10.5) * 0.93, 0);
      expect(z).toBeCloseTo(0, 0);
    });

    it("bends it over a basket", () => {
      expect(prompt).toContain("A handle over an opening of N stitches needs about 2 N / 3 rounds.");
      const seams = seamsOf("A handle over the opening of a basket");
      expect(seams).toHaveLength(2);
      const over = [...tube("Basket", 36), ...handle((2 * 36) / 3)];
      const [x = 0, y = 0, z = 0] = offsetOf([...over, ...seams], "#ff0000");
      expect(x).toBeCloseTo(0, 0);
      expect(z).toBeCloseTo(0, 0);
      // The basket ends 9 stitches above its middle, and most of the handle
      // is higher.
      expect(y).toBeGreaterThan(11);
      expect(prompt).toContain("such as `down` under the bottom");
      expect(offsetOf([...tube("Basket", 36), ...handle(60), ...seams.map((seam) => `${seam} down`)], "#ff0000")[1]).toBeLessThan(0);
    });

    it("counts the stitches for the handles of a bag", () => {
      const [, count, ...seams] =
        /When the last round has (\d+) stitches and stitch 1 faces the front, write `([^`]+)` and `([^`]+)` for the handle at the front, and `([^`]+)` and `([^`]+)`/.exec(prompt) ?? [];
      expect(seams).toHaveLength(4);
      const lines = [...tube("Bag", Number(count)), "piece Handle x2 @#f00 @#00f stuff 0%", "1: 6 sc in mc", "2-24: sc around", ...seams];
      const [front, back] = ["#ff0000", "#0000ff"].map((color) => offsetOf(lines, color));
      expect(front?.[2]).toBeGreaterThan(4);
      expect(back?.[2]).toBeLessThan(-4);
      for (const [x = 0, y = 0] of [front ?? [], back ?? []]) {
        expect(x).toBeCloseTo(0, 0);
        expect(y).toBeGreaterThan(11);
      }
    });
  });

  describe("on a ring", () => {
    /** Reads the top line and the front line of a row.
     *  @param {string} name */
    const linesOf = (name) => new RegExp(`\\| \`(top ${name} [^\`]+)\` and \`(front ${name} [^\`]+)\` \\|$`, "m").exec(prompt)?.slice(1) ?? [];
    const close = (/** @type {string} */ name) => {
      expect(prompt).toContain(`\`sew ${name} to ${name} 1\``);
      return `sew ${name} to ${name} 1`;
    };

    const [, first, last, icingUp = ""] = /For icing in rounds (\d+) to (\d+), write `(top Donut \d+)`/.exec(prompt) ?? [];
    /** A donut with red icing in its later rounds. */
    const iced = ["piece Donut", "1: 36 sc in mc", "2: (5 sc, inc) x6", "3: (6 sc, inc) x6", "4: (7 sc, inc) x6", "5: (8 sc, inc) x6",
      `6-${Number(first) - 1}: sc around`, `${first}: @#f00 sc around`, `${Number(first) + 1}-14: sc around`, "15: (8 sc, dec) x6",
      "16: (7 sc, dec) x6", "17: (6 sc, dec) x6", `${last}: (5 sc, dec) x6`];

    it("turns the icing of a donut up", () => {
      const lines = linesOf("Donut");
      expect(lines[0]).toBe(icingUp);
      const donut = [...iced, close("Donut"), ...lines];
      const [x = 0, y = 0, z = 0] = offsetOf(donut, "#ff0000");
      expect(y).toBeGreaterThan(2);
      expect(Math.hypot(x, z)).toBeLessThan(0.1);
      const [, seam = ""] = /as in `(sew Sprinkle to Donut [^`]+)`/.exec(prompt) ?? [];
      const sprinkles = [...donut, "piece Sprinkle x2 @#0f0 @#00f", "1: 4 sc in mc", seam];
      const [front, back] = ["#00ff00", "#0000ff"].map((color) => offsetOf(sprinkles, color));
      expect(front?.[2]).toBeGreaterThan(6);
      expect(back?.[2]).toBeLessThan(-6);
      // The sprinkles lie on the icing.
      for (const spot of [front, back]) expect(spot?.[1]).toBeGreaterThan(y + 0.5);
    });

    it("sews a donut to a plate with its icing away from the plate", () => {
      const [, later = ""] = /For icing in rounds 10 to 18, write `(sew Donut [^`]+)`/.exec(prompt) ?? [];
      const [, earlier = ""] = /For icing in rounds 1 to 9, write `(sew Donut [^`]+)`/.exec(prompt) ?? [];
      const plate = ["piece Plate @#00f stuff 0%", "1: 6 sc in mc", "2: inc x6", ...[1, 2, 3, 4, 5, 6, 7, 8].map((n) => `${n + 2}: (${n} sc, inc) x6`),
        "top Plate 1", "front Plate 9:1"];
      // The first and the last round of this donut lie on the same side.
      const walled = ["piece Donut", "1: 36 sc in mc", "2-4: sc around", "5: (5 sc, inc) x6", "6: (6 sc, inc) x6", "7: (7 sc, inc) x6",
        "8: (8 sc, inc) x6", "9: sc around", "10: @#f00 sc around", ...iced.slice(-5)];
      // The later rounds are red, so the seam for icing in the earlier rounds
      // turns the red side down.
      for (const donut of [iced, walled]) {
        for (const [seam, sign] of /** @type {const} */ ([[later, 1], [earlier, -1]])) {
          const lines = [...plate, ...donut, close("Donut"), seam];
          expect(sign * (offsetOf(lines, "#ff0000")[1] ?? NaN)).toBeGreaterThan(1);
        }
      }
    });

    it("hangs a wreath or lays it down", () => {
      const [, rounds, seam = ""] = /With (\d+) rounds, `(sew Flower to Wreath [^`]+)` puts one flower at the top and one at the bottom/.exec(prompt) ?? [];
      const [, ...lying] = /that lies on a table, write `(top Wreath [^`]+)` and `(front Wreath [^`]+)`/.exec(prompt) ?? [];
      const wreath = ["piece Wreath", "1: 12 sc in mc", `2-${rounds}: sc around`, "sew Wreath to Wreath 1", "piece Flower x2 @#f00 @#00f", "1: 6 sc in mc"];
      const radius = (0.93 * Number(rounds)) / (2 * Math.PI);
      const [top = [], bottom = []] = ["#ff0000", "#0000ff"].map((color) => offsetOf([...wreath, seam, ...linesOf("Wreath")], color));
      expect(top[1]).toBeGreaterThan(radius - 1);
      expect(bottom[1]).toBeLessThan(1 - radius);
      for (const [x = 0, , z] of [top, bottom]) {
        expect(Math.abs(x)).toBeLessThan(1);
        expect(z).toBeGreaterThan(1.5);
      }
      const flower = "sew Flower to Wreath 1:up, 21:up";
      const [near = [], far = []] = ["#ff0000", "#0000ff"].map((color) => offsetOf([...wreath, flower, ...lying], color));
      expect(near[2]).toBeGreaterThan(radius - 1);
      expect(far[2]).toBeLessThan(1 - radius);
      for (const [, y] of [near, far]) expect(y).toBeGreaterThan(1.5);
    });

    it("shows the hole of a ring on another piece", () => {
      const [, seam = ""] = /needs a second seam for that, such as `(sew Ring to Head 1 [^`]+)`/.exec(prompt) ?? [];
      const lines = ["piece Head", ...BALL, "top Head 1", "front Head 9:4", "piece Ring @#f00", "1: 6 sc in mc", "2-30: @#00f sc around", "sew Ring to Ring 1", seam];
      // The ring attaches at its round 1, so its other rounds are above that.
      const [x = 0, y = 0, z = 0] = offsetOf(lines, "#0000ff", "#ff0000");
      expect(y).toBeGreaterThan(3);
      expect(Math.hypot(x, z)).toBeLessThan(1);
      const { stitches = [], colors = [] } = assemble(parsePattern(lines.join("\n"))) ?? {};
      const [width = 0, depth = 0] = [0, 2].map((axis) => {
        const feet = colors.flatMap((color, i) => color === "#0000ff" ? [stitches[16 * i + 12 + axis] ?? 0] : []);
        return Math.max(...feet) - Math.min(...feet);
      });
      expect(width).toBeGreaterThan(3 * depth);
    });
  });

  describe("on a sewn head", () => {
    /** Reads the seam of a row.
     *  @param {string} row */
    const seamOf = (row) => new RegExp(`^\\| ${row}[^|]* \\| \`(sew Head [^\`]+)\` \\|$`, "m").exec(prompt)?.[1] ?? "";

    /** The seams of a head that does not need a turn, each with its body. */
    const plain = () => {
      const [, seam = "", lying = ""] = /Write `(sew Head to Body)`, or `(sew Head to Body [^`]+)` on a lying body/.exec(prompt) ?? [];
      expect(lying).not.toBe("");
      return /** @type {const} */ ([[UPRIGHT, seam], [LYING, lying]]);
    };

    it("stands upright", () => {
      // The start of the head is its crown, and its last round is the neck.
      const head = ["piece Head", "1: @#00f 6 sc in mc", "2: @#0f0 inc x6", ...BALL.slice(2, -1), "16: @#f00 (sc, dec) x6"];
      for (const [body, line] of plain()) {
        const [x = 0, y = 0, z = 0] = offsetOf([...body, ...head, line], "#0000ff", "#ff0000");
        const lean = (Math.atan2(Math.hypot(x, z), y) * 180) / Math.PI;
        expect(lean, `${line} leans the head by ${lean} degrees`).toBeLessThan(10);
      }
    });

    it("does not need a turn for the sides", () => {
      for (const [body, line] of plain()) {
        for (const [side, axis, sign] of /** @type {const} */ ([["front", 2, 1], ["left", 0, -1], ["right", 0, 1]])) {
          const offset = offsetOf([...body, "piece Head @#0f0", ...BALL, line, ...SPOT, `sew Spot to Head 9:${side}`], "#ff0000", GREEN);
          expect((offset[axis] ?? 0) * sign).toBeGreaterThan(3);
        }
      }
    });

    it("turns the face in another color to the front", () => {
      const seam = seamOf("It is upright and has a face in another color");
      const [, first = "", last = ""] = /turn Head 8:(\d+)-(\d+) front$/.exec(seam) ?? [];
      const face = `5-14: ${Number(first) - 1} sc, @#f00 ${Number(last) - Number(first) + 1} sc, @#0f0 ${24 - Number(last)} sc`;
      const [x = 0, , z = 0] = offsetOf([...UPRIGHT, "piece Head @#0f0", ...BALL.map((line) => line.startsWith("5-14") ? face : line), seam], "#ff0000", GREEN);
      expect(z).toBeGreaterThan(3);
      expect(Math.abs(x)).toBeLessThan(0.5);
    });

    it("turns the long side of a head around a chain to the front", () => {
      const seam = seamOf("It starts from a chain, such as with 24 stitches in round 1,");
      expect(seam).toMatch(new RegExp(` turn Head 1:${1 + 24 / 4} front$`));
      const model = assemble(parsePattern([...UPRIGHT, "piece Head @#0f0", "1: 24 sc in ch 12", "2-8: sc around", seam].join("\n")));
      expect(model?.problems).toEqual([]);
      const [width = 0, depth = 0] = [0, 2].map((axis) => {
        const feet = model?.colors.flatMap((c, i) => c === GREEN ? [model.stitches[16 * i + 12 + axis] ?? 0] : []) ?? [];
        return Math.max(...feet) - Math.min(...feet);
      });
      expect(width).toBeGreaterThan(1.3 * depth);
    });

    it("turns the snout level to the front", () => {
      const [, first = "", last = "", seam = ""] =
        /^\| It starts at the snout, such as with rounds (\d+) to (\d+) as its widest rounds \| `(sew Head [^`]+)` \|$/m.exec(prompt) ?? [];
      const [, lying = ""] = /On a lying body, add `up` to keep the head level, as in `(sew Head [^`]+)`/.exec(prompt) ?? [];
      const [, both = "", from = "", to = ""] = /name both, as in `(Head [^`]+)` for the widest rounds (\d+) to (\d+)\./.exec(prompt) ?? [];
      const swap = (/** @type {string} */ line) => line.replace(/Head \S+/, both);
      for (const [body, line, head] of /** @type {const} */ ([
        [UPRIGHT, seam, widestAt(first, last)], [LYING, lying, widestAt(first, last)],
        [UPRIGHT, swap(seam), widestAt(from, to)], [LYING, swap(lying), widestAt(from, to)],
      ])) expectLevel([...body, "piece Head", ...head, line], line);
    });

    it("puts the sewn stitch of a snout head on its lower side", () => {
      const [, lying = ""] = /as in `(sew Head [^`]+ up turn Head 1 front)`/.exec(prompt) ?? [];
      for (const [body, line] of /** @type {const} */ ([[UPRIGHT, seamOf("It starts at the snout")], [LYING, lying]])) {
        const head = [...body, "piece Head @#0f0", ...BALL, "17: dec x6", line];
        expect(offsetOf([...head, ...SPOT, "sew Spot to Head 8:up"], "#ff0000")[1]).toBeGreaterThan(8);
      }
    });

    /** Finds how far the red part of a snout head is to the right and up, on
     *  an upright body and on a lying one. The part is in all of the widest
     *  rounds, or only near the snout.
     *  @param {number} first @param {number} last The stitches of the part.
     *  @param {string} seam The seam on the upright body. */
    const snoutPart = (first, last, seam) => {
      const [place = ""] = /Head \S+/.exec(seam) ?? [];
      const [, lying = ""] = /On a lying body, add `up` to keep the head level, as in `(sew Head [^`]+)`/.exec(prompt) ?? [];
      const part = `${first - 1} sc, @#f00 ${last - first + 1} sc, @#0f0 ${24 - last} sc`;
      return [[`5-14: ${part}`], [`5-6: ${part}`, "7-14: sc around"]].flatMap((rounds) => {
        const head = ["piece Head @#0f0", ...BALL.flatMap((line) => line.startsWith("5-14") ? rounds : line), "17: dec x6"];
        return /** @type {const} */ ([[UPRIGHT, seam], [LYING, lying.replace(/Head \S+/, place)]]).map(([body, line]) => {
          const [x = 0, y = 0] = offsetOf([...body, ...head, line], "#ff0000", GREEN);
          return { x, y, label: `${line} with ${rounds[0]}` };
        });
      });
    };

    /** The rows on the parts in another color, each with the stitches of the
     *  part, its round, its result, and its seam.
     *  @param {string} part */
    const rowsOf = (part) => [...prompt.matchAll(new RegExp(
      `^\\| ${part} in stitches (\\d+) to (\\d+) of round (\\d+) \\| ([^|]+) \\| \`(sew (Head [^ \`]+) to Body turn Head 1 front)\` \\|$`, "gm"))]
      .map(([, first, last, round, result = "", seam = "", place = ""]) =>
        ({ first: Number(first), last: Number(last), round: Number(round), result, seam, place }));

    /** Follows the steps of the prompt.
     *  @param {{ first: number, last: number }} part @param {boolean} up
     *  @param {number} count The stitches of the round that the seam names.
     *  @param {number} [own] The stitches of the round of the part.
     *  @returns {{ result: string, place: string }} */
    const follow = ({ first, last }, up, count, own = count) => {
      const middle = (((first + last + (last < first ? own : 0)) / 2) * count) / own;
      const result = middle + (up ? Math.floor(count / 2) : 0);
      const stitches = [...new Set(result % 1 === 0.5 ? [result - 0.5, result + 0.5] : [Math.round(result)])];
      return {
        result: String(Math.round(result * 10) / 10),
        place: `Head 10:${stitches.map((stitch) => stitch > count ? stitch - count : stitch).join("-")}`,
      };
    };

    it("tells how to find the stitch for a part in another color", () => {
      for (const step of [
        "1. Look at the part in the round that you sew. Only when the part is not in that round, look at it in one of its own rounds. Take the middle of the first and the last stitch of the part there. When the part runs past the end of the round, add the count of that round to the last stitch before you take the middle.",
        "2. When you looked at another round, multiply the middle by the count of the round that you sew. Then divide the result by the count of the round that you looked at.",
        "faces up, so add half of the count of the round that you sew, rounded down.",
        "4. Round the result to a whole number. When it is halfway between two stitches, name both. When a stitch number is higher than the count of the round that you sew, subtract that count from it.",
      ]) expect(prompt).toContain(step);
      const [, same, own, count] =
        /The head in the first two rows has (\d+) stitches in round 10\. The head in the other rows has (\d+) stitches in round 4 and (\d+) stitches in round 10\./.exec(prompt) ?? [];
      const rows = ["Underside", "Face", "Chin", "Blaze"].flatMap((part) => rowsOf(part).map((row) => ({ ...row, part })));
      expect(rows).toHaveLength(5);
      for (const { part, result, place, ...row } of rows) {
        const up = part === "Face" || part === "Blaze";
        const goal = row.round === 10 ? follow(row, up, Number(same)) : follow(row, up, Number(count), Number(own));
        expect({ result: result.split(" = ").at(-1), place }, `${part} in stitches ${row.first} to ${row.last}`).toEqual(goal);
      }
    });

    it.each(/** @type {const} */ ([["Underside", -1], ["Face", 1]]))("turns the %s of a snout head to its side", (part, sign) => {
      const rows = rowsOf(part);
      expect(rows).toHaveLength(1);
      for (const { first, last, seam } of rows) {
        for (const { x, y, label } of snoutPart(first, last, seam)) {
          expect(y * sign, label).toBeGreaterThan(3);
          expect(Math.abs(x), label).toBeLessThan(0.5);
        }
      }
    });

    it("measures a chin in the round of the seam when the increases are uneven", () => {
      // The chin is in rounds 4 to 14, and rounds 5 and 6 increase only before
      // it. So its middle is in another direction in round 4 than in round 10.
      const head = [
        "piece Head @#0f0", ...BALL.slice(0, 3), "4: 6 sc, @#f00 6 sc, @#0f0 6 sc", "5: 6 inc, @#f00 6 sc, @#0f0 6 sc",
        "6: (sc, inc) x6, @#f00 6 sc, @#0f0 6 sc", "7-14: 18 sc, @#f00 6 sc, @#0f0 6 sc",
        "15: (3 sc, dec) x6", "16: (2 sc, dec) x6", "17: (sc, dec) x6", "18: dec x6",
      ];
      const turned = (/** @type {{ place: string }} */ { place }) =>
        offsetOf([...UPRIGHT, ...head, `sew ${place} to Body turn Head 1 front`], "#ff0000", GREEN);
      const [x = 0, y = 0] = turned(follow({ first: 19, last: 24 }, false, 30));
      expect(y).toBeLessThan(-3);
      expect(Math.abs(x)).toBeLessThan(0.5);
      expect(turned(follow({ first: 7, last: 12 }, false, 30, 18))[0]).toBeGreaterThan(3);
    });

    it("turns a chin down and a blaze up outside the widest rounds of a snout head", () => {
      const rows = [...rowsOf("Chin").map((row) => ({ ...row, sign: -1 })), ...rowsOf("Blaze").map((row) => ({ ...row, sign: 1 }))];
      expect(rows).toHaveLength(3);
      const [, lying = ""] = /On a lying body, add `up` to keep the head level, as in `(sew Head [^`]+)`/.exec(prompt) ?? [];
      for (const { first, last, round, seam, place, sign } of rows) {
        // The second chin runs past the end of its round, which has 18 stitches.
        const part = first < last
          ? `${first - 1} sc, @#f00 ${last - first + 1} sc, @#0f0 ${18 - last} sc`
          : `@#f00 ${last} sc, @#0f0 ${first - last - 1} sc, @#f00 ${18 - first + 1} sc`;
        // Rounds 6 to 14 are the widest ones, with 30 stitches.
        const head = [
          "piece Head @#0f0", ...BALL.slice(0, 3), `${round}: ${part}`, "5: @#0f0 (2 sc, inc) x6", "6: (3 sc, inc) x6", "7-14: sc around (30)",
          "15: (3 sc, dec) x6", "16: (2 sc, dec) x6", "17: (sc, dec) x6", "18: dec x6",
        ];
        for (const [body, line] of /** @type {const} */ ([[UPRIGHT, seam], [LYING, lying.replace(/Head \S+/, place)]])) {
          const [x = 0, y = 0] = offsetOf([...body, ...head, line], "#ff0000", GREEN);
          expect(y * sign, `${line} with ${part}`).toBeGreaterThan(1.5);
          expect(Math.abs(x), `${line} with ${part}`).toBeLessThan(1);
        }
      }
    });
  });

  describe("on a hollow object", () => {
    /** A mug whose last round is its opening. */
    const CUP = ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6", "6: (4 sc, inc) x6", "7-18: sc around"];

    /** The depth of the opening over its width.
     *  @param {string} piece */
    const opening = (piece) => {
      const pattern = parsePattern([piece, ...CUP].join("\n"));
      expect(pattern.problems).toEqual([]);
      const { depth = 0, width = 1 } = shapePiece(/** @type {import("./notation.js").Piece} */ (pattern.pieces[0])).rings.at(-1) ?? {};
      return depth / width;
    };

    it("leaves the stuffing out to keep the object round", () => {
      const [, piece = ""] = /Never use it for a hollow object that holds its form, [^.]+\. Leave the option out there, as in `(piece Mug [^`]+)`/.exec(prompt) ?? [];
      expect(piece).not.toContain("stuff");
      const lines = `color red #f00\n${piece}`;
      expect(opening(lines)).toBeGreaterThan(0.95);
      expect(prompt).toContain("`stuff 0%` draws a tube flat, in two layers.");
      expect(opening(`${lines} stuff 0%`)).toBeLessThan(0.2);
    });

    it("puts another piece inside it", () => {
      /** @param {string} name */
      const seamOf = (name) => {
        const [, rounds, seam = "", at] = new RegExp(`of (\\d+) rounds, write \`(sew ${name} to \\w+ (\\d+))\``).exec(prompt) ?? [];
        expect(seam).not.toBe("");
        return { rounds: Number(rounds), seam, at: Number(at) };
      };
      /** Finds the heights of the red stitches in a green tube.
       *  @param {number} rounds @param {string[]} inner @param {string} seam */
      const heights = (rounds, inner, seam) => {
        const base = /to (\w+)/.exec(seam)?.[1];
        const model = assemble(parsePattern([`piece ${base} @#0f0`, ...CUP.slice(0, 6), `7-${rounds}: sc around`,
          `top ${base} ${rounds}`, `front ${base} ${rounds - 2}:1`, `piece ${/sew (\w+)/.exec(seam)?.[1]} @#f00`, ...inner, seam].join("\n")));
        expect(model?.problems).toEqual([]);
        const [red = [], green = []] = ["#ff0000", GREEN].map((color) =>
          model?.colors.flatMap((c, i) => c === color ? [model.stitches[16 * i + 13] ?? 0] : []) ?? []);
        return { low: Math.min(...red), high: Math.max(...red), floor: Math.min(...green), rim: Math.max(...green) };
      };
      const cactus = seamOf("Cactus");
      const plant = ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5-16: sc around"];
      const inside = heights(cactus.rounds, plant, cactus.seam);
      expect(inside.low).toBeGreaterThan(inside.floor);
      expect(inside.low).toBeLessThan(inside.rim - 1);
      expect(inside.high).toBeGreaterThan(inside.rim + 5);
      const coffee = seamOf("Coffee");
      const surface = heights(coffee.rounds, ["1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6"], coffee.seam);
      expect(surface.low).toBeGreaterThan(surface.floor + 5);
      expect(surface.high).toBeLessThan(surface.rim - 1);
      // The first round that the prompt allows points through the opening, and
      // the round before it points the other way.
      const [, rule = ""] = /name a round that is at least 1 higher than half of the number of rounds\. (.+?)\. A piece on an earlier round points the other way\./.exec(prompt) ?? [];
      const limits = [...rule.matchAll(/In a pot of (\d+) rounds, name round (\d+) or a later one/g)].map(([, rounds, round]) => [Number(round), Number(rounds)]);
      expect(limits).toEqual([10, 11].map((rounds) => [Math.ceil(rounds / 2 + 1), rounds]));
      for (const [round = 0, rounds = 0] of limits) {
        const [first, before] = [round, round - 1].map((at) => heights(rounds, plant, cactus.seam.replace(/\d+$/, String(at))));
        expect(first?.high, `round ${round} of ${rounds}`).toBeGreaterThan((first?.rim ?? 0) + 1);
        expect(before?.low, `round ${round - 1} of ${rounds}`).toBeLessThan((before?.floor ?? 0) - 1);
      }
    });

    it("has an example with a round pot and a plant that stands in it", () => {
      const pattern = parsePattern(patterns.find((text) => text.includes("piece Pot")) ?? "");
      const pot = pattern.pieces.find(({ name }) => name === "Pot");
      expect(pot?.stuffing).toBe(1);
      const model = assemble(pattern);
      /** @param {string} name */
      const boxOf = (name) => {
        const color = pattern.pieces.find((piece) => piece.name === name)?.color;
        const feet = model?.colors.flatMap((c, i) => c === color ? [[0, 1, 2].map((axis) => model.stitches[16 * i + 12 + axis] ?? 0)] : []) ?? [];
        return [0, 1, 2].map((axis) => {
          const along = feet.map((foot) => foot[axis] ?? 0);
          return { low: Math.min(...along), high: Math.max(...along) };
        });
      };
      const [base, plant, flower] = ["Pot", "Cactus", "Flower"].map(boxOf);
      expect(plant?.[1]?.low).toBeGreaterThan(base?.[1]?.low ?? 0);
      expect(plant?.[1]?.low).toBeLessThan((base?.[1]?.high ?? 0) - 1);
      expect(flower?.[1]?.low).toBeGreaterThan((base?.[1]?.high ?? 0) + 5);
      // The arms have the color of the cactus and stand out on both sides.
      expect(plant?.[0]?.low).toBeLessThan((base?.[0]?.low ?? 0) - 1);
      expect(plant?.[0]?.high).toBeGreaterThan((base?.[0]?.high ?? 0) + 1);
    });
  });

  describe("on the long side of an end", () => {
    /** Measures a piece on the left side of a body, with rounds 4 to 16 of 24
     *  stitches.
     *  @param {string[]} part The lines of the piece, which is red.
     *  @param {string} place
     *  @returns {number} The width over the height. */
    const ratioOf = (part, place) => {
      const pattern = parsePattern(["piece Body", ...BALL.slice(0, 4), "5-16: sc around", "top Body 1", "front Body 10:19",
        ...part, `sew Part to ${place}`].join("\n"));
      expect(pattern.problems).toEqual([]);
      const model = assemble(pattern);
      if (!model) throw new Error("The toy has no model.");
      const [width = 0, height = 1] = [2, 1].map((axis) => {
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
        expect(wide).toHaveLength(2);
        expect(tall).toHaveLength(1);
        for (const place of wide ?? []) expect(ratioOf(part, place)).toBeGreaterThan(1.5);
        for (const place of tall ?? []) expect(ratioOf(part, place)).toBeLessThan(1 / 1.5);
      });
    });
  });
});

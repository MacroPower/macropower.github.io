// Checks the problems of lines that contradict each other or have no effect,
// such as seams that do not attach a piece.
import { describe, expect, it } from "vitest";
import { assemble } from "./assembly.js";
import { parsePattern } from "./notation.js";

/** @typedef {import("./assembly.js").Toy} Toy */

const PIECES = [
  "piece Cup", "1: 6 sc in mc", "2: inc around", "3-9: sc around", "piece Handle", "1: 6 sc in mc", "2-8: sc around",
  "piece Ear x2", "1: 6 sc in mc", "2-4: sc around",
];
const TOP = "top Cup 9";
const FRONT = "front Cup 5:1";

/** Draws a toy that the parser reads without a problem.
 *  @param {string[]} lines */
const draw = (...lines) => {
  const pattern = parsePattern([...PIECES, ...lines].join("\n"));
  expect(pattern.problems).toEqual([]);
  return { pattern, toy: /** @type {Toy} */ (assemble(pattern)) };
};

/** The problems of a toy, each with its line after the ones of the pieces.
 *  @param {string[]} lines */
const problems = (...lines) => {
  const { pattern, toy } = draw(...lines);
  return toy.problems.map(({ seam, message }) =>
    `${((seam === null ? pattern.frontLine : pattern.seams[seam]?.line) ?? 0) - PIECES.length}: ${message}`);
};

/** @param {number} line @param {string} added @param {string} base */
const idle = (line, added, base) =>
  `${line}: Other seams already join ${added} to ${base}, so this seam does not attach either of them. Remove the seam that you do not need.`;

describe("a seam that does not attach a piece", () => {
  it.each([
    ["is the same seam again", ["sew Handle to Cup 7:right", "sew Handle to Cup 7:right"], [idle(4, "Handle", "Cup")]],
    ["attaches the same end again", ["sew Handle to Cup 7:right", "sew Handle to Cup 4:right"], [idle(4, "Handle", "Cup")]],
    ["attaches a side of a handle", ["sew Handle 1 to Cup 7:right", "sew Handle 8:1 to Cup 4:right"], [idle(4, "Handle", "Cup")]],
    ["is the third one of a handle", ["sew Handle 1 to Cup 9:right", "sew Handle to Cup 7:right", "sew Handle to Cup 1"], [idle(5, "Handle", "Cup")]],
    ["sews two pieces to each other", ["sew Handle to Cup", "sew Cup to Handle"], [idle(4, "Cup", "Handle")]],
    ["closes a circle", ["sew Ear.1 to Cup 1", "sew Handle to Ear.1", "sew Cup to Handle"], [idle(5, "Cup", "Handle")]],
    ["names a copy", ["sew Ear to Cup 7:left, 7:right", "sew Ear.2 to Cup 1"], [idle(4, "Ear.2", "Cup")]],
    ["is one line for two copies", ["sew Ear to Cup 7:left, 7:right", "sew Ear to Cup 5:left, 5:right"], [idle(4, "Ear.1", "Cup")]],
    ["joins a piece that another one already carries", ["sew Ear.1 to Handle", "sew Ear.1 to Cup 1", "sew Handle to Cup"], [idle(5, "Handle", "Cup")]],
    ["is on a part beside the toy", ["sew Ear.1 to Handle", "sew Ear.1 to Handle 1"], [idle(4, "Ear.1", "Handle")]],
    // The first handle takes only its first seam.
    ["is on two handles that wait for each other",
      ["sew Handle 1 to Cup 7:right", "sew Handle to Ear.1 2:1", "sew Ear.1 1 to Cup 7:left", "sew Ear.1 to Handle 4:1"], [idle(4, "Handle", "Ear.1")]],
    // The side of an ignored seam is not worth a second problem.
    ["names a side that is not there", ["sew Handle to Cup 7:right", "sew Handle to Cup 5:up"], [idle(4, "Handle", "Cup")]],
  ])("%s", (_, seams, expected) => {
    // Two such handles can be too short, which is another problem.
    expect(problems(TOP, FRONT, ...seams).filter((problem) => !problem.includes("too short"))).toEqual(expected);
  });

  it("does not change the toy", () => {
    const [one, two] = [[], ["sew Handle to Cup 4:right"]].map((more) => draw(TOP, FRONT, "sew Handle to Cup 7:right", ...more).toy);
    expect(two?.stitches).toEqual(one?.stitches);
  });

  it.each([
    ["both ends of a handle", ["sew Handle 1 to Cup 7:right", "sew Handle to Cup 4:right"]],
    ["both ends of a piece that carries another one", ["sew Handle to Cup", "sew Handle 1 to Ear.1 1"]],
    ["a piece that a seam names second", ["sew Ear.1 to Cup 1", "sew Ear.1 1 to Handle"]],
    ["each copy", ["sew Ear to Cup 7:left, 7:right"]],
  ])("is not one that attaches %s", (_, seams) => {
    expect(problems(TOP, FRONT, ...seams)).toEqual([]);
  });

  it("waits until the page can read every line", () => {
    const pattern = parsePattern([...PIECES, "sew Handle to Cup", "sew Handle to Cup 1", "sew Ear.1 to Cup 99"].join("\n"));
    expect(pattern.problems).toHaveLength(1);
    expect(assemble(pattern)?.problems).toEqual([]);
  });
});

describe("a front line that contradicts the top line", () => {
  const message = "The top line and the front line name places that face the same way or opposite ways, so the page cannot tell the front. Name another place in one of them, such as a stitch of a middle round. For a flat circle, name round 1 as the top and a stitch as the front, or leave out the top line when no seam names a side.";

  it.each([
    ["the same whole round", ["top Cup 1", "front Cup 1"]],
    ["the same stitch", ["top Cup 5:3", "front Cup 5:3"]],
    ["both ends of a piece", ["top Cup 1", "front Cup"]],
    ["the ends of two pieces", ["top Handle 1", "front Cup 1", "sew Handle to Cup"]],
  ])("names %s", (_, lines) => {
    expect(problems(...lines)).toEqual([`2: ${message}`]);
    const without = lines.filter((line) => !line.startsWith("front"));
    expect(draw(...lines).toy.stitches).toEqual(draw(...without).toy.stitches);
  });

  it.each([
    ["the opposite stitch of a round", ["top Cup 5:1", "front Cup 5:7"]],
    ["the same stitch of another round", ["top Cup 5:1", "front Cup 8:1"]],
    ["a stitch under a sewn piece", ["top Handle 1", "front Cup 8:1", "sew Handle to Cup 5:1"]],
  ])("names %s, apart from the slope of the spiral", (_, lines) => {
    expect(problems(...lines)).toEqual([`2: ${message}`]);
  });

  it.each([
    ["can name a stitch of a flat circle whose round 1 is the top", ["top Coaster 1", "front Coaster 4:1"], []],
    ["names round 1 of a flat circle that a stitch turns up", ["front Coaster 1", "top Coaster 4:1"], [message]],
    ["names round 1 of a flat circle that a stitch near the middle turns up", ["front Coaster 1", "top Coaster 2:1"], [message]],
    ["can name round 1 of a flat circle without a top line", ["front Coaster 1"], []],
  ])("%s", (_, lines, expected) => {
    // The stitch of round 4 and round 1 are 3 degrees apart, and the one of
    // round 2 and round 1 are 10 degrees apart.
    const rounds = ["1: 6 sc in mc", "2: inc around", "3: (sc, inc) x6", "4: (2 sc, inc) x6", "5: (3 sc, inc) x6"];
    const pattern = parsePattern(["piece Coaster", ...rounds, ...lines].join("\n"));
    expect(pattern.problems).toEqual([]);
    expect(assemble(pattern)?.problems.map((problem) => problem.message)).toEqual(expected);
  });

  it("is one problem, also when a seam names a side", () => {
    expect(problems("front Cup 9", "top Cup 1", "sew Handle to Cup 5:left")).toEqual([`1: ${message}`]);
  });

  it.each([
    ["a side", ["top Cup 5:1", "front Cup 5:1"], "front Cup 1", ["sew Handle to Cup 5:left"]],
    ["the front", ["top Cup 5:3", "front Cup 5:3"], "top Cup 1", ["sew Handle to Cup 5:front"]],
    ["a turn to a side", ["top Cup 1", "front Cup 1"], "front Cup 5:1", ["sew Handle to Cup 5:1 turn Handle 4:1 left"]],
    ["a place that a short piece can reach", ["top Cup 1", "front Cup 1"], "front Cup 5:1", ["sew Ear.1 1 to Cup 7:1", "sew Ear.1 to Cup 5:left"]],
    ["both ends of a handle", ["top Cup 5:1", "front Cup 5:1"], "front Cup 1", ["sew Handle 1 to Cup 8:left", "sew Handle to Cup 5:left"]],
    ["the top", ["top Cup 1", "front Cup 1"], "top Cup 5:1", ["sew Handle to Cup 5:up"]],
  ])("does not blame a seam that names %s", (_, lines, corrected, seams) => {
    expect(problems(...lines, ...seams)).toEqual([`2: ${message}`]);
    const kept = lines.filter((line) => !line.startsWith(corrected.split(" ")[0] ?? ""));
    expect(problems(...kept, corrected, ...seams)).toEqual([]);
  });

  it("does not send the lines of a round toy to a flat part", () => {
    const window = ["piece Window panel", "1: 4 sc in ch 4", "2-3: sc across"];
    const found = (/** @type {string} */ front) => {
      const pattern = parsePattern([...PIECES, ...window, TOP, front, "sew Window to Cup 5:front"].join("\n"));
      return assemble(pattern)?.problems.map(({ seam, message: text }) => [seam, text]);
    };
    expect(found("front Window")?.[0]).toEqual([null, message]);
    expect(found(FRONT)).toEqual([]);
  });

  it("does not hide a turn that no front line makes right", () => {
    const turn = 'Handle turns around the place after "turn", so the place cannot face up. Name another place, such as "Handle 4:1".';
    expect(problems("top Cup 1", "front Cup 1", "sew Handle to Cup 5:3 turn Handle 1 up")).toEqual([`2: ${message}`, `3: ${turn}`]);
  });

  it("does not hide a seam that does not attach a piece", () => {
    expect(problems("top Cup 1", "front Cup 1", "sew Handle to Cup", "sew Cup to Handle")).toEqual([`2: ${message}`, idle(4, "Cup", "Handle")]);
  });

  it("can name a place at a slant to the top", () => {
    expect(problems("top Cup 1", "front Cup 2:4")).toEqual([]);
    expect(problems("front Cup 1", "top Cup 5:1")).toEqual([]);
    expect(problems("top Cup 1")).toEqual([]);
    expect(problems("front Cup 1")).toEqual([]);
  });
});

describe("a front line on a piece beside the toy", () => {
  const BESIDE = "front Handle 5:1";
  const LID = ["piece Lid panel", "1: 8 sc in ch 8", "2-8: sc across"];
  const STRAP = ["piece Strap panel", "1: 3 sc in ch 3", "2-4: sc across"];
  /** @param {string} loose @param {string} base */
  const message = (loose, base) =>
    `2: The front line has no effect, because no seam joins ${loose} to ${base}. Add that seam, or name a place on ${base}.`;

  it.each([
    ["in a pattern without a seam", [TOP, BESIDE], message("Handle", "Cup")],
    ["also when other pieces have a seam", [TOP, BESIDE, "sew Ear to Cup 7:4, 7:10"], message("Handle", "Cup")],
    ["also when it is sewn to another loose piece", [TOP, BESIDE, "sew Handle to Ear.1"], message("Handle", "Cup")],
    ["also when it faces the same way as the top", [TOP, "front Handle"], message("Handle", "Cup")],
    ["with the number of each copy", ["top Ear.1 1", "front Ear.2 3:1"], message("Ear.2", "Ear.1")],
    ["with the piece that carries the one of the top line", ["top Ear.1 1", BESIDE, "sew Ear.1 to Cup"], message("Handle", "Cup")],
  ])("has a problem %s", (_, lines, expected) => {
    expect(problems(...lines)).toEqual([expected]);
    const without = lines.filter((line) => !line.startsWith("front"));
    expect(draw(...lines).toy.stitches).toEqual(draw(...without).toy.stitches);
  });

  it.each([
    ["a seam joins the piece", [TOP, BESIDE, "sew Handle to Cup 7:4"]],
    ["another piece joins it", [TOP, BESIDE, "sew Handle to Ear.1", "sew Ear.1 to Cup 7:4"]],
    ["the pattern does not have a top line", [BESIDE]],
  ])("is right when %s", (_, lines) => {
    expect(problems(...lines)).toEqual([]);
  });

  it.each([
    ["a side", "sew Ear.1 to Cup 5:left"],
    ["a side that the page looks for in the wrong direction", "sew Ear.1 to Cup 5:1 turn Ear.1 3:1 left"],
    ["a side of a piece that another seam carries", "sew Ear.1 to Cup 5:1", "sew Ear.2 to Ear.1 2:right"],
    ["two places on an edge of a panel", ...LID, "sew Lid 1 to Cup 5:1 up", "sew Ear to Lid 5:front 3 apart"],
    ["a side at the second place of a piece", "sew Ear.1 1 to Cup 3:2", "sew Ear.1 to Cup 3:right"],
  ])("does not blame a seam that names %s", (_, ...seams) => {
    expect(problems(TOP, BESIDE, ...seams)).toEqual([message("Handle", "Cup")]);
    expect(problems(TOP, FRONT, ...seams)).toEqual([]);
  });

  it.each([
    ["names the wrong end", ["sew Ear.1 to Cup 5:up"], 3, /^Round 5 of Cup faces sideways/],
    ["names it with a lean to a side", ["sew Ear.1 to Cup 5:up left"], 3, /^Round 5 of Cup faces sideways/],
    ["cannot turn a place up", ["sew Ear.1 to Cup 9 turn Ear.1 3:1 up"], 3, /^Ear turns around an axis/],
    ["is on a piece that other seams carry", ["sew Ear.1 to Cup 9", "sew Ear.2 to Ear.1 3:up"], 4, /^Round 3 of Ear faces sideways/],
    ["turns a whole panel up", [...LID, "sew Lid to Cup 9 turn Lid 1 up"], 6, /^Lid turns around an axis/],
    ["is on a piece that a whole panel carries", [...LID, "sew Lid to Cup 9", "sew Ear.1 to Lid 4:4", "sew Ear.2 to Ear.1 3:up"], 8, /^Round 3 of Ear faces sideways/],
    ["turns a whole panel on a handle up", [...LID, "sew Ear.1 1 to Cup 5:1", "sew Ear.1 to Cup 6:1", "sew Lid to Ear.1 2:up turn Lid 1 up"], 8, /^Lid turns around an axis/],
    ["cannot reach its second place", ["sew Ear.1 1 to Cup 9", "sew Ear.1 to Cup 1"], 4, /^Ear is too short/],
    ["cannot reach the second place of a strap", [...STRAP, "sew Strap 1 to Cup 8:1", "sew Strap to Cup 2:1"], 7, /^Strap is too short/],
    ["cannot reach from a strap to its second place", [...STRAP, "sew Strap 1 to Cup 8:1", "sew Strap to Cup 4:1", "sew Ear.1 1 to Strap 2:2", "sew Ear.1 to Cup 1"], 9, /^Ear is too short/],
  ])("does not hide a seam that %s without the front", (_, seams, line, expected) => {
    const found = problems(TOP, BESIDE, ...seams);
    expect(found).toEqual([message("Handle", "Cup"), expect.stringMatching(new RegExp(`^${line}: ${expected.source.slice(1)}`))]);
    // The corrected front line does not change the problem.
    expect(problems(TOP, FRONT, ...seams)).toEqual(found.slice(1));
  });

  // The corrected front line moves a piece, and the seam is then right.
  it.each([
    ["the front decides the place of the piece", [TOP], FRONT, ["sew Ear.1 1 to Cup 3:right", "sew Ear.1 to Cup 3:2"]],
    ["a whole panel lies on top of the toy", [TOP], FRONT, [...LID, "sew Lid to Cup 9", "sew Ear.1 1 to Lid 1:4", "sew Ear.1 to Cup 8:1"]],
    ["the piece leans to a side", ["top Cup 5:1"], "front Cup 5:4", ["sew Ear.1 to Cup 3:2 right", "sew Ear.2 to Ear.1 4:down"]],
  ])("does not blame a seam without a side when %s", (_, top, front, seams) => {
    expect(problems(...top, BESIDE, ...seams)).toEqual([message("Handle", "Cup")]);
    expect(problems(...top, front, ...seams)).toEqual([]);
  });

  it("does not hide a seam that names a side of a loose piece", () => {
    expect(problems(TOP, BESIDE, "sew Ear.1 to Handle 5:left")).toEqual([
      message("Handle", "Cup"),
      "3: The page cannot tell the sides of Handle, because no seam joins it to Cup.",
    ]);
  });

  it("waits until the page can read every line", () => {
    const pattern = parsePattern([...PIECES, TOP, BESIDE, "sew Handle to Cup 99"].join("\n"));
    expect(pattern.problems).toHaveLength(1);
    expect(assemble(pattern)?.problems).toEqual([]);
  });
});

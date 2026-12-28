import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { DEFAULT_COLOR, MAX_PIECES, MAX_ROUND, MAX_STITCHES, MAX_TEXT, parsePattern } from "./notation.js";

/** @param {string} text */
const problems = (text) => parsePattern(text).problems.map((p) => `${p.line}: ${p.message}`);

/** Parses the rounds of one piece, which start on line 2.
 *  @param {string[]} rounds */
const piece = (...rounds) => parsePattern(`piece A\n${rounds.join("\n")}`);

/** The operations of a round, such as "sc sc inc".
 *  @param {string} round @param {number} [before] */
const worked = (round, before = 6) => {
  const { pieces, problems: found } = piece(`1: ${before} sc in mc`, `2: ${round}`);
  expect(found).toEqual([]);
  return pieces[0]?.rounds[1]?.stitches.map((s) => s.type).join(" ");
};

describe("rounds", () => {
  it("counts the stitches of each round", () => {
    const { pieces, problems: found, stitches } = piece(
      "1: 6 sc in mc", "2: inc x6", "3: (sc, inc) x6", "4-5: sc around", "6: (sc, dec) around", "7: dec around (6)",
    );
    expect(found).toEqual([]);
    expect(pieces[0]?.rounds.map((r) => [r.number, r.line, r.count])).toEqual([
      [1, 2, 6], [2, 3, 12], [3, 4, 18], [4, 5, 18], [5, 5, 18], [6, 6, 12], [7, 7, 6],
    ]);
    expect(stitches).toBe(90);
  });

  it.each([
    ["6 sc", "sc sc sc sc sc sc"],
    ["6sc", "sc sc sc sc sc sc"],
    ["SC x6", "sc sc sc sc sc sc"],
    ["2 sc x3", "sc sc sc sc sc sc"],
    ["[2 sc, dec] x1, sl st, hdc", "sc sc dec slst hdc"],
    ["(sc, (inc, dc) x1) x2", "sc inc dc sc inc dc"],
    ["2 sc, dec around", "sc sc dec dec"],
    ["sc, inc, sc around", "sc inc sc sc sc sc"],
  ])("reads %s", (round, stitches) => {
    expect(worked(round)).toBe(stitches);
  });

  it.each(["1:", "R1:", "rnd 1:", "Round 1 :"])("reads the label %s", (label) => {
    expect(piece(`${label} 6 sc in mc`).problems).toEqual([]);
  });

  it("starts a round around both sides of a chain", () => {
    expect(piece("1: 26 sc in ch 12", "2: sc around").pieces[0]).toMatchObject({ chain: 12, rounds: [{ count: 26 }, { count: 26 }] });
    expect(piece("1: 6 sc in mc").pieces[0]?.chain).toBe(0);
    expect(problems("piece A\n1: 9 sc in ch 5")).toEqual([
      "2: Round 1 goes around both sides of the chain, so a chain of 5 needs at least 10 stitches.",
    ]);
  });

  it("reads a change of yarn before the start of the round", () => {
    expect(piece("1: 6 sc, @#fff in mc").problems).toEqual([]);
  });

  it("gives front and back loops to the next stitch or group", () => {
    const { pieces, problems: found } = piece("1: 6 sc in mc", "2: BLO (sc, FLO sc) x2, 2 sc", "3: 5 FLO sc, sc");
    expect(found).toEqual([]);
    expect(pieces[0]?.rounds[1]?.stitches.map((s) => s.loop)).toEqual(["back", "front", "back", "front", "both", "both"]);
    expect(pieces[0]?.rounds[2]?.stitches.map((s) => s.loop)).toEqual(["front", "front", "front", "front", "front", "both"]);
  });
});

describe("round problems", () => {
  it("reports a round that does not fit the round before it", () => {
    expect(problems("piece A\n1: 6 sc in mc\n2: 7 sc\n3: 5 sc")).toEqual([
      "3: Round 2 works into 7 stitches, but round 1 has 6.",
      "4: Round 3 works into 5 stitches, but round 2 has 7.",
    ]);
  });

  it("reports a stated count that the round does not reach", () => {
    expect(problems("piece A\n1: 6 sc in mc (6)\n2: inc x6 (18)")).toEqual(["3: Round 2 makes 12 stitches, not 18."]);
  });

  it("reports a repeat that does not divide the round", () => {
    expect(problems("piece A\n1: 6 sc in mc\n2: (3 sc, inc) around")).toEqual([
      "3: Round 2 has 6 stitches left to work into, and one repeat takes 4.",
    ]);
  });

  it("reports each line that it cannot read, and does not blame the round after it", () => {
    expect(problems("piece A\n1: 6 sc in mc\n2: 6 foo\n3: 9 sc\nhello\n4: 9 sc")).toEqual([
      '3: The notation has no stitch named "foo". It has sc, hdc, dc, sl st, inc, and dec.',
      '5: This line is not a color, a piece, a round such as "2: inc x6", a seam, a top, or a front.',
    ]);
  });

  it("reports one problem for a line of many rounds", () => {
    expect(problems("piece A\n1: 6 sc in mc\n2-4: 5 sc\n5: sc around (5)")).toEqual([
      "3: Round 2 works into 5 stitches, but round 1 has 6.",
    ]);
  });

  it.each([
    ["1: 6 sc", 'Round 1 needs a start, such as "6 sc in mc" or "26 sc in ch 12".'],
    ["1: sc around in mc", "Round 1 has no round to go around. Give a count, such as \"6 sc in mc\"."],
    ["1: 6 dec in mc", "Round 1 has no stitches to decrease."],
    ["1: 6 sc in mc\n2: 6 sc in mc", 'Only round 1 starts "in mc" or "in ch". This is round 2.'],
    ["1: 6 sc in", "The round ends too early."],
    ["1: (6 sc in mc", '"in" does not belong here.'],
    ["1: 3 sc 3 sc in mc", 'Write a count before the stitch or after an x, such as "6 sc" or "sc x6".'],
    ["1: 3 sc inc in mc", 'Put a comma before "inc".'],
    ["1: 0 sc in mc", '"0" is not a number from 1 to 20000.'],
    ["1: 6 sc & inc", '"&" is not part of a round.'],
    ["1: (@#fff) x3, 6 sc in mc", "A group needs at least one stitch."],
    ["1: 6 @red sc in mc", '"@red" does not belong here.'],
    ["1: @red 6 sc in mc", 'No line above this one defines the color "red".'],
    ["1: (sc around, inc) x2 in mc", '"around" cannot stand inside a group. Put it after the group.'],
    ["2: 6 sc", "Rounds count from 1."],
    ["0: 6 sc in mc", "Rounds count from 1."],
    ["0-3: 6 sc in mc", "Rounds count from 1."],
    ["1: (6 sc] in mc", '"]" does not belong here.'],
    ["1: 6 sc in mc (6]", '"]" does not belong here.'],
  ])("explains %s", (round, message) => {
    expect(piece(round).problems.map((p) => p.message)).toEqual([message]);
  });

  it.each([
    ["2: @#fff", "Round 2 has no stitches."],
    ["2: 6 sc around", 'Write "sc around", or group the stitches, such as "(6 sc, inc) around".'],
    ["2: (sc x9999) around", `Round 2 has more than ${MAX_ROUND} stitches.`],
    ["2: 7 sc, sc around", "Round 2 has 0 stitches left to work into, and one repeat takes 1."],
    ["2: 6 sc ]", '"]" does not belong here.'],
    ["3-4: 6 sc in mc", "Round 3 follows round 1, so a round is missing."],
    ["3: 6 sc (7)", "Round 3 follows round 1, so a round is missing."],
    ["2-3: inc x5", "Round 2 works into 5 stitches, but round 1 has 6."],
  ])("explains %s after a round of 6", (round, message) => {
    expect(problems(`piece A\n1: 6 sc in mc\n${round}`)).toEqual([`3: ${message}`]);
  });

  it("checks the stated count of a round after one that it cannot read", () => {
    expect(problems("piece A\n1: foo\n2: 6 sc (7)")).toEqual([
      '2: The notation has no stitch named "foo". It has sc, hdc, dc, sl st, inc, and dec.',
      "3: Round 2 makes 6 stitches, not 7.",
    ]);
  });

  it("limits the stitches that a round works into", () => {
    expect(problems("piece A\n1: 1000 sc in mc\n2: dec x600")).toEqual([`3: Round 2 has more than ${MAX_ROUND} stitches.`]);
  });

  it("explains round numbers out of order", () => {
    expect(problems("1: 6 sc in mc\npiece A\n1: 6 sc in mc\n3: sc around\n3: 6 sc\n5-4: 6 sc")).toEqual([
      '1: Start a piece before its rounds, such as "piece Head".',
      "4: Round 3 follows round 1, so a round is missing.",
      "5: Round 3 comes after round 3.",
      "6: Rounds 5-4 run backwards.",
    ]);
    expect(problems("piece A\n1: 6 sc in mc\n2: sc around, sc")).toEqual([
      '3: "around" runs to the end of the round, so nothing can follow it.',
    ]);
  });
});

describe("code fences", () => {
  it.each([
    ["```crochet", "```"],
    ["```", "```"],
    ["  ``` crochet ", "  ```\t"],
    ["````text", "````"],
    ["~~~crochet", "~~~"],
  ])("ignores the lines %j and %j", (open, close) => {
    const { pieces, problems: found } = parsePattern(`${open}\npiece A\n1: 6 sc in mc\n${close}`);
    expect(found).toEqual([]);
    expect(pieces.map((p) => [p.name, p.line, p.rounds.map((r) => r.line)])).toEqual([["A", 2, [3]]]);
  });

  it("counts the fences in the line numbers of the problems", () => {
    expect(problems("```crochet\npiece A\n1: 6 sc in mc\n2: 7 sc\n```")).toEqual([
      "4: Round 2 works into 7 stitches, but round 1 has 6.",
    ]);
  });

  it.each(["``", "```piece A", "``` 1: 6 sc in mc", "```crochet```", "text ```"])("reports the line %j", (line) => {
    expect(problems(line)).toEqual([
      '1: This line is not a color, a piece, a round such as "2: inc x6", a seam, a top, or a front.',
    ]);
  });
});

describe("pieces and colors", () => {
  it("reads the options of a piece", () => {
    const { pieces, problems: found } = parsePattern(
      "color Red #C8322B // the cap\npiece Cap x3 @red @#00f stuff 40%\n1: 6 sc in mc\npiece Plain\n1: 6 sc in mc",
    );
    expect(found).toEqual([]);
    expect(pieces.map((p) => [p.name, p.copy, p.copies, p.color, p.stuffing])).toEqual([
      ["Cap", 1, 3, "#c8322b", 0.4],
      ["Cap", 2, 3, "#0000ff", 0.4],
      ["Cap", 3, 3, "#c8322b", 0.4],
      ["Plain", 1, 1, DEFAULT_COLOR, 1],
    ]);
  });

  it("keeps a change of yarn until the next one, in every copy", () => {
    const { pieces, problems: found } = parsePattern(
      "piece A x2 @#111111 @#222222\n1: 6 sc in mc\n2: 2 sc, @#333333 2 sc, @#444444, 2 sc\n3: sc around",
    );
    expect(found).toEqual([]);
    const yarns = pieces.map((p) => p.rounds.map((r) => r.stitches.map((s) => s.color[1]).join("")));
    expect(yarns).toEqual([["111111", "113344", "444444"], ["222222", "223344", "444444"]]);
  });

  it("reports a bad color or piece line, and still checks the rounds under it", () => {
    expect(problems("color red\ncolor red #12\npiece A @red\n1: 6 sc in mc\n2: 7 sc")).toEqual([
      '1: Write a color as a name and a hex value, such as "color red #c8322b".',
      '2: "#12" is not a hex color such as #c8322b.',
      '3: No line above this one defines the color "red".',
      "5: Round 2 works into 7 stitches, but round 1 has 6.",
    ]);
    expect(problems("piece A\n1: 6 sc in mc\npiece a\n1: 6 sc in mc\npiece B stuff 120%\npiece C @#111 @#222\npiece\npiece D fluffy\npiece E")).toEqual([
      "3: The pattern already has a piece named a.",
      "5: Stuffing runs from 0% to 100%.",
      "6: C has more colors than copies. Give each copy one color, and change the yarn inside a round.",
      '7: Name the piece with letters and digits, such as "piece Head".',
      '8: "fluffy" is not a number of copies such as x2, a color such as @red, stuffing such as "stuff 50%", or "panel".',
      "9: E has no rounds.",
    ]);
  });
});

describe("seams", () => {
  const body = "piece Body\n1: 6 sc in mc\n2: inc around\n3-5: sc around\npiece Arm x2\n1: 6 sc in mc\n2: sc around\n";

  it("gives each copy its place", () => {
    const { seams, problems: found } = parsePattern(`${body}sew Arm to Body 3-4:1-3, 3-4:11-2`);
    expect(found).toEqual([]);
    expect(seams).toEqual([
      { line: 8, from: { piece: 1, rounds: [2, 2], stitches: null }, to: { piece: 0, rounds: [3, 4], stitches: [1, 3] }, pose: [] },
      { line: 8, from: { piece: 2, rounds: [2, 2], stitches: null }, to: { piece: 0, rounds: [3, 4], stitches: [11, 2] }, pose: [] },
    ]);
  });

  it("defaults to the last round, and names one copy", () => {
    const { seams, problems: found } = parsePattern(`${body}sew body to arm.2\nsew Arm.1 1:2 to Body 4`);
    expect(found).toEqual([]);
    expect(seams.map((s) => [s.from, s.to])).toEqual([
      [{ piece: 0, rounds: [5, 5], stitches: null }, { piece: 2, rounds: [2, 2], stitches: null }],
      [{ piece: 1, rounds: [1, 1], stitches: [2, 2] }, { piece: 0, rounds: [4, 4], stitches: null }],
    ]);
  });

  it("takes the piece and the copy of the place before", () => {
    const { seams, problems: found } = parsePattern(`${body}piece Spot x2\n1: 6 sc in mc\nsew Spot to Arm.1 2:1, 2:3`);
    expect(found).toEqual([]);
    expect(seams.map((s) => [s.from.piece, s.to])).toEqual([
      [3, { piece: 1, rounds: [2, 2], stitches: [1, 1] }],
      [4, { piece: 1, rounds: [2, 2], stitches: [3, 3] }],
    ]);
  });

  it("does not take the copy of the place before for a place with a name", () => {
    const spot = `${body}piece Spot x2\n1: 6 sc in mc\n`;
    const { seams, problems: found } = parsePattern(`${spot}sew Spot to Arm.2 2:1, Body 2:3`);
    expect(found).toEqual([]);
    expect(seams.map((s) => s.to)).toEqual([
      { piece: 2, rounds: [2, 2], stitches: [1, 1] },
      { piece: 0, rounds: [2, 2], stitches: [3, 3] },
    ]);
    expect(problems(`${spot}sew Spot to Arm.2 2:1, Arm 2:3`)).toEqual(["10: Arm has 2 copies. Name one, such as Arm.1."]);
  });

  it.each([
    ["sew Arm", 'Write a seam as two places, such as "sew Arm to Body 12:1-4".'],
    ["sew Arm to Body 3", "Arm has 2 copies to sew, but the seam names 1 place."],
    ["sew Body to Arm", "Arm has 2 copies. Name one, such as Arm.1."],
    ["sew Body to Arm.3", "Arm has no copy 3."],
    ["sew Leg to Body", 'The pattern has no piece named "Leg".'],
    ["sew Arm.1 to 3", 'Name the piece of the place "3".'],
    ["sew Arm.1 to Body 9", "Body has no round 9."],
    ["sew Arm.1 to Body 0", "Body has no round 0."],
    ["sew Arm.0 to Body", "Arm has no copy 0."],
    ["sew Arm.1 to Body 1:0", "Round 1 of Body has stitches 1 to 6, not 0."],
    ["sew Arm.1 to Body 1-2:7", "Round 1 of Body has stitches 1 to 6, not 7."],
    ["sew Arm.1 to Body 3-2", "Rounds 3-2 run backwards."],
    ["sew Arm.1 to Body 3:", '"Body 3:" is not a place such as "Body 12:1-4" or "Body 12:left".'],
    ["sew Arm.1 to Arm.1 1", 'The seam joins Arm to itself. To close every copy into a ring, write "sew Arm to Arm 1".'],
  ])("explains %s", (seam, message) => {
    expect(problems(body + seam)).toEqual([`8: ${message}`]);
  });

  it.each([
    ["Body 3", []],
    ["Body 3:1-2 down 60", [["down", 60]]],
    ["Body down", [["down", 180]]],
    ["body 3 Down 60 FRONT 20 turn 90 up", [["down", 60], ["front", 20], ["turn", 90], ["up", 180]]],
  ])("reads the pose of %s", (place, pose) => {
    const { seams, problems: found } = parsePattern(`${body}sew Arm.1 to ${place}`);
    expect(found).toEqual([]);
    expect(seams[0]?.pose).toEqual(pose.map(([toward, degrees]) => ({ toward, degrees })));
  });

  it("gives each place its own pose", () => {
    const { seams } = parsePattern(`${body}sew Arm to Body 3:1 left, 3:4`);
    expect(seams.map((s) => s.pose.length)).toEqual([1, 0]);
  });

  it("reads a piece with the name of a direction", () => {
    const { seams, problems: found } = parsePattern("piece Left\n1: 6 sc in mc\n2-3: sc around\npiece Eye x3\n1: 6 sc in mc\nsew Eye to Left, Left 3, Left left 30");
    expect(found).toEqual([]);
    expect(seams.map((s) => [s.to.rounds, s.pose])).toEqual([
      [[3, 3], []], [[3, 3], []], [[3, 3], [{ toward: "left", degrees: 30 }]],
    ]);
  });

  it.each([
    ["sew Arm.1 to Body 3 turn", 'Write a turn as degrees, such as "turn 90", or as a place and a side, such as "turn Head 7:1 front".'],
    ["sew Arm.1 to Body 3 down 181", '"down" takes 0 to 180 degrees, not 181.'],
    ["sew Arm.1 to Body 3 turn 361", '"turn" takes 0 to 360 degrees, not 361.'],
    ["sew Arm.1 to Body 3 over 20", '"Body 3 over 20" is not a place such as "Body 12:1-4" or "Body 12:left".'],
    ["sew Arm.1 to down 60", 'The pattern has no piece named "down".'],
  ])("explains %s", (seam, message) => {
    expect(problems(body + seam)).toEqual([`8: ${message}`]);
  });

  it("does not blame a seam for a piece line that it cannot read", () => {
    const broken = "piece Body\n1: 6 sc in mc\npiece Arm @red x2\n1: 6 sc in mc\n";
    const { pieces, seams, problems: found } = parsePattern(
      `${broken}sew Arm to Body, Body 1:3\nsew Body to Arm\nsew arm.2 to Body\nsew Body to Arm.2 7`,
    );
    expect(found).toEqual([{ line: 3, message: 'No line above this one defines the color "red".' }]);
    expect(pieces.map((p) => p.name)).toEqual(["Body"]);
    expect(seams).toEqual([]);
    expect(problems("piece Body\n1: 6 sc in mc\npiece Arm x100\n1: 6 sc in mc\nsew Arm to Body")).toEqual([
      `3: The pattern makes more than ${MAX_PIECES} pieces.`,
    ]);
    expect(problems("piece Arm x0\n1: 6 sc in mc\npiece Arm\n1: 6 sc in mc")).toEqual([
      "1: A piece needs at least one copy.",
      "3: The pattern already has a piece named Arm.",
    ]);
    // The other side of the seam still gets checked.
    expect(problems(`${broken}sew Arm to Leg\nsew Arm to Body 9`)).toEqual([
      '3: No line above this one defines the color "red".',
      '5: The pattern has no piece named "Leg".',
      "6: Body has no round 9.",
    ]);
  });

  it("does not blame a seam for a piece without rounds", () => {
    const { seams, problems: found } = parsePattern("piece A\npiece B\n1: 6 sc in mc\nsew A to B");
    expect(found).toEqual([{ line: 1, message: "A has no rounds." }]);
    expect(seams).toEqual([]);
  });

  it("lists the problems of seams in the order of their lines", () => {
    expect(problems("sew Q to R\nfoo")).toEqual([
      '1: The pattern has no piece named "Q".',
      '2: This line is not a color, a piece, a round such as "2: inc x6", a seam, a top, or a front.',
    ]);
  });

  it("does not blame a seam for a round that it cannot read", () => {
    const { seams, problems: found } = parsePattern("piece A\n1: 6 sc in mc\n2: foo\npiece B\n1: 6 sc in mc\nsew A to B\nsew B to A 1");
    expect(found.map((p) => p.line)).toEqual([3]);
    expect(seams.map((s) => s.line)).toEqual([7]);
  });
});

describe("sides", () => {
  const body = "piece Body\n1: 6 sc in mc\n2-3: sc around\npiece Arm x2\n1: 6 sc in mc\n";

  it("reads the places that face up and the front", () => {
    // A side can come before the piece that it names, as a seam can.
    const { top, front, frontLine, problems: found } = parsePattern(`// Arms\nfront Arm.2 1:3\n${body}Top Body 3`);
    expect(frontLine).toBe(2);
    expect(found).toEqual([]);
    expect(top).toEqual({ piece: 0, rounds: [3, 3], stitches: null });
    expect(front).toEqual({ piece: 2, rounds: [1, 1], stitches: [3, 3] });
  });

  it.each([
    ["top", 'Name the place that faces up, such as "top Head 1".'],
    ["front", 'Name the place that faces the front, such as "front Head 1".'],
    ["top Leg", 'The pattern has no piece named "Leg".'],
    ["top Body 9", "Body has no round 9."],
    ["front Arm", "Arm has 2 copies. Name one, such as Arm.1."],
    ["front 3", 'Name the piece of the place "3".'],
  ])("explains %s", (side, message) => {
    const { top, front, problems: found } = parsePattern(body + side);
    expect(found).toEqual([{ line: 6, message }]);
    expect([top, front]).toEqual([null, null]);
  });

  it("refuses a second top", () => {
    expect(problems(`${body}top Body\nfront Body 1\ntop Arm.1`)).toEqual(["8: The pattern already names its top."]);
  });

  it("does not blame a side for a round that it cannot read", () => {
    const { top, problems: found } = parsePattern("piece A\n1: foo\ntop A 1");
    expect(found.map((p) => p.line)).toEqual([2]);
    expect(top).toBeNull();
  });
});

describe("limits", () => {
  // Each text asks for far more memory or time than a pattern can take. A
  // test passes only when the parser refuses before it does the work.
  it.each([
    ["a long text", "x".repeat(MAX_TEXT + 1), `1: The pattern is longer than ${MAX_TEXT} characters.`],
    ["nested repeats", "piece A\n1: ((((sc x9999) x9999) x9999) x9999) in mc", `2: Round 1 has more than ${MAX_ROUND} stitches.`],
    ["deep groups", `piece A\n1: ${"(".repeat(19_000)}`, "2: Groups nest more than 8 deep."],
    ["a huge number", `piece A\n1: ${"9".repeat(400)} sc in mc`, '2: "999999999999999999999999..." is not a number from 1 to 20000.'],
    ["doubling rounds", "piece A\n1: 6 sc in mc\n2-99999: inc around", `3: Round 9 has more than ${MAX_ROUND} stitches.`],
    ["endless rounds", "piece A\n1: 900 sc in mc\n2-99999: sc around\n3: sc", `3: The pattern has more than ${MAX_STITCHES} stitches.`],
    ["many copies", "piece A x100\n1: 900 sc in mc\nsew A to B", `2: The pattern has more than ${MAX_STITCHES} stitches.`],
    ["many pieces", "piece A x99999\n1: 900 sc in mc", `1: The pattern makes more than ${MAX_PIECES} pieces.`],
    ["a long run of spaces", `sew A${" ".repeat(19_000)}x`, '1: Write a seam as two places, such as "sew Arm to Body 12:1-4".'],
  ])("refuses %s", (_, text, message) => {
    expect(problems(text)[0]).toBe(message);
  });

  it("reports nothing after the stitch limit", () => {
    expect(problems("piece A x100\n1: 900 sc in mc\n2: sc around\n3: 900 sc\nsew A to B")).toEqual([
      `2: The pattern has more than ${MAX_STITCHES} stitches.`,
    ]);
    // The parser stops before it reads piece B, so the seam and the top
    // cannot find it.
    expect(problems("piece A x100\nsew A to B\ntop B\n1: 900 sc in mc\npiece B\n1: 6 sc in mc")).toEqual([
      `4: The pattern has more than ${MAX_STITCHES} stitches.`,
    ]);
  });

  it("counts the rounds of a piece without copies", () => {
    expect(problems("piece A x0\n1: 900 sc in mc\n2-99999: sc around")).toEqual([
      "1: A piece needs at least one copy.",
      `3: The pattern has more than ${MAX_STITCHES} stitches.`,
    ]);
  });

  it.each([
    ["piece Arm x9999 fluffy", '"fluffy" is not a number of copies such as x2, a color such as @red, stuffing such as "stuff 50%", or "panel".'],
    ["piece body x9999", "The pattern already has a piece named body."],
  ])("does not count the copies of %s", (line, message) => {
    expect(problems(`piece Body\n1: 6 sc in mc\n${line}\n1: 6 sc in mc\n2: foo`)).toEqual([
      `3: ${message}`,
      '5: The notation has no stitch named "foo". It has sc, hdc, dc, sl st, inc, and dec.',
    ]);
  });

  it("counts the rounds that have a problem, too", () => {
    const rounds = Array.from({ length: 1500 }, (_, i) => `${i + 2}: ${900 + (i % 2)} sc`);
    const { stitches, problems: found } = piece("1: 900 sc in mc", ...rounds);
    expect(stitches).toBeLessThanOrEqual(MAX_STITCHES);
    expect(found.at(-1)?.message).toBe(`The pattern has more than ${MAX_STITCHES} stitches.`);
  });
});

it("reads an empty pattern", () => {
  expect(parsePattern("\r\n // nothing\r\n")).toEqual({ pieces: [], seams: [], top: null, front: null, frontLine: null, stitches: 0, problems: [] });
});

it("reads tabs and every kind of line end", () => {
  const { pieces, problems: found } = parsePattern("piece\tA\tx2\r1:\t6 sc in mc");
  expect(found).toEqual([]);
  expect(pieces.map((p) => p.rounds.length)).toEqual([1, 1]);
});

it("reads the example of the page without a problem", () => {
  const { pieces, seams, problems: found } = parsePattern(readFileSync(new URL("example.txt", import.meta.url), "utf8"));
  expect(found).toEqual([]);
  expect(pieces.map((p) => `${p.name}.${p.copy}`)).toEqual(["Stem.1", "Cap.1", "Spot.1", "Spot.2", "Spot.3"]);
  expect(seams).toHaveLength(4);
});

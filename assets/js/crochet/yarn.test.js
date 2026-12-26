import { describe, expect, it } from "vitest";
import { DEFAULT_YARN, isYarn, PILE_CUT, pileMap, plyMap, stitchMesh, TEXTURE_SIZE, YARNS } from "./yarn.js";

/**
 * @typedef {import("./yarn.js").Yarn} Yarn
 * @typedef {import("./yarn.js").StitchMesh} StitchMesh
 */

/** The mesh of a yarn at its finest.
 *  @param {Yarn} yarn */
const mesh = (yarn) => stitchMesh(yarn, /** @type {import("./yarn.js").Detail} */ (yarn.detail[0]));

/** How thick a part of a mesh is, from its front to its back.
 *  @param {StitchMesh} mesh @param {number} from @param {number} to Both
 *    are places in the indices. */
function depth({ positions, indices }, from, to) {
  const values = indices.slice(from, to).map((i) => positions[3 * i + 2] ?? 0);
  return values.reduce((a, b) => Math.max(a, b)) - values.reduce((a, b) => Math.min(a, b));
}

/** The green of every pixel, which an alpha map reads.
 *  @param {Uint8Array} data */
const greens = (data) => Array.from({ length: TEXTURE_SIZE * TEXTURE_SIZE }, (_, i) => (data[4 * i + 1] ?? 0) / 255);

describe("the table of yarns", () => {
  it.each(Object.entries(YARNS))("draws every size of piece in %s", (_, yarn) => {
    const limits = yarn.detail.map((row) => row.limit);
    expect(limits).toEqual([...limits].sort((a, b) => a - b));
    expect(limits.at(-1)).toBe(Infinity);
  });

  it("knows only its own names", () => {
    expect(isYarn(DEFAULT_YARN)).toBe(true);
    for (const name of ["", "Worsted", "constructor", "__proto__", null]) expect(isYarn(name)).toBe(false);
  });
});

describe("the mesh of a stitch", () => {
  it.each(Object.entries(YARNS))("is complete in %s", (_, yarn) => {
    for (const detail of yarn.detail) {
      const { positions, normals, uvs, colors, indices, strands } = stitchMesh(yarn, detail);
      const count = positions.length / 3;
      expect([normals.length, uvs.length, colors.length]).toEqual([3 * count, 2 * count, 4 * count]);
      expect([positions, normals, uvs, colors].every((list) => list.every(Number.isFinite))).toBe(true);
      expect(indices.every((i) => i < count)).toBe(true);
      expect(indices).toHaveLength(strands * (1 + detail.shells));
    }
  });

  it("is thicker in chenille than in worsted", () => {
    const [thin, thick] = [mesh(YARNS.worsted), mesh(YARNS.chenille)].map((m) => depth(m, 0, m.indices.length));
    expect(thick).toBeGreaterThan(thin ?? Infinity);
  });

  it("keeps its thickness when a large piece draws no pile", () => {
    const detail = YARNS.chenille.detail[2];
    expect(detail.shells).toBe(0);
    const fine = mesh(YARNS.chenille);
    const coarse = stitchMesh(YARNS.chenille, detail);
    expect(depth(coarse, 0, coarse.strands) / depth(fine, 0, fine.indices.length)).toBeCloseTo(1, 1);
  });

  it("has pile around the strands of chenille only", () => {
    const { shells = 0 } = YARNS.chenille.detail[0];
    const chenille = mesh(YARNS.chenille);
    let last = depth(chenille, 0, chenille.strands);
    for (let shell = 1; shell <= shells; shell++) {
      const next = depth(chenille, shell * chenille.strands, (shell + 1) * chenille.strands);
      expect(next).toBeGreaterThan(last);
      last = next;
    }
    const worsted = mesh(YARNS.worsted);
    expect(worsted.indices).toHaveLength(worsted.strands);
  });

  it.each(YARNS.chenille.detail.filter((row) => row.shells))("shows fewer fibers in each layer of the pile up to $limit stitches", (detail) => {
    const { colors, indices, strands } = stitchMesh(YARNS.chenille, detail);
    const heights = greens(pileMap());
    /** The part of the texture that a layer shows.
     *  @param {number} shell */
    const cover = (shell) => {
      const factor = colors[4 * (indices[shell * strands] ?? 0) + 3] ?? 0;
      return heights.filter((height) => height * factor > PILE_CUT).length / heights.length;
    };
    const covers = Array.from({ length: detail.shells }, (_, i) => cover(i + 1));
    expect(covers[0]).toBeGreaterThan(0.9);
    for (let i = 1; i < covers.length; i++) expect(covers[i]).toBeLessThan(covers[i - 1] ?? 0);
    expect(covers.at(-1)).toBeLessThan(0.05);
    expect(covers.at(-1)).toBeGreaterThan(0);
  });
});

describe("textures", () => {
  it("always look the same", () => {
    expect(pileMap()).toEqual(pileMap());
  });

  it("groove a twisted strand once for each ply", () => {
    const data = plyMap(3);
    const reds = Array.from({ length: TEXTURE_SIZE }, (_, i) => data[4 * i] ?? 0);
    // The slope runs down along each ply and jumps up in the groove.
    const grooves = reds.filter((red, i) => red > 128 && (reds.at(i - 1) ?? 0) <= 128);
    expect(grooves).toHaveLength(3);
  });

  it("join at their edges", () => {
    const heights = greens(pileMap());
    let edge = 0;
    let inside = 0;
    for (let row = 0; row < TEXTURE_SIZE; row++) {
      const at = (/** @type {number} */ column) => heights[row * TEXTURE_SIZE + column] ?? 0;
      edge += Math.abs(at(0) - at(TEXTURE_SIZE - 1));
      inside += Math.abs(at(100) - at(101));
    }
    expect(edge).toBeLessThan(2 * inside);
  });
});

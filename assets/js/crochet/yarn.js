// The yarns that the viewer can draw. A yarn sets how thick the strands of
// a stitch are and what their surface looks like. The module computes the
// mesh of one stitch and the textures of its strands as plain arrays. It
// does not touch the DOM or Three.js, so its tests run in Node.

/**
 * @typedef {object} Yarn Lengths are in widths of a stitch.
 * @property {string} label
 * @property {number} thick The radius of the two strands on the right side.
 * @property {number} bar The radius of the strand on the wrong side.
 * @property {number} taper How early a strand narrows toward its ends. A
 *   strand with a small value is as thick as it can be almost everywhere.
 * @property {number} plies The plies that twist into a strand, or 0 for a
 *   strand without grooves.
 * @property {number} pile How far the fibers stand out from a strand.
 * @property {readonly Detail[]} detail How finely to draw the yarn. Each
 *   piece takes the first row whose limit holds its stitches.
 *
 * @typedef {object} Detail
 * @property {number} limit
 * @property {number} sides The corners around a strand.
 * @property {number} steps The segments along a strand.
 * @property {number} shells The layers that draw the pile.
 *
 * @typedef {object} StitchMesh A mesh of triangles.
 * @property {Float32Array} positions
 * @property {Float32Array} normals
 * @property {Float32Array} uvs Once around the strand, and once along it.
 * @property {Float32Array} colors The light that reaches each vertex as red,
 *   green, and blue, and then the factor that pileMap() needs there.
 * @property {number[]} indices The strands, and then the layers of the pile.
 * @property {number} strands How many of the indices belong to the strands.
 */

/** The yarns by the names that a link holds. A link can outlive a change to
 *  the table, so a name keeps its meaning. */
export const YARNS = /** @type {const} @satisfies {Record<string, Yarn>} */ ({
  worsted: {
    label: "Worsted", thick: 0.26, bar: 0.34, taper: 0.4, plies: 3, pile: 0,
    detail: [
      { limit: 500, sides: 12, steps: 20, shells: 0 },
      { limit: 4_000, sides: 8, steps: 10, shells: 0 },
      { limit: Infinity, sides: 4, steps: 4, shells: 0 },
    ],
  },
  chenille: {
    label: "Chenille", thick: 0.27, bar: 0.36, taper: 0.55, plies: 0, pile: 0.12,
    detail: [
      { limit: 500, sides: 9, steps: 9, shells: 6 },
      { limit: 4_000, sides: 6, steps: 5, shells: 3 },
      { limit: Infinity, sides: 4, steps: 4, shells: 0 },
    ],
  },
});

/** @typedef {keyof typeof YARNS} YarnName */

/** The yarn of a link that does not name one.
 *  @type {YarnName} */
export const DEFAULT_YARN = "worsted";

/** @param {string | null} name @returns {name is YarnName} */
export function isYarn(name) {
  return name !== null && Object.hasOwn(YARNS, name);
}

/** The width and the height of each texture, in pixels. */
export const TEXTURE_SIZE = 256;

/** The value of a pixel that pileMap() shows, after the factor of a vertex
 *  multiplies it. */
export const PILE_CUT = 0.5;

/**
 * Models one stitch. On the right side, two strands of yarn rise from the
 * same stitch below and lean apart into a V. On the wrong side, a strand
 * lies across the stitch. The mesh fills the unit square that the matrices
 * of a Shape place.
 * @param {Yarn} yarn @param {Detail} detail
 * @returns {StitchMesh}
 */
export function stitchMesh({ thick, bar, taper, pile }, { sides, steps, shells }) {
  /** @type {number[]} */
  const positions = [];
  /** @type {number[]} */
  const normals = [];
  /** @type {number[]} */
  const uvs = [];
  /** @type {number[]} */
  const colors = [];
  /** @type {number[]} */
  const indices = [];
  let strands = 0;
  /** @param {number} hand @returns {(t: number) => [number, number, number]} */
  const leg = (hand) => (t) => [
    hand * (0.06 + 0.22 * Math.sin((Math.PI / 2) * t)),
    -0.16 + 1.38 * t,
    0.05 + 0.13 * Math.sin(Math.PI * t),
  ];
  /** @type {(t: number) => [number, number, number]} */
  const across = (t) => [0.62 - 1.24 * t, 0.5, -0.16 - 0.14 * Math.sin(Math.PI * t)];
  for (let shell = 0; shell <= shells; shell++) {
    // Without layers, the strand itself is as thick as its pile.
    const level = shells ? shell / shells : 1;
    const cut = shell ? (shell - 0.5) / shells : 0;
    for (const [strand, twist, radius] of /** @type {const} */ ([[leg(-1), -1, thick], [leg(1), 1, thick], [across, 1, bar]])) {
      addTube(strand, twist, radius, level, cut);
    }
    if (shell === 0) strands = indices.length;
  }
  return {
    positions: Float32Array.from(positions),
    normals: Float32Array.from(normals),
    uvs: Float32Array.from(uvs),
    colors: Float32Array.from(colors),
    indices,
    strands,
  };

  /** Adds a strand, or a layer of the pile around it.
   *  @param {(t: number) => [number, number, number]} strand
   *  @param {number} twist The direction in which its plies turn.
   *  @param {number} radius
   *  @param {number} level From 0 at the strand to 1 at the ends of the
   *    longest fibers.
   *  @param {number} cut The height that a fiber must reach to show in a
   *    layer of the pile, or 0 for a strand. */
  function addTube(strand, twist, radius, level, cut) {
    const start = positions.length / 3;
    for (let i = 0; i <= steps; i++) {
      const t = i / steps;
      const [x, y, z] = strand(t);
      const [ax, ay, az] = strand(Math.max(0, t - 0.05));
      const [bx, by, bz] = strand(Math.min(1, t + 0.05));
      const length = Math.hypot(bx - ax, by - ay, bz - az);
      const [dx, dy, dz] = [(bx - ax) / length, (by - ay) / length, (bz - az) / length];
      // Two directions across the strand.
      const flat = Math.hypot(dx, dy);
      const [ux, uy, uz] = [dy / flat, -dx / flat, 0];
      const [vx, vy, vz] = [uy * dz - uz * dy, uz * dx - ux * dz, ux * dy - uy * dx];
      // The strand narrows to a point at both ends, which closes its mesh.
      const bulge = Math.max(0, Math.sin(Math.PI * t)) ** taper;
      const reach = (radius + level * pile) * bulge;
      // The yarn darkens where it dips behind its neighbors, and the pile
      // darkens toward its roots.
      const light = (0.5 + 0.5 * bulge) * (pile ? 0.7 + 0.3 * level : 1);
      for (let s = 0; s <= sides; s++) {
        const cos = Math.cos((2 * Math.PI * s) / sides);
        const sin = Math.sin((2 * Math.PI * s) / sides);
        const n = [ux * cos + vx * sin, uy * cos + vy * sin, uz * cos + vz * sin];
        positions.push(x + reach * (n[0] ?? 0), y + reach * (n[1] ?? 0), z + reach * (n[2] ?? 0));
        normals.push(...n);
        uvs.push(s / sides, twist * t);
        // Less light reaches the back of a thick, fuzzy strand.
        const lit = pile ? light * (0.75 + 0.25 * Math.abs(n[2] ?? 0)) : light;
        colors.push(lit, lit, lit, cut ? PILE_CUT / cut : 1);
      }
    }
    for (let i = 0; i < steps; i++) {
      for (let s = 0; s < sides; s++) {
        const a = start + i * (sides + 1) + s;
        const b = a + sides + 1;
        indices.push(a, b, a + 1, a + 1, b, b + 1);
      }
    }
  }
}

/** Draws the grooves between the twisted plies of a strand as a normal map.
 *  @param {number} plies
 *  @returns {Uint8Array<ArrayBuffer>} Four bytes for each pixel. */
export function plyMap(plies) {
  // The part of a ply where its groove turns back up. A sharp groove shows
  // the pixels of the texture up close.
  const groove = 0.12;
  return texture((u, v) => {
    const phase = plies * u + 2 * v;
    // Each ply is round, so its slope runs from 1 to -1.
    const at = phase - Math.floor(phase);
    const slope = at < groove ? (2 * at) / groove - 1 : 1 - (2 * (at - groove)) / (1 - groove);
    const across = -0.7 * slope;
    const along = -0.45 * slope;
    const up = 1 / Math.hypot(across, along, 1);
    return [0.5 + 0.5 * across * up, 0.5 + 0.5 * along * up, 0.5 + 0.5 * up];
  });
}

/** Draws how high the fibers of the pile reach, from 0 to 1. A layer of the
 *  pile shows a pixel whose fiber reaches the middle of the step from the
 *  layer before it, so the last layer shows the tips of the longest fibers.
 *  @returns {Uint8Array<ArrayBuffer>} Four bytes for each pixel. */
export function pileMap() {
  const around = 28;
  const along = 20;
  // A fixed sequence places the fibers, so the pile always looks the same.
  let seed = 1;
  const next = () => {
    seed = (seed * 48_271) % 2_147_483_647;
    return seed / 2_147_483_647;
  };
  const fibers = Array.from({ length: around * along }, () => ({ u: next(), v: next(), height: 0.45 + 0.55 * next() }));
  return texture((u, v) => {
    const column = Math.floor(u * around);
    const row = Math.floor(v * along);
    let height = 0;
    for (let r = row - 1; r <= row + 1; r++) {
      for (let c = column - 1; c <= column + 1; c++) {
        // The texture repeats, so its last fibers are next to its first.
        const fiber = fibers[((r + along) % along) * around + ((c + around) % around)];
        if (!fiber) continue;
        const distance = Math.hypot(u * around - c - fiber.u, v * along - r - fiber.v);
        height = Math.max(height, fiber.height - 0.75 * distance);
      }
    }
    return [height, height, height];
  });
}

/** @param {(u: number, v: number) => [number, number, number]} pixel The
 *    red, the green, and the blue, from 0 to 1.
 *  @returns {Uint8Array<ArrayBuffer>} */
function texture(pixel) {
  const data = new Uint8Array(4 * TEXTURE_SIZE * TEXTURE_SIZE);
  for (let row = 0; row < TEXTURE_SIZE; row++) {
    for (let column = 0; column < TEXTURE_SIZE; column++) {
      const [r, g, b] = pixel(column / TEXTURE_SIZE, row / TEXTURE_SIZE);
      data.set([255 * r, 255 * g, 255 * b, 255], 4 * (row * TEXTURE_SIZE + column));
    }
  }
  return data;
}

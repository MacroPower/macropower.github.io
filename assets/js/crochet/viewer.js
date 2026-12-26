// Draws one crocheted piece with Three.js and lets a visitor turn it. The
// viewer paints a frame only after a change, so a page at rest costs
// nothing.

import {
  BufferAttribute, BufferGeometry, Color, DataTexture, DirectionalLight, DoubleSide, HemisphereLight,
  InstancedMesh, LinearFilter, LinearMipmapLinearFilter, Mesh, MeshStandardMaterial, PerspectiveCamera,
  RepeatWrapping, RGBAFormat, Scene, Vector2, WebGLRenderer,
} from "three";
import { shapePiece } from "./geometry.js";

/** @typedef {import("./notation.js").Piece} Piece */

/** The view of the camera around the middle of the piece. Yaw and pitch
 *  are in radians, and zoom 1 fits the whole piece. */
const START = /** @type {Readonly<{ yaw: number, pitch: number, zoom: number }>} */ ({ yaw: 0.45, pitch: 0.42, zoom: 1 });
const MAX_PITCH = 1.5;
const MIN_ZOOM = 0.6;
const MAX_ZOOM = 8;
/** How far one arrow key turns the piece, in radians. The side in view
 *  follows the arrow, as it follows a drag. */
const KEY_TURN = Math.PI / 18;
/** How much one button or key press zooms. */
export const ZOOM_STEP = 1.25;
/** How finely to draw the yarn. Each piece takes the first row whose limit
 *  holds its stitches.
 *  @type {readonly { limit: number, sides: number, steps: number }[]} */
const DETAIL = [
  { limit: 500, sides: 12, steps: 20 },
  { limit: 4_000, sides: 8, steps: 10 },
  { limit: Infinity, sides: 4, steps: 4 },
];
/** How much light reaches the fabric in the gaps between the stitches. */
const SHADE = 0.42;
const FIELD_OF_VIEW = 28;

/**
 * @typedef {object} Viewer
 * @property {(piece: Piece | null) => void} show Draws the piece and keeps
 *   the view, or clears the canvas.
 * @property {(factor: number) => void} zoomBy
 * @property {() => void} reset Returns to the first view.
 */

/**
 * @param {HTMLCanvasElement} canvas
 * @returns {Viewer | null} Null when the browser cannot draw in 3D.
 */
export function createViewer(canvas) {
  // Three.js logs an error when it cannot get a context, so ask first.
  const context = canvas.getContext("webgl2", { alpha: true, antialias: true });
  if (!context) return null;
  const renderer = new WebGLRenderer({ canvas, context, alpha: true });
  const scene = new Scene();
  const camera = new PerspectiveCamera(FIELD_OF_VIEW);
  scene.add(camera);
  scene.add(new HemisphereLight(0xffffff, 0x8a7f78, 1.8));
  // The lights move with the camera, so every side of the piece is lit.
  const key = new DirectionalLight(0xfff6ea, 2.1);
  key.position.set(-0.7, 0.9, 0.8);
  const rim = new DirectionalLight(0xdfe8ff, 0.9);
  rim.position.set(0.9, 0.2, -0.3);
  camera.add(key, key.target, rim, rim.target);

  const yarn = new MeshStandardMaterial({ roughness: 0.95, normalMap: plyTexture(), normalScale: new Vector2(0.9, 0.9), vertexColors: true });
  const fabric = new MeshStandardMaterial({ roughness: 1, vertexColors: true, side: DoubleSide });
  /** @type {Map<number, BufferGeometry>} */
  const meshes = new Map();

  /** @type {{ stitches: InstancedMesh, skin: Mesh, center: readonly number[], radius: number } | null} */
  let model = null;
  let view = { ...START };
  let queued = false;

  new ResizeObserver(draw).observe(canvas);
  canvas.addEventListener("webglcontextrestored", draw);
  listen();
  return {
    show(piece) {
      if (model) {
        scene.remove(model.stitches, model.skin);
        model.stitches.dispose();
        model.skin.geometry.dispose();
        model = null;
      }
      if (piece) {
        model = build(piece);
        scene.add(model.stitches, model.skin);
      }
      draw();
    },
    zoomBy,
    reset() {
      view = { ...START };
      draw();
    },
  };

  /** @param {Piece} piece */
  function build(piece) {
    const shape = shapePiece(piece);
    const count = shape.colors.length;
    const { limit = 0, sides = 4, steps = 4 } = DETAIL.find((row) => count <= row.limit) ?? {};
    const mesh = meshes.get(limit) ?? stitchGeometry(sides, steps);
    meshes.set(limit, mesh);
    const stitches = new InstancedMesh(mesh, yarn, count);
    stitches.instanceMatrix.array.set(shape.stitches);
    // The whole piece is in view or none of it, so skip the bounds check.
    stitches.frustumCulled = false;
    /** @type {Map<string, Color>} */
    const known = new Map();
    const colors = shape.colors.map((hex) => {
      const color = known.get(hex) ?? new Color(hex);
      known.set(hex, color);
      return color;
    });
    for (const [i, color] of colors.entries()) stitches.setColorAt(i, color);

    const { positions, normals, indices, stitch } = shape.skin;
    const geometry = new BufferGeometry();
    geometry.setAttribute("position", new BufferAttribute(positions, 3));
    geometry.setAttribute("normal", new BufferAttribute(normals, 3));
    geometry.setIndex(new BufferAttribute(indices, 1));
    const shade = new Float32Array(3 * stitch.length);
    for (const [i, owner] of stitch.entries()) {
      const color = colors[owner] ?? new Color();
      shade.set([SHADE * color.r, SHADE * color.g, SHADE * color.b], 3 * i);
    }
    geometry.setAttribute("color", new BufferAttribute(shade, 3));
    const skin = new Mesh(geometry, fabric);
    skin.frustumCulled = false;
    return { stitches, skin, center: shape.center, radius: shape.radius };
  }

  /** Paints the next frame. Several calls before it paint once. */
  function draw() {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => {
      queued = false;
      paint();
    });
  }

  function paint() {
    const { clientWidth, clientHeight } = canvas;
    if (!clientWidth || !clientHeight) return;
    const ratio = Math.min(window.devicePixelRatio, 2);
    renderer.setPixelRatio(ratio);
    renderer.setSize(clientWidth, clientHeight, false);
    if (model) {
      const { center, radius } = model;
      const [x = 0, y = 0, z = 0] = center;
      camera.aspect = clientWidth / clientHeight;
      const half = (FIELD_OF_VIEW * Math.PI) / 360;
      const narrow = Math.atan(Math.tan(half) * Math.min(1, camera.aspect));
      // Zoom changes the lens, not the distance, so the camera never
      // enters the piece.
      const distance = (1.06 * radius) / Math.sin(narrow);
      camera.zoom = view.zoom;
      camera.near = Math.max(distance - 1.1 * radius, 0.01);
      camera.far = distance + 1.1 * radius;
      camera.position.set(
        x + distance * Math.cos(view.pitch) * Math.sin(view.yaw),
        y + distance * Math.sin(view.pitch),
        z + distance * Math.cos(view.pitch) * Math.cos(view.yaw),
      );
      camera.lookAt(x, y, z);
      camera.updateProjectionMatrix();
    }
    renderer.render(scene, camera);
  }

  /** @param {number} yaw @param {number} pitch */
  function turnBy(yaw, pitch) {
    view.yaw = (view.yaw + yaw) % (2 * Math.PI);
    view.pitch = clamp(view.pitch + pitch, -MAX_PITCH, MAX_PITCH);
    draw();
  }

  /** @param {number} factor */
  function zoomBy(factor) {
    view.zoom = clamp(view.zoom * factor, MIN_ZOOM, MAX_ZOOM);
    draw();
  }

  function listen() {
    /** The pointers that touch the canvas, by their ids.
     *  @type {Map<number, { x: number, y: number }>} */
    const down = new Map();
    canvas.addEventListener("pointerdown", (event) => {
      if (event.button !== 0) return;
      canvas.setPointerCapture(event.pointerId);
      down.set(event.pointerId, { x: event.clientX, y: event.clientY });
    });
    canvas.addEventListener("pointermove", (event) => {
      const last = down.get(event.pointerId);
      if (!last) return;
      const now = { x: event.clientX, y: event.clientY };
      const [other] = [...down].filter(([id]) => id !== event.pointerId).map(([, point]) => point);
      down.set(event.pointerId, now);
      if (other) {
        const before = Math.hypot(last.x - other.x, last.y - other.y);
        const after = Math.hypot(now.x - other.x, now.y - other.y);
        if (before > 0) zoomBy(after / before);
        return;
      }
      // A drag across the canvas turns the piece half around. A close view
      // turns more slowly.
      const speed = Math.PI / Math.min(canvas.clientWidth, canvas.clientHeight) / Math.max(1, view.zoom);
      turnBy((last.x - now.x) * speed, (now.y - last.y) * speed);
    });
    for (const type of /** @type {const} */ (["pointerup", "pointercancel", "lostpointercapture"])) {
      canvas.addEventListener(type, (event) => down.delete(event.pointerId));
    }
    canvas.addEventListener("wheel", (event) => {
      // The wheel scrolls the page until the visitor clicks the model. A
      // pinch on a touchpad arrives as a wheel event with Ctrl.
      if (!event.ctrlKey && document.activeElement !== canvas) return;
      event.preventDefault();
      const lines = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
      zoomBy(Math.exp(clamp(-event.deltaY * lines * (event.ctrlKey ? 0.01 : 0.0015), -0.5, 0.5)));
    }, { passive: false });
    canvas.addEventListener("keydown", (event) => {
      if (event.ctrlKey || event.altKey || event.metaKey) return;
      if (event.key === "ArrowLeft") turnBy(KEY_TURN, 0);
      else if (event.key === "ArrowRight") turnBy(-KEY_TURN, 0);
      else if (event.key === "ArrowUp") turnBy(0, -KEY_TURN);
      else if (event.key === "ArrowDown") turnBy(0, KEY_TURN);
      else if (event.key === "+" || event.key === "=") zoomBy(ZOOM_STEP);
      else if (event.key === "-") zoomBy(1 / ZOOM_STEP);
      else if (event.key === "0") {
        view = { ...START };
        draw();
      } else return;
      event.preventDefault();
    });
  }
}

/** @param {number} value @param {number} min @param {number} max */
function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
}

/**
 * Models one stitch. On the right side, two strands of yarn rise from the
 * same stitch below and lean apart into a V. On the wrong side, a strand
 * lies across the stitch. The mesh fills the unit square that the matrices
 * of a Shape place.
 * @param {number} sides The corners around a strand.
 * @param {number} steps The segments along a strand.
 * @returns {BufferGeometry}
 */
function stitchGeometry(sides, steps) {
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
  /** @param {number} hand @returns {(t: number) => [number, number, number]} */
  const leg = (hand) => (t) => [
    hand * (0.06 + 0.22 * Math.sin((Math.PI / 2) * t)),
    -0.16 + 1.38 * t,
    0.05 + 0.13 * Math.sin(Math.PI * t),
  ];
  /** @type {(t: number) => [number, number, number]} */
  const bar = (t) => [0.62 - 1.24 * t, 0.5, -0.16 - 0.14 * Math.sin(Math.PI * t)];
  for (const [strand, twist, thick] of /** @type {const} */ ([[leg(-1), -1, 0.26], [leg(1), 1, 0.26], [bar, 1, 0.34]])) {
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
      const bulge = Math.max(0, Math.sin(Math.PI * t)) ** 0.4;
      const radius = thick * bulge;
      for (let s = 0; s <= sides; s++) {
        const cos = Math.cos((2 * Math.PI * s) / sides);
        const sin = Math.sin((2 * Math.PI * s) / sides);
        const n = [ux * cos + vx * sin, uy * cos + vy * sin, uz * cos + vz * sin];
        positions.push(x + radius * (n[0] ?? 0), y + radius * (n[1] ?? 0), z + radius * (n[2] ?? 0));
        normals.push(...n);
        uvs.push(s / sides, twist * t);
        // The yarn darkens where it dips behind its neighbors.
        const light = 0.5 + 0.5 * bulge;
        colors.push(light, light, light);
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
  const geometry = new BufferGeometry();
  geometry.setAttribute("position", new BufferAttribute(Float32Array.from(positions), 3));
  geometry.setAttribute("normal", new BufferAttribute(Float32Array.from(normals), 3));
  geometry.setAttribute("uv", new BufferAttribute(Float32Array.from(uvs), 2));
  geometry.setAttribute("color", new BufferAttribute(Float32Array.from(colors), 3));
  geometry.setIndex(indices);
  return geometry;
}

/** Draws the grooves between the twisted plies of the yarn as a normal map.
 *  @returns {DataTexture} */
function plyTexture() {
  const size = 256;
  const plies = 3;
  // The part of a ply where its groove turns back up. A sharp groove shows
  // the pixels of the texture up close.
  const groove = 0.12;
  const data = new Uint8Array(4 * size * size);
  for (let row = 0; row < size; row++) {
    for (let column = 0; column < size; column++) {
      const phase = plies * (column / size) + 2 * (row / size);
      // Each ply is round, so its slope runs from 1 to -1.
      const at = phase - Math.floor(phase);
      const slope = at < groove ? (2 * at) / groove - 1 : 1 - (2 * (at - groove)) / (1 - groove);
      const across = -0.7 * slope;
      const along = -0.45 * slope;
      const up = 1 / Math.hypot(across, along, 1);
      data.set([128 + 127 * across * up, 128 + 127 * along * up, 128 + 127 * up, 255], 4 * (row * size + column));
    }
  }
  const texture = new DataTexture(data, size, size, RGBAFormat);
  texture.wrapS = RepeatWrapping;
  texture.wrapT = RepeatWrapping;
  texture.magFilter = LinearFilter;
  texture.minFilter = LinearMipmapLinearFilter;
  texture.generateMipmaps = true;
  texture.anisotropy = 4;
  texture.needsUpdate = true;
  return texture;
}

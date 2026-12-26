// Draws one crocheted piece with Three.js and lets a visitor turn it. The
// viewer paints a frame only after a change, so a page at rest costs
// nothing.

import {
  BufferAttribute, BufferGeometry, Color, DataTexture, DirectionalLight, DoubleSide, HemisphereLight,
  InstancedMesh, LinearFilter, LinearMipmapLinearFilter, Mesh, MeshLambertMaterial,
  MeshStandardMaterial, PerspectiveCamera, RepeatWrapping, RGBAFormat, Scene, Vector2, WebGLRenderer,
} from "three";
import { shapePiece } from "./geometry.js";
import { PILE_CUT, pileMap, plyMap, stitchMesh, TEXTURE_SIZE, YARNS } from "./yarn.js";

/**
 * @typedef {import("three").Material} Material
 * @typedef {import("./notation.js").Piece} Piece
 * @typedef {import("./yarn.js").Detail} Detail
 * @typedef {import("./yarn.js").Yarn} Yarn
 * @typedef {import("./yarn.js").YarnName} YarnName
 */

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
/** How much light reaches the fabric in the gaps between the stitches. */
const SHADE = 0.42;
const FIELD_OF_VIEW = 28;

/**
 * @typedef {object} Viewer
 * @property {(piece: Piece | null, yarn: YarnName) => void} show Draws the
 *   piece in the yarn and keeps the view, or clears the canvas.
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

  const fabric = new MeshStandardMaterial({ roughness: 1, vertexColors: true, side: DoubleSide });
  /** The materials of each yarn that the page showed.
   *  @type {Map<YarnName, Material[]>} */
  const materials = new Map();
  /** @type {Map<Detail, BufferGeometry>} */
  const meshes = new Map();

  /** @type {{ stitches: InstancedMesh, skin: Mesh, center: readonly number[], radius: number } | null} */
  let model = null;
  let view = { ...START };
  let queued = false;

  new ResizeObserver(draw).observe(canvas);
  canvas.addEventListener("webglcontextrestored", draw);
  listen();
  return {
    show(piece, yarn) {
      if (model) {
        scene.remove(model.stitches, model.skin);
        model.stitches.dispose();
        model.skin.geometry.dispose();
        model = null;
      }
      if (piece) {
        model = build(piece, yarn);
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

  /** @param {Piece} piece @param {YarnName} name */
  function build(piece, name) {
    /** @type {Yarn} */
    const yarn = YARNS[name];
    const shape = shapePiece(piece);
    const count = shape.colors.length;
    const detail = /** @type {Detail} */ (yarn.detail.find((row) => count <= row.limit));
    const mesh = meshes.get(detail) ?? stitchGeometry(yarn, detail);
    meshes.set(detail, mesh);
    const material = materials.get(name) ?? yarnMaterials(yarn);
    materials.set(name, material);
    const stitches = new InstancedMesh(mesh, material, count);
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
    return { stitches, skin, center: shape.center, radius: shape.radius + yarn.pile };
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
 * @param {Yarn} yarn
 * @returns {Material[]} The material of the strands, and then the one of
 *   their pile.
 */
function yarnMaterials({ plies, pile }) {
  // Pile scatters the light, so a strand that has it does not shine.
  const strands = pile
    ? new MeshLambertMaterial({ vertexColors: true })
    : new MeshStandardMaterial({ roughness: 0.95, vertexColors: true });
  if (plies) {
    strands.normalMap = repeating(plyMap(plies));
    strands.normalScale = new Vector2(0.9, 0.9);
  }
  if (!pile) return [strands];
  const heights = repeating(pileMap());
  // Mipmaps average the heights of the fibers, so from a distance no pixel
  // passes the test of the outer layers and the pile looks smooth.
  heights.minFilter = LinearFilter;
  heights.generateMipmaps = false;
  return [strands, new MeshLambertMaterial({ vertexColors: true, alphaMap: heights, alphaTest: PILE_CUT })];
}

/** @param {Yarn} yarn @param {Detail} detail @returns {BufferGeometry} */
function stitchGeometry(yarn, detail) {
  const { positions, normals, uvs, colors, indices, strands } = stitchMesh(yarn, detail);
  const geometry = new BufferGeometry();
  geometry.setAttribute("position", new BufferAttribute(positions, 3));
  geometry.setAttribute("normal", new BufferAttribute(normals, 3));
  geometry.setAttribute("uv", new BufferAttribute(uvs, 2));
  geometry.setAttribute("color", new BufferAttribute(colors, 4));
  geometry.setIndex(indices);
  geometry.addGroup(0, strands, 0);
  if (indices.length > strands) geometry.addGroup(strands, indices.length - strands, 1);
  return geometry;
}

/** @param {Uint8Array<ArrayBuffer>} data @returns {DataTexture} */
function repeating(data) {
  const texture = new DataTexture(data, TEXTURE_SIZE, TEXTURE_SIZE, RGBAFormat);
  texture.wrapS = RepeatWrapping;
  texture.wrapT = RepeatWrapping;
  texture.magFilter = LinearFilter;
  texture.minFilter = LinearMipmapLinearFilter;
  texture.generateMipmaps = true;
  texture.anisotropy = 4;
  texture.needsUpdate = true;
  return texture;
}

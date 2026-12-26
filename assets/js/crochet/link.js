// The share link. The fragment of the URL holds the whole pattern as
// `#p=<raw DEFLATE in unpadded base64url>`, so no server ever sees it. A
// yarn other than the default follows as `&yarn=<name>`. The link can come
// from a stranger, so reading one never inflates more than a pattern can
// hold.

import { MAX_TEXT } from "./notation.js";
import { DEFAULT_YARN, isYarn } from "./yarn.js";

/** @typedef {import("./yarn.js").YarnName} YarnName */

/** The longest compressed pattern that a link holds, in characters. */
export const MAX_LINK = 16_000;
// UTF-8 takes at most three bytes for each UTF-16 unit of a string.
const MAX_BYTES = 3 * MAX_TEXT;

/** The page cannot read a pattern from the link, or write one to it. */
export class LinkError extends Error {}

/**
 * @param {string} text
 * @param {YarnName} [yarn]
 * @returns {Promise<string>} The fragment, with its #.
 * @throws {LinkError} The pattern is too long for a link.
 */
export async function patternToHash(text, yarn = DEFAULT_YARN) {
  if (text.length > MAX_TEXT) throw new LinkError("The pattern is too long for a link.");
  const bytes = await transform(new TextEncoder().encode(text), new CompressionStream("deflate-raw"), Infinity);
  let binary = "";
  for (const byte of bytes) binary += String.fromCharCode(byte);
  const payload = btoa(binary).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
  if (payload.length > MAX_LINK) throw new LinkError("The pattern is too long for a link.");
  return `#p=${payload}${yarn === DEFAULT_YARN ? "" : `&yarn=${yarn}`}`;
}

/**
 * @param {string} hash The fragment of a URL, with or without its #.
 * @returns {Promise<string | null>} The pattern, or null for a fragment
 *   that is not a share link.
 * @throws {LinkError} The link is damaged or too long.
 */
export async function hashToPattern(hash) {
  const payload = new URLSearchParams(hash.replace(/^#/, "")).get("p");
  if (payload === null) return null;
  if (payload.length > MAX_LINK || !/^[\w-]+$/.test(payload)) throw new LinkError("The link is damaged.");
  let text;
  try {
    const binary = atob(payload.replaceAll("-", "+").replaceAll("_", "/"));
    const bytes = await transform(Uint8Array.from(binary, (c) => c.charCodeAt(0)), new DecompressionStream("deflate-raw"), MAX_BYTES);
    text = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(bytes);
  } catch (err) {
    throw new LinkError("The link is damaged.", { cause: err });
  }
  if (text.length > MAX_TEXT) throw new LinkError("The link is damaged.");
  return text;
}

/**
 * @param {string} hash The fragment of a URL, with or without its #.
 * @returns {YarnName} The default for a link that does not name a yarn of
 *   the page.
 */
export function hashToYarn(hash) {
  const name = new URLSearchParams(hash.replace(/^#/, "")).get("yarn");
  return isYarn(name) ? name : DEFAULT_YARN;
}

/**
 * Pipes bytes through a compression stream and stops when the output
 * passes the limit.
 * @param {Uint8Array<ArrayBuffer>} bytes
 * @param {CompressionStream | DecompressionStream} stream
 * @param {number} limit
 * @returns {Promise<Uint8Array>}
 */
async function transform(bytes, stream, limit) {
  const reader = new Blob([bytes]).stream().pipeThrough(stream).getReader();
  /** @type {Uint8Array[]} */
  const chunks = [];
  let size = 0;
  for (let next = await reader.read(); !next.done; next = await reader.read()) {
    size += next.value.length;
    if (size > limit) {
      await reader.cancel();
      throw new LinkError("The pattern is too long.");
    }
    chunks.push(next.value);
  }
  const out = new Uint8Array(size);
  let at = 0;
  for (const chunk of chunks) {
    out.set(chunk, at);
    at += chunk.length;
  }
  return out;
}

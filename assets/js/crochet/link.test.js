import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { hashToPattern, hashToYarn, LinkError, MAX_LINK, patternToHash } from "./link.js";
import { MAX_TEXT } from "./notation.js";

const example = readFileSync(new URL("example.txt", import.meta.url), "utf8");

/** @param {Uint8Array<ArrayBuffer>} bytes The raw DEFLATE of a link. */
const toLink = (bytes) => `#p=${Buffer.from(bytes).toString("base64url")}`;

/** @param {Uint8Array<ArrayBuffer>} bytes */
const deflate = async (bytes) =>
  new Uint8Array(await new Response(new Blob([bytes]).stream().pipeThrough(new CompressionStream("deflate-raw"))).arrayBuffer());

describe("share links", () => {
  it.each([["the example", example], ["an empty pattern", ""], ["other scripts", "// Gr\u00fc\u00dfe \u7de8\u307f\u7269 \u{1f9f6}\n\n  color a #fff"]])(
    "keep %s", async (_, text) => {
      const hash = await patternToHash(text);
      expect(hash).toMatch(/^#p=[\w-]+$/);
      expect(await hashToPattern(hash)).toBe(text);
    });

  it("are shorter than the pattern", async () => {
    expect((await patternToHash(example)).length).toBeLessThan(example.length * 0.7);
  });

  it("keep the yarn beside the pattern", async () => {
    const hash = await patternToHash(example, "chenille");
    expect(hash).toMatch(/^#p=[\w-]+&yarn=chenille$/);
    expect(await hashToPattern(hash)).toBe(example);
    expect(hashToYarn(hash)).toBe("chenille");
  });

  it("do not name the default yarn", async () => {
    const hash = await patternToHash(example, "worsted");
    expect(hash).toBe(await patternToHash(example));
    expect(hashToYarn(hash)).toBe("worsted");
  });

  it("do not match another fragment", async () => {
    expect(await hashToPattern("")).toBeNull();
    expect(await hashToPattern("#up-main")).toBeNull();
  });

  // The pattern in this link must open for as long as links exist.
  it("open a link from the first version", async () => {
    expect(await hashToPattern("#p=K8hMTU5VcOQytFIwUyhOVsjMU8hN5jKyAjKSFSrMuAA")).toBe("piece A\n1: 6 sc in mc\n2: inc x6\n");
  });
});

describe("hostile links", () => {
  it.each(["", "silk", "constructor", "<b>"])("fall back to worsted for the yarn %j", (name) => {
    expect(hashToYarn(`#p=AAAA&yarn=${encodeURIComponent(name)}`)).toBe("worsted");
  });

  it.each([["no data", "#p="], ["other characters", "#p=a%20b"], ["bytes that are not DEFLATE", "#p=____"], ["one lone character", "#p=A"], ["too much data", `#p=${"A".repeat(MAX_LINK + 1)}`]])(
    "refuse %s", async (_, hash) => {
      await expect(hashToPattern(hash)).rejects.toThrow(LinkError);
    });

  it("refuse a cut link", async () => {
    const hash = await patternToHash(example);
    await expect(hashToPattern(hash.slice(0, -20))).rejects.toThrow(LinkError);
  });

  it("refuse text that is not UTF-8", async () => {
    await expect(hashToPattern(toLink(await deflate(new Uint8Array([0xff, 0xfe]))))).rejects.toThrow(LinkError);
  });

  it("refuse a small link that inflates to a huge text", async () => {
    const bomb = toLink(await deflate(new Uint8Array(8_000_000).fill(32)));
    expect(bomb.length).toBeLessThan(MAX_LINK);
    await expect(hashToPattern(bomb)).rejects.toThrow(LinkError);
    const over = toLink(await deflate(new Uint8Array(MAX_TEXT + 1).fill(32)));
    await expect(hashToPattern(over)).rejects.toThrow(LinkError);
  });

  it("refuse to write a pattern that no link can hold", async () => {
    await expect(patternToHash(" ".repeat(MAX_TEXT + 1))).rejects.toThrow(LinkError);
    let seed = 1;
    const noise = Array.from({ length: MAX_TEXT }, () => {
      seed = (seed * 48271) % 2147483647;
      return String.fromCharCode(33 + (seed % 94));
    }).join("");
    await expect(patternToHash(noise)).rejects.toThrow(LinkError);
  });
});

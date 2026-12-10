import { afterEach, describe, expect, it } from "vitest";
import {
  GALLERY_POSITION_MAX_AGE_MS,
  readGalleryPosition,
  writeGalleryPosition,
} from "./galleryPosition";

const position = {
  cursor: "abc",
  lead: 24,
  anchorSlot: 24,
  offsetRatio: 0.5,
};

afterEach(() => sessionStorage.clear());

describe("gallery position", () => {
  it("reads back what was written", () => {
    writeGalleryPosition("k", position, 1000);
    expect(readGalleryPosition("k", 2000)).toEqual(position);
  });

  it("forgets a position when given null", () => {
    writeGalleryPosition("k", position);
    writeGalleryPosition("k", null);
    expect(readGalleryPosition("k")).toBe(null);
  });

  it("ignores and removes an old position", () => {
    writeGalleryPosition("k", position, 0);
    expect(readGalleryPosition("k", GALLERY_POSITION_MAX_AGE_MS + 1)).toBe(
      null,
    );
    expect(sessionStorage.length).toBe(0);
  });

  it("ignores malformed data", () => {
    sessionStorage.setItem("imgdd:gallery-position:k", "{nope");
    expect(readGalleryPosition("k")).toBe(null);
    sessionStorage.setItem(
      "imgdd:gallery-position:k",
      JSON.stringify({ ...position, lead: -1, savedAt: Date.now() }),
    );
    expect(readGalleryPosition("k")).toBe(null);
  });

  it("keeps galleries apart", () => {
    writeGalleryPosition("a", position);
    expect(readGalleryPosition("b")).toBe(null);
  });
});

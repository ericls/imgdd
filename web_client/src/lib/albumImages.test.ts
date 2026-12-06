import { describe, expect, it } from "vitest";
import { appendAlbumImages, lastAlbumImageNumber } from "./albumImages";

const album = (numbers: number[], imageCount = numbers.length) => ({
  title: "run",
  imageCount,
  images: numbers.map((number) => ({ number })),
});

describe("appendAlbumImages", () => {
  it("adds new images at the end and counts them", () => {
    const result = appendAlbumImages(album([1, 3], 5), [
      { number: 4 },
      { number: 6 },
    ]);
    expect(result.images.map((i) => i.number)).toEqual([1, 3, 4, 6]);
    expect(result.imageCount).toBe(7);
    expect(result.title).toBe("run");
  });

  it("skips images already listed, so a late poll result is harmless", () => {
    const result = appendAlbumImages(album([1, 2, 3]), [
      { number: 3 },
      { number: 4 },
    ]);
    expect(result.images.map((i) => i.number)).toEqual([1, 2, 3, 4]);
    expect(result.imageCount).toBe(4);
  });

  it("returns the album unchanged when nothing is new", () => {
    const original = album([1, 2]);
    const none: { number: number }[] = [];
    expect(appendAlbumImages(original, none)).toBe(original);
    expect(appendAlbumImages(original, [{ number: 2 }])).toBe(original);
  });

  it("fills an empty album", () => {
    const result = appendAlbumImages(album([]), [{ number: 1 }]);
    expect(result.images.map((i) => i.number)).toEqual([1]);
    expect(result.imageCount).toBe(1);
  });
});

describe("lastAlbumImageNumber", () => {
  it("is 0 for an empty list", () => {
    expect(lastAlbumImageNumber([])).toBe(0);
  });
  it("is the number of the last image", () => {
    expect(lastAlbumImageNumber([{ number: 2 }, { number: 7 }])).toBe(7);
  });
});

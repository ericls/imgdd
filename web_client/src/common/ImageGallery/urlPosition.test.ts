import { afterEach, describe, expect, it } from "vitest";
import {
  readPositionParams,
  withPositionParams,
  writePositionToHistory,
} from "./urlPosition";

const params = (s: string) => new URLSearchParams(s);

describe("readPositionParams", () => {
  it("reads the cursor, the slot and the offset into the row", () => {
    expect(readPositionParams(params("from=abc&at=36.25"))).toEqual({
      cursor: "abc",
      anchorSlot: 36,
      offsetRatio: 0.25,
    });
  });

  it("reads a first-row position without a cursor", () => {
    expect(readPositionParams(params("at=0.4"))).toEqual({
      cursor: null,
      anchorSlot: 0,
      offsetRatio: 0.4,
    });
  });

  it("ignores a missing, malformed or impossible position", () => {
    expect(readPositionParams(params("q=cat"))).toBe(null);
    expect(readPositionParams(params("from=abc"))).toBe(null);
    expect(readPositionParams(params("from=abc&at=x"))).toBe(null);
    expect(readPositionParams(params("from=abc&at=-3"))).toBe(null);
    // Past the first row a cursor is needed.
    expect(readPositionParams(params("at=12.5"))).toBe(null);
  });
});

describe("withPositionParams", () => {
  it("sets the position next to other params, and round-trips", () => {
    const next = withPositionParams(params("q=cat"), {
      cursor: "a/b+c=",
      anchorSlot: 36,
      offsetRatio: 0.254,
    });
    expect(next.get("q")).toBe("cat");
    expect(readPositionParams(params(next.toString()))).toEqual({
      cursor: "a/b+c=",
      anchorSlot: 36,
      offsetRatio: expect.closeTo(0.25, 5),
    });
  });

  it("never rounds the offset up into the next row", () => {
    const next = withPositionParams(params(""), {
      cursor: "c",
      anchorSlot: 3,
      offsetRatio: 0.999,
    });
    expect(Math.floor(Number(next.get("at")))).toBe(3);
  });

  it("removes the position when given null", () => {
    expect(
      withPositionParams(params("q=cat&from=a&at=3"), null).toString(),
    ).toBe("q=cat");
  });
});

describe("writePositionToHistory", () => {
  afterEach(() => window.history.replaceState(null, "", "/"));

  it("rewrites the current entry without adding one", () => {
    window.history.replaceState({ idx: 4 }, "", "/profile/images/list?q=cat");
    const length = window.history.length;
    writePositionToHistory({ cursor: "c9", anchorSlot: 10, offsetRatio: 0 });
    expect(window.location.search).toBe("?q=cat&from=c9&at=10");
    expect(window.history.length).toBe(length);
    // The router's own state on the entry is kept.
    expect(window.history.state).toEqual({ idx: 4 });
    writePositionToHistory(null);
    expect(window.location.search).toBe("?q=cat");
  });
});

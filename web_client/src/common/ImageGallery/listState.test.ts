import { describe, expect, it } from "vitest";
import {
  ImageEdge,
  ImageListState,
  ImagesPage,
  imageListReducer,
  initialImageListState,
} from "./listState";

function edge(n: number): ImageEdge {
  return {
    cursor: `c${n}`,
    node: {
      id: `img${n}`,
      url: `/i/${n}`,
      name: `image ${n}`,
      nominalWidth: 10,
      nominalHeight: 10,
      nominalByteSize: 100,
      createdAt: "2026-01-01T00:00:00Z",
      parent: null,
      createdBy: null,
    },
  } as ImageEdge;
}

function page(
  from: number,
  to: number,
  more: Partial<ImagesPage> = {},
): ImagesPage {
  const edges = [];
  for (let n = from; n < to; n++) edges.push(edge(n));
  return {
    edges,
    hasNextPage: true,
    hasPreviousPage: false,
    totalCount: 100,
    ...more,
  };
}

function loaded(p: ImagesPage, lead = 0): ImageListState {
  return imageListReducer(initialImageListState("k"), {
    type: "initialLoaded",
    page: p,
    lead,
    restore: null,
  });
}

const ids = (s: ImageListState) => s.edges.map((e) => e.node.id);

describe("imageListReducer", () => {
  it("appends the next page without duplicates", () => {
    let s = loaded(page(0, 3));
    s = imageListReducer(s, { type: "nextLoaded", page: page(2, 5) });
    expect(ids(s)).toEqual(["img0", "img1", "img2", "img3", "img4"]);
    expect(s.hasNext).toBe(true);
  });

  it("stops asking for more when a page brings nothing new", () => {
    let s = loaded(page(0, 3));
    s = imageListReducer(s, { type: "nextLoaded", page: page(1, 3) });
    expect(s.hasNext).toBe(false);
  });

  it("fills placeholders above without moving the loaded images", () => {
    let s = loaded(page(8, 12, { hasPreviousPage: true }), 8);
    s = imageListReducer(s, {
      type: "prevLoaded",
      page: page(4, 8, { hasPreviousPage: true }),
      columns: 4,
    });
    expect(s.lead).toBe(4);
    expect(ids(s)[0]).toBe("img4");
    expect(s.scrollAdjust.rows).toBe(0);
  });

  it("adds whole rows when there are more images above than expected", () => {
    // Saved with 2 images above, but 5 come back and there are still more.
    let s = loaded(page(10, 14, { hasPreviousPage: true }), 2);
    s = imageListReducer(s, {
      type: "prevLoaded",
      page: page(5, 10, { hasPreviousPage: true }),
      columns: 4,
    });
    // 2 - 5 = -3 slots, rounded to one more row: lead 1.
    expect(s.lead).toBe(1);
    // The old first image moved from slot 2 (row 0) to slot 6 (row 1).
    expect(s.scrollAdjust).toEqual({ id: 1, rows: 1 });
  });

  it("closes the gap once the top is reached", () => {
    // Saved with 8 images above, but only 2 are left.
    let s = loaded(page(8, 12, { hasPreviousPage: true }), 8);
    s = imageListReducer(s, {
      type: "prevLoaded",
      page: page(6, 8, { hasPreviousPage: false }),
      columns: 4,
    });
    expect(s.lead).toBe(0);
    expect(s.hasPrev).toBe(false);
    // The old first image moved from slot 8 (row 2) to slot 2 (row 0).
    expect(s.scrollAdjust.rows).toBe(-2);
  });

  it("starts at the first image when a restored page has nothing above", () => {
    const s = imageListReducer(initialImageListState("k"), {
      type: "initialLoaded",
      page: page(0, 4, { hasPreviousPage: false }),
      lead: 12,
      restore: { anchorSlot: 16, offsetRatio: 0.25 },
    });
    expect(s.lead).toBe(0);
    expect(s.pendingRestore).toEqual({ anchorSlot: 4, offsetRatio: 0.25 });
  });

  it("drops a deleted image and counts it out", () => {
    let s = loaded(page(0, 3));
    s = imageListReducer(s, { type: "removed", id: "img1" });
    expect(ids(s)).toEqual(["img0", "img2"]);
    expect(s.totalCount).toBe(99);
  });

  it("retries a failed first page by fetching it again", () => {
    let s = imageListReducer(initialImageListState("k"), {
      type: "loadFailed",
      direction: "initial",
      error: new Error("boom"),
    });
    s = imageListReducer(s, { type: "retry" });
    expect(s.error).toBe(null);
    expect(s.loading.initial).toBe(true);
    expect(s.attempt).toBe(1);
  });

  it("starts over on reset but keeps the scroll adjustment ids", () => {
    let s = loaded(page(8, 12, { hasPreviousPage: true }), 2);
    s = imageListReducer(s, {
      type: "prevLoaded",
      page: page(5, 8, { hasPreviousPage: true }),
      columns: 4,
    });
    s = imageListReducer(s, { type: "reset", key: "other" });
    expect(s.key).toBe("other");
    expect(s.edges).toEqual([]);
    expect(s.scrollAdjust.id).toBe(1);
  });
});

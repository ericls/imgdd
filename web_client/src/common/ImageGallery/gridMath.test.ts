import { describe, expect, it } from "vitest";
import {
  columnsFor,
  positionToSave,
  restoredScrollTop,
  rowCount,
  visibleRows,
} from "./gridMath";

describe("columnsFor", () => {
  it("fits as many minimum-width columns as the width allows", () => {
    // 4 columns of 280 with 3 gaps of 24 need 1192px.
    expect(columnsFor(1192, 280, 24)).toBe(4);
    expect(columnsFor(1191, 280, 24)).toBe(3);
  });

  it("never returns fewer than one column", () => {
    expect(columnsFor(0, 280, 24)).toBe(1);
    expect(columnsFor(100, 280, 24)).toBe(1);
  });
});

describe("rowCount", () => {
  it("rounds a partial last row up", () => {
    expect(rowCount(0, 4)).toBe(0);
    expect(rowCount(9, 4)).toBe(3);
  });
});

describe("visibleRows", () => {
  it("covers the viewport plus overscan, clamped to the grid", () => {
    // Rows are 100px apart; the viewport shows 250px from 1000px down.
    expect(visibleRows(1000, 250, 100, 50, 2)).toEqual({ start: 8, end: 15 });
    expect(visibleRows(0, 250, 100, 50, 2)).toEqual({ start: 0, end: 5 });
    expect(visibleRows(4900, 250, 100, 50, 2)).toEqual({ start: 47, end: 50 });
  });

  it("starts at the first row while the grid is below the viewport's top", () => {
    expect(visibleRows(-300, 500, 100, 50, 0)).toEqual({ start: 0, end: 2 });
  });

  it("is empty for an empty grid", () => {
    expect(visibleRows(0, 500, 100, 0, 2)).toEqual({ start: 0, end: 0 });
  });
});

describe("positionToSave", () => {
  const cursors = Array.from({ length: 40 }, (_, i) => `c${i}`);
  const geometry = { columns: 4, pitch: 100 };

  it("saves nothing at the top of the list", () => {
    expect(positionToSave({ relTop: 0, geometry, lead: 0, cursors })).toBe(
      null,
    );
    expect(positionToSave({ relTop: -50, geometry, lead: 0, cursors })).toBe(
      null,
    );
  });

  it("saves the cursor before the top visible row", () => {
    // 350px down: row 3 (slots 12-15) is at the top, half way in.
    const saved = positionToSave({ relTop: 350, geometry, lead: 0, cursors });
    expect(saved).toEqual({
      cursor: "c11",
      lead: 12,
      anchorSlot: 12,
      offsetRatio: 0.5,
    });
  });

  it("accounts for placeholder slots before the loaded images", () => {
    // 20 slots of placeholders, so slot 24 holds image 4.
    const saved = positionToSave({ relTop: 600, geometry, lead: 20, cursors });
    expect(saved).toEqual({
      cursor: "c3",
      lead: 24,
      anchorSlot: 24,
      offsetRatio: 0,
    });
  });

  it("fetches from the start when the first row is partly scrolled", () => {
    expect(positionToSave({ relTop: 40, geometry, lead: 0, cursors })).toEqual({
      cursor: null,
      lead: 0,
      anchorSlot: 0,
      offsetRatio: 0.4,
    });
  });

  it("falls back to the first loaded image when looking at placeholders", () => {
    expect(
      positionToSave({ relTop: 100, geometry, lead: 20, cursors }),
    ).toEqual({ cursor: "c0", lead: 21, anchorSlot: 4, offsetRatio: 0 });
  });

  it("round-trips through restoredScrollTop, also at another width", () => {
    const saved = positionToSave({ relTop: 350, geometry, lead: 0, cursors })!;
    expect(
      restoredScrollTop(saved.anchorSlot, saved.offsetRatio, geometry),
    ).toBe(350);
    // Three columns of 150px: slot 12 is in row 4.
    expect(
      restoredScrollTop(saved.anchorSlot, saved.offsetRatio, {
        columns: 3,
        pitch: 150,
      }),
    ).toBe(675);
  });
});

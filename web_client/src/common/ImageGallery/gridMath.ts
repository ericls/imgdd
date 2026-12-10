// Pure layout math for the windowed image grid.
//
// The grid is laid out in "slots": slot i sits in row floor(i / columns).
// The first `lead` slots stand for images that exist above the loaded ones
// but have not been fetched yet (after restoring a saved position); they
// render as placeholders, so the loaded images keep their place while the
// ones above are fetched into the slots they will occupy.

export type GridGeometry = {
  columns: number;
  // Distance from the top of one row to the top of the next.
  pitch: number;
};

export function columnsFor(
  width: number,
  minColumnWidth: number,
  gap: number,
): number {
  if (width <= 0) return 1;
  return Math.max(1, Math.floor((width + gap) / (minColumnWidth + gap)));
}

// A guess at a row's height before one has been measured: a card is a box
// 80% as tall as it is wide plus a caption line.
export function estimateRowHeight(
  width: number,
  columns: number,
  gap: number,
): number {
  const cardWidth = Math.max(0, (width - gap * (columns - 1)) / columns);
  return cardWidth * 0.8 + 56;
}

export function rowCount(slotCount: number, columns: number): number {
  return Math.ceil(slotCount / Math.max(1, columns));
}

export type RowRange = { start: number; end: number };

// The rows that intersect the viewport, widened by `overscan` rows on each
// side. relTop is how far the top of the viewport is below the top of the
// grid (negative when the grid starts below the viewport's top). The end is
// exclusive.
export function visibleRows(
  relTop: number,
  viewportHeight: number,
  pitch: number,
  totalRows: number,
  overscan: number,
): RowRange {
  if (totalRows <= 0 || pitch <= 0) return { start: 0, end: 0 };
  const first = Math.floor(Math.max(0, relTop) / pitch);
  const last = Math.ceil(Math.max(0, relTop + viewportHeight) / pitch);
  return {
    start: Math.max(0, Math.min(totalRows, first - overscan)),
    end: Math.max(0, Math.min(totalRows, last + overscan)),
  };
}

export type SavedPosition = {
  // Fetch `after` this cursor to get the image in `anchorSlot`; null to
  // fetch from the start of the list (then anchorSlot is 0).
  cursor: string | null;
  // First slot of the row at the top of the viewport. Its slot number is
  // also how many images are above it.
  anchorSlot: number;
  // How far the viewport's top is into that row, as a fraction of the pitch,
  // so that the position survives a change of width.
  offsetRatio: number;
};

// Describes the scroll position so that it can be restored with a single
// request: the cursor of the image just before the top visible row, and
// where that row sits. Returns null at the top of the list, where there is
// nothing to restore, and undefined when the top row is not loaded yet (it
// is a placeholder about to be filled), which leaves the last position.
export function positionToSave({
  relTop,
  geometry,
  lead,
  cursors,
}: {
  relTop: number;
  geometry: GridGeometry;
  lead: number;
  cursors: string[];
}): SavedPosition | null | undefined {
  const { columns, pitch } = geometry;
  if (cursors.length === 0 || pitch <= 0) return undefined;
  if (relTop <= 0 && lead === 0) return null;
  const top = Math.max(0, relTop);
  const anchorRow = Math.floor(top / pitch);
  const offsetRatio = (top - anchorRow * pitch) / pitch;
  const anchorSlot = anchorRow * columns;
  if (anchorSlot === 0) {
    // In the first row: there is no image before it, so fetch from the start.
    return lead === 0 ? { cursor: null, anchorSlot, offsetRatio } : undefined;
  }
  // Index of the loaded image just before the anchor slot.
  const before = Math.min(cursors.length - 1, anchorSlot - lead - 1);
  if (before < 0) return undefined;
  return { cursor: cursors[before], anchorSlot, offsetRatio };
}

// Where to scroll, relative to the grid's top, to show a saved position.
export function restoredScrollTop(
  anchorSlot: number,
  offsetRatio: number,
  geometry: GridGeometry,
): number {
  const row = Math.floor(anchorSlot / Math.max(1, geometry.columns));
  return (row + offsetRatio) * geometry.pitch;
}

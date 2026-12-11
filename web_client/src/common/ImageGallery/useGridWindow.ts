import React from "react";
import {
  columnsFor,
  estimateRowHeight,
  GridGeometry,
  RowRange,
  rowCount,
  visibleRows,
} from "./gridMath";

// Lays out a grid of equal-height rows and renders only the rows near the
// viewport. The grid scrolls with its nearest scrolling ancestor (the
// dashboard's main area, a picker's box) or with the window.

export function findScrollParent(el: HTMLElement): HTMLElement | null {
  let node = el.parentElement;
  while (node && node !== document.body && node !== document.documentElement) {
    const { overflowY } = getComputedStyle(node);
    if (overflowY === "auto" || overflowY === "scroll") return node;
    node = node.parentElement;
  }
  return null;
}

function viewportTop(scroller: HTMLElement | null) {
  return scroller
    ? scroller.getBoundingClientRect().top + scroller.clientTop
    : 0;
}

function viewportHeight(scroller: HTMLElement | null) {
  return scroller ? scroller.clientHeight : window.innerHeight;
}

type Options = {
  slotCount: number;
  minColumnWidth: number;
  columnGap: number;
  rowGap: number;
  // Called after the visible part changed because of a scroll.
  onScroll?: () => void;
};

export function useGridWindow({
  slotCount,
  minColumnWidth,
  columnGap,
  rowGap,
  onScroll,
}: Options) {
  const [container, setContainer] = React.useState<HTMLDivElement | null>(null);
  const [width, setWidth] = React.useState(0);
  const [measuredHeight, setMeasuredHeight] = React.useState<number | null>(
    null,
  );
  const [range, setRange] = React.useState<RowRange>({ start: 0, end: 0 });

  const columns = columnsFor(width, minColumnWidth, columnGap);
  const rowHeight =
    measuredHeight ?? estimateRowHeight(width, columns, columnGap);
  const pitch = rowHeight + rowGap;
  const totalRows = rowCount(slotCount, columns);

  const scrollerRef = React.useRef<HTMLElement | null>(null);
  // Find what scrolls the grid, and read the width, as soon as the grid is
  // in the document, so that the first rows are laid out for the real
  // width.
  const attachContainer = React.useCallback((el: HTMLDivElement | null) => {
    setContainer(el);
    if (!el) return;
    scrollerRef.current = findScrollParent(el);
    setWidth(el.getBoundingClientRect().width);
  }, []);
  const relTopRef = React.useRef(0);
  const geometryRef = React.useRef({ pitch, totalRows });
  const onScrollRef = React.useRef(onScroll);
  React.useLayoutEffect(() => {
    geometryRef.current = { pitch, totalRows };
    onScrollRef.current = onScroll;
  });

  // Reads the scroll position and renders the rows it shows, plus a
  // viewport's worth above and below.
  const update = React.useCallback(() => {
    if (!container) return;
    const scroller = scrollerRef.current;
    const relTop =
      viewportTop(scroller) - container.getBoundingClientRect().top;
    relTopRef.current = relTop;
    const height = viewportHeight(scroller);
    const { pitch, totalRows } = geometryRef.current;
    const overscan = pitch > 0 ? Math.ceil(height / pitch) : 0;
    const next = visibleRows(relTop, height, pitch, totalRows, overscan);
    setRange((prev) =>
      prev.start === next.start && prev.end === next.end ? prev : next,
    );
  }, [container]);

  // Follow the container's width and the scroller's position and size.
  React.useEffect(() => {
    if (!container) return;
    const scroller = scrollerRef.current;
    const target: HTMLElement | Window = scroller ?? window;
    let frame = 0;
    const onScrollEvent = () => {
      if (frame) return;
      frame = requestAnimationFrame(() => {
        frame = 0;
        update();
        onScrollRef.current?.();
      });
    };
    const resizeObserver = new ResizeObserver((entries) => {
      for (const entry of entries) {
        if (entry.target === container) setWidth(entry.contentRect.width);
      }
      onScrollEvent();
    });
    resizeObserver.observe(container);
    if (scroller) resizeObserver.observe(scroller);
    else window.addEventListener("resize", onScrollEvent);
    target.addEventListener("scroll", onScrollEvent, { passive: true });
    return () => {
      cancelAnimationFrame(frame);
      resizeObserver.disconnect();
      target.removeEventListener("scroll", onScrollEvent);
      if (!scroller) window.removeEventListener("resize", onScrollEvent);
    };
  }, [container, update]);

  // Every row has the same height, so measuring one real row sizes them
  // all, including the placeholder rows above the loaded images. It is
  // measured again before paint whenever the layout may have changed it, and
  // after paint when it changes on its own (a font loading).
  const measuredRow = React.useRef<HTMLElement | null>(null);
  const measureObserver = React.useRef<ResizeObserver | null>(null);
  const measure = React.useCallback(() => {
    const height = measuredRow.current?.offsetHeight ?? 0;
    if (height > 0) setMeasuredHeight(height);
  }, []);
  const attachMeasuredRow = React.useCallback(
    (el: HTMLElement | null) => {
      measureObserver.current?.disconnect();
      measureObserver.current = null;
      measuredRow.current = el;
      if (!el) return;
      measure();
      measureObserver.current = new ResizeObserver(measure);
      measureObserver.current.observe(el);
    },
    [measure],
  );
  React.useLayoutEffect(() => {
    measure();
  }, [measure, width, columns, slotCount]);

  // Rows move when the geometry or the number of rows changes.
  React.useLayoutEffect(() => {
    update();
  }, [update, pitch, totalRows]);

  // Scrolls so that the viewport's top is `relTop` below the grid's top.
  const scrollToRelTop = React.useCallback(
    (relTop: number) => {
      if (!container) return;
      const scroller = scrollerRef.current;
      const delta =
        container.getBoundingClientRect().top + relTop - viewportTop(scroller);
      if (scroller) scroller.scrollTop += delta;
      else window.scrollBy(0, delta);
      update();
    },
    [container, update],
  );

  const scrollByPx = React.useCallback(
    (delta: number) => {
      const scroller = scrollerRef.current;
      if (scroller) scroller.scrollTop += delta;
      else window.scrollBy(0, delta);
      update();
    },
    [update],
  );

  const geometry = React.useMemo<GridGeometry>(
    () => ({ columns, pitch }),
    [columns, pitch],
  );

  return {
    attachContainer,
    attachMeasuredRow,
    measured: measuredHeight !== null,
    width,
    geometry,
    rowHeight,
    totalRows,
    range,
    // The last scroll position read, kept for saving it after unmount.
    relTopRef,
    scrollToRelTop,
    scrollByPx,
  };
}

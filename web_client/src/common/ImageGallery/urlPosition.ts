import type { SavedPosition } from "./gridMath";

// A gallery's scroll position lives in the address bar, so that refreshing
// the page or coming back to it with the browser's back button lands on the
// same row, while arriving at the gallery afresh starts at the top.
//
//   ?from=<cursor>&at=<slot>.<fraction>
//
// `from` is the cursor of the image just before the top visible row; `at` is
// that row's first slot (how many images are above it) plus how far into the
// row the viewport's top is. In the first row there is no `from`.

const FROM = "from";
const AT = "at";

export function readPositionParams(
  params: URLSearchParams,
): SavedPosition | null {
  const at = Number(params.get(AT));
  if (!params.has(AT) || !Number.isFinite(at) || at < 0) return null;
  const anchorSlot = Math.floor(at);
  const offsetRatio = at - anchorSlot;
  const cursor = params.get(FROM) || null;
  // Without a cursor only the first row can be restored.
  if (!cursor && anchorSlot !== 0) return null;
  return { cursor, anchorSlot, offsetRatio };
}

// The params with the position set, or removed when it is null.
export function withPositionParams(
  params: URLSearchParams,
  position: SavedPosition | null,
): URLSearchParams {
  const next = new URLSearchParams(params);
  next.delete(FROM);
  next.delete(AT);
  if (position) {
    if (position.cursor) next.set(FROM, position.cursor);
    // Two decimals of a row is within a few pixels.
    const fraction = Math.min(
      0.99,
      Math.round(position.offsetRatio * 100) / 100,
    );
    next.set(AT, String(position.anchorSlot + fraction));
  }
  return next;
}

// Rewrites the current history entry's URL in place: it records where the
// user is on this entry without adding entries, so the back button still
// goes to the previous page. This goes around the router on purpose: a
// router navigation on every scroll would re-render the page, and saving
// must also work synchronously while the page unloads. The router reads
// the URL again when the user comes back to this entry.
export function writePositionToHistory(position: SavedPosition | null) {
  const url = new URL(window.location.href);
  const search = withPositionParams(url.searchParams, position).toString();
  const nextSearch = search ? `?${search}` : "";
  if (nextSearch === url.search) return;
  window.history.replaceState(
    window.history.state,
    "",
    `${url.pathname}${nextSearch}${url.hash}`,
  );
}

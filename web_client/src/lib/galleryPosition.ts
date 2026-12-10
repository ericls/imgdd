import type { SavedPosition } from "~src/common/ImageGallery/gridMath";

// Remembers where a gallery was scrolled to, per tab, so that a refresh or a
// trip to an image's page and back lands on the same row.

const KEY_PREFIX = "imgdd:gallery-position:";
export const GALLERY_POSITION_MAX_AGE_MS = 30 * 60 * 1000;

type StoredPosition = SavedPosition & { savedAt: number };

function storage(): Storage | null {
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
}

function isStoredPosition(value: unknown): value is StoredPosition {
  if (!value || typeof value !== "object") return false;
  const v = value as Record<string, unknown>;
  return (
    (v.cursor === null || typeof v.cursor === "string") &&
    Number.isInteger(v.lead) &&
    (v.lead as number) >= 0 &&
    Number.isInteger(v.anchorSlot) &&
    (v.anchorSlot as number) >= 0 &&
    typeof v.offsetRatio === "number" &&
    v.offsetRatio >= 0 &&
    v.offsetRatio < 1 &&
    typeof v.savedAt === "number"
  );
}

export function readGalleryPosition(
  key: string,
  now: number = Date.now(),
): SavedPosition | null {
  const store = storage();
  if (!store) return null;
  let parsed: unknown;
  try {
    parsed = JSON.parse(store.getItem(KEY_PREFIX + key) ?? "null");
  } catch {
    return null;
  }
  if (!isStoredPosition(parsed)) return null;
  if (now - parsed.savedAt > GALLERY_POSITION_MAX_AGE_MS) {
    store.removeItem(KEY_PREFIX + key);
    return null;
  }
  const { cursor, lead, anchorSlot, offsetRatio } = parsed;
  return { cursor, lead, anchorSlot, offsetRatio };
}

// Saves a position, or forgets the saved one when given null.
export function writeGalleryPosition(
  key: string,
  position: SavedPosition | null,
  now: number = Date.now(),
): void {
  const store = storage();
  if (!store) return;
  try {
    if (position) {
      store.setItem(
        KEY_PREFIX + key,
        JSON.stringify({ ...position, savedAt: now }),
      );
    } else {
      store.removeItem(KEY_PREFIX + key);
    }
  } catch {
    // Storage full or disabled: the position is a convenience, not data.
  }
}

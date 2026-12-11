import React from "react";
import { RenderingImageItem, ImageItemRendererFn } from "./types";
import { useDeleteImage, useInfiniteImages } from "./data";
import { useHumanizeDateTime } from "~src/lib/humanizeDateTime";
import classNames from "classnames";
import { SECONDARY_TEXT_COLOR_DIM, TEXT_COLOR } from "~src/ui/classNames";
import { Button } from "~src/ui/button";
import { BlockLoader } from "~src/ui/loader";
import { ImageItemMenuConfig, useImageItemMenu } from "./menu";
import { MenuWithTrigger } from "~src/ui/menuWithTrigger";
import { DefaultMenuIcon } from "~src/ui/menu";
import { Link, useLocation, useSearchParams } from "react-router";
import { useAuth } from "~src/lib/auth";
import { routes } from "~src/routes";
import { useTranslation } from "react-i18next";
import { useGridWindow } from "./useGridWindow";
import { positionToSave, restoredScrollTop } from "./gridMath";
import { readPositionParams, writePositionToHistory } from "./urlPosition";

const MIN_COLUMN_WIDTH = 280;
// Match gap-x-6 and the row gap the grid used before it was windowed.
const COLUMN_GAP = 24;
const ROW_GAP = 8;
const SAVE_POSITION_DELAY_MS = 250;

type GalleryItemContextValue = {
  menuConfig?: ImageItemMenuConfig;
  showCreatorInfo: boolean;
  canLinkToUser: boolean;
  deleteImage: (id: string) => Promise<unknown>;
};

// What every card needs from the gallery, provided once instead of each
// card subscribing to auth and holding its own delete mutation.
const GalleryItemContext = React.createContext<GalleryItemContextValue>({
  showCreatorInfo: false,
  canLinkToUser: false,
  deleteImage: () => Promise.resolve(),
});

export const ImageItemRenderer = React.memo(function ImageItemRenderer({
  image,
}: {
  image: RenderingImageItem;
}) {
  const { menuConfig, showCreatorInfo, canLinkToUser, deleteImage } =
    React.useContext(GalleryItemContext);
  const menuSections = useImageItemMenu(
    image,
    image.menuConfig ?? menuConfig,
    deleteImage,
  );
  const { t } = useTranslation();
  const { url, name, createdAt } = image;

  const humanizedDateTime = useHumanizeDateTime({ datetimeStr: createdAt });

  const avatarEl =
    showCreatorInfo && image.createdBy ? (
      <img
        src={image.createdBy.user.avatarUrl}
        alt="avatar"
        loading="lazy"
        className="w-8 h-8 rounded-full flex-shrink-0 object-cover"
      />
    ) : null;

  return (
    <div
      className="group flex flex-col overflow-hidden rounded-md"
      tabIndex={0}
    >
      <div className="relative w-full pb-[80%] overflow-hidden bg-transparent rounded-md">
        {menuSections && (
          <div className="absolute menu-trigger top-2 right-2 z-10 opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 transition-opacity">
            <MenuWithTrigger
              menuSections={menuSections}
              trigger={
                <Button
                  noPadding
                  tabIndex={0}
                  roundLevel="md"
                  variant="secondary"
                  className={classNames(
                    SECONDARY_TEXT_COLOR_DIM,
                    "block py-0 px-1",
                  )}
                >
                  <DefaultMenuIcon size={16} />
                </Button>
              }
            />
          </div>
        )}
        <Link to={routes.profile.image(image.id)} className="absolute inset-0">
          {image.parent && (
            <span className="absolute top-2 left-2 z-10 bg-indigo-600 text-white text-xs px-2 py-0.5 rounded">
              {t("imageItem.revision")}
            </span>
          )}
          <img
            src={url}
            alt={`preview of image file: ${name}`}
            loading="lazy"
            decoding="async"
            className="absolute top-0 left-0 w-full h-full object-cover"
          />
        </Link>
      </div>
      <div className="flex items-center p-2 space-x-3">
        {avatarEl && image.createdBy && canLinkToUser ? (
          <Link
            to={routes.siteAdmin.userImages(image.createdBy.id)}
            onClick={(e) => e.stopPropagation()}
            className="flex-shrink-0"
          >
            {avatarEl}
          </Link>
        ) : (
          avatarEl
        )}
        <div className={classNames("flex flex-col justify-center max-w-full")}>
          <span
            className={classNames(
              "text-base font-medium truncate w-100",
              TEXT_COLOR,
            )}
            title={name}
          >
            {name}
          </span>
          <span
            className={classNames(
              "text-sm text-gray-600",
              SECONDARY_TEXT_COLOR_DIM,
            )}
            title={new Date(createdAt).toLocaleString()}
          >
            {humanizedDateTime}
          </span>
        </div>
      </div>
    </div>
  );
});

function defaultRenderImage(image: RenderingImageItem) {
  return <ImageItemRenderer image={image} />;
}

type ImageGalleryProps = {
  nameContains?: string;
  createdById?: string;
  itemRenderer?: ImageItemRendererFn;
  menuConfig?: ImageItemMenuConfig;
  showCreatorInfo?: boolean;
  // Keep the scroll position in the address bar (?from=…&at=…), so that a
  // refresh or the back button returns to it. Only for the gallery that is
  // the page; leave it off for one that is part of something else, such as
  // a picker.
  keepPositionInUrl?: boolean;
};

// An infinitely scrolling grid of the viewer's images. Only the rows near
// the viewport are rendered, so it stays light however far it is scrolled.
export function ImageGallery({
  nameContains,
  createdById,
  itemRenderer,
  menuConfig,
  showCreatorInfo = false,
  keepPositionInUrl = false,
}: ImageGalleryProps) {
  const { t } = useTranslation();
  // The position in the URL is read once, when the gallery mounts: on a
  // refresh, or on coming back to this history entry.
  const [searchParams] = useSearchParams();
  const [restoreFrom] = React.useState(() =>
    keepPositionInUrl ? readPositionParams(searchParams) : null,
  );
  const { pathname } = useLocation();
  const { state, load, retry, markRestored, removeImage } = useInfiniteImages({
    nameContains,
    createdById,
    restoreFrom,
  });
  const { edges, lead } = state;

  // Saving the position reads the latest state through a ref, so the
  // listeners that save it never need to be replaced.
  const saveTimer = React.useRef(0);
  const latest = React.useRef({
    state,
    keepPositionInUrl,
    pathname,
    geometry: { columns: 1, pitch: 0 },
    relTop: { current: 0 } as React.RefObject<number>,
  });
  const cancelSave = React.useCallback(() => {
    window.clearTimeout(saveTimer.current);
    saveTimer.current = 0;
  }, []);
  const savePosition = React.useCallback(() => {
    cancelSave();
    const { state, keepPositionInUrl, pathname, geometry, relTop } =
      latest.current;
    if (!keepPositionInUrl || state.loading.initial || state.error) return;
    // Until the saved position is applied, the scroll position is not the
    // user's.
    if (state.pendingRestore) return;
    // Never write into another page's history entry.
    if (window.location.pathname !== pathname) return;
    const position = positionToSave({
      relTop: relTop.current,
      geometry,
      lead: state.lead,
      cursors: state.edges.map((edge) => edge.cursor),
    });
    if (position !== undefined) writePositionToHistory(position);
  }, [cancelSave]);
  const scheduleSave = React.useCallback(() => {
    if (saveTimer.current) return;
    saveTimer.current = window.setTimeout(savePosition, SAVE_POSITION_DELAY_MS);
  }, [savePosition]);

  const grid = useGridWindow({
    slotCount: lead + edges.length,
    minColumnWidth: MIN_COLUMN_WIDTH,
    columnGap: COLUMN_GAP,
    rowGap: ROW_GAP,
    onScroll: scheduleSave,
  });
  const { columns, pitch } = grid.geometry;
  React.useLayoutEffect(() => {
    latest.current = {
      state,
      keepPositionInUrl,
      pathname,
      geometry: grid.geometry,
      relTop: grid.relTopRef,
    };
  });

  // The URL must hold the latest position before this history entry is
  // left. Clicks are what navigate in the app (links, menu items), so a
  // pending save is written before any click is handled; the page hiding
  // covers a refresh or closing the tab. Once the entry has been left (back
  // or forward, unmount), a pending save would write into the wrong entry,
  // so it is dropped.
  React.useEffect(() => {
    if (!keepPositionInUrl) return;
    const flush = () => {
      if (saveTimer.current) savePosition();
    };
    const onVisibility = () => {
      if (document.visibilityState === "hidden") savePosition();
    };
    window.addEventListener("click", flush, true);
    window.addEventListener("pagehide", savePosition);
    window.addEventListener("popstate", cancelSave);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      window.removeEventListener("click", flush, true);
      window.removeEventListener("pagehide", savePosition);
      window.removeEventListener("popstate", cancelSave);
      document.removeEventListener("visibilitychange", onVisibility);
      cancelSave();
    };
  }, [keepPositionInUrl, savePosition, cancelSave]);

  // Apply a saved position once a real row has been measured.
  const { pendingRestore } = state;
  const {
    measured,
    scrollToRelTop,
    scrollByPx,
    attachContainer,
    attachMeasuredRow,
    rowHeight,
  } = grid;
  React.useLayoutEffect(() => {
    if (!pendingRestore || !measured || grid.width === 0) return;
    scrollToRelTop(
      restoredScrollTop(
        pendingRestore.anchorSlot,
        pendingRestore.offsetRatio,
        grid.geometry,
      ),
    );
    markRestored();
  }, [
    pendingRestore,
    measured,
    grid.width,
    grid.geometry,
    scrollToRelTop,
    markRestored,
  ]);

  // Images were added above the loaded ones: keep what is on screen still.
  const appliedAdjust = React.useRef(state.scrollAdjust.id);
  React.useLayoutEffect(() => {
    if (state.scrollAdjust.id === appliedAdjust.current) return;
    appliedAdjust.current = state.scrollAdjust.id;
    scrollByPx(state.scrollAdjust.rows * pitch);
  }, [state.scrollAdjust, pitch, scrollByPx]);

  // A new search starts at the top of the gallery, and the position in the
  // URL, which belonged to the old results, goes.
  const shownKey = React.useRef(state.key);
  React.useLayoutEffect(() => {
    if (shownKey.current === state.key) return;
    shownKey.current = state.key;
    cancelSave();
    if (keepPositionInUrl) writePositionToHistory(null);
    if (grid.relTopRef.current > 0) scrollToRelTop(0);
  }, [
    state.key,
    grid.relTopRef,
    scrollToRelTop,
    cancelSave,
    keepPositionInUrl,
  ]);

  // Fetch more when the rendered rows (a viewport beyond what is visible)
  // reach either end of what is loaded.
  const firstItemRow = Math.floor(lead / columns);
  const { range, totalRows } = grid;
  const ready =
    !state.loading.initial && !state.error && !pendingRestore && grid.width > 0;
  React.useEffect(() => {
    if (!ready) return;
    if (state.hasNext && range.end >= totalRows) load("next", columns);
    if (state.hasPrev && range.start <= firstItemRow) load("prev", columns);
  }, [
    ready,
    range,
    totalRows,
    firstItemRow,
    columns,
    state.hasNext,
    state.hasPrev,
    load,
  ]);

  const { data: authData } = useAuth();
  const canLinkToUser = Boolean(
    authData?.viewer.hasSiteOwnerAccess || authData?.viewer.hasAdminAccess,
  );
  const deleteMutation = useDeleteImage();
  const deleteImage = React.useCallback(
    async (id: string) => {
      await deleteMutation(id);
      removeImage(id);
    },
    [deleteMutation, removeImage],
  );
  const itemContext = React.useMemo<GalleryItemContextValue>(
    () => ({ menuConfig, showCreatorInfo, canLinkToUser, deleteImage }),
    [menuConfig, showCreatorInfo, canLinkToUser, deleteImage],
  );
  const renderImage = itemRenderer ?? defaultRenderImage;

  // The row that sizes all rows: the first one with no placeholders in it.
  const lastItemRow = Math.floor((lead + edges.length - 1) / columns);
  const measureRow =
    lead % columns === 0 || firstItemRow === lastItemRow
      ? firstItemRow
      : firstItemRow + 1;
  const rows: number[] = [];
  for (let row = range.start; row < range.end; row++) rows.push(row);
  if (
    edges.length > 0 &&
    (measureRow < range.start || measureRow >= range.end)
  ) {
    // Kept rendered off screen so that a row can always be measured.
    rows.push(measureRow);
  }

  return (
    <GalleryItemContext.Provider value={itemContext}>
      <div className="max-w-full">
        <div
          ref={attachContainer}
          className="relative"
          style={{ height: Math.max(0, totalRows * pitch - ROW_GAP) }}
        >
          {rows.map((row) => {
            const cells: React.ReactNode[] = [];
            let placeholdersOnly = true;
            for (let col = 0; col < columns; col++) {
              const slot = row * columns + col;
              if (slot < lead) {
                cells.push(
                  <div
                    key={`placeholder-${slot}`}
                    aria-hidden
                    className="h-full rounded-md bg-neutral-200 dark:bg-neutral-800 animate-pulse"
                  />,
                );
                continue;
              }
              const edge = edges[slot - lead];
              if (!edge) break;
              placeholdersOnly = false;
              cells.push(
                <React.Fragment key={edge.node.id}>
                  {renderImage(edge.node)}
                </React.Fragment>,
              );
            }
            return (
              <div
                key={row}
                ref={row === measureRow ? attachMeasuredRow : undefined}
                className="absolute top-0 left-0 right-0 grid"
                style={{
                  transform: `translateY(${row * pitch}px)`,
                  gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`,
                  columnGap: COLUMN_GAP,
                  height: placeholdersOnly ? rowHeight : undefined,
                }}
              >
                {cells}
              </div>
            );
          })}
        </div>
        <GalleryFooter
          loading={state.loading.initial || state.loading.next}
          error={state.error?.error ?? null}
          empty={!state.loading.initial && !state.error && edges.length === 0}
          hasNext={state.hasNext && !state.loading.initial}
          shown={edges.length}
          total={state.totalCount}
          onLoadMore={() => load("next", columns)}
          onRetry={retry}
          t={t}
        />
      </div>
    </GalleryItemContext.Provider>
  );
}

function GalleryFooter({
  loading,
  error,
  empty,
  hasNext,
  shown,
  total,
  onLoadMore,
  onRetry,
  t,
}: {
  loading: boolean;
  error: Error | null;
  empty: boolean;
  hasNext: boolean;
  shown: number;
  total: number | null;
  onLoadMore: () => void;
  onRetry: () => void;
  t: ReturnType<typeof useTranslation>["t"];
}) {
  return (
    <div className="flex flex-col items-center mt-4 gap-2">
      {error ? (
        <>
          <p className="text-sm text-red-600 dark:text-red-400" role="alert">
            {t("imageGallery.loadFailed")}
          </p>
          <Button variant="secondary" onClick={onRetry}>
            {t("imageGallery.retry")}
          </Button>
        </>
      ) : loading ? (
        <BlockLoader />
      ) : hasNext ? (
        // Scrolling loads more on its own; the button is for keyboards and
        // for when it does not.
        <Button variant="secondary" onClick={onLoadMore}>
          {t("imageGallery.loadMore")}
        </Button>
      ) : null}
      <p
        className={classNames("text-sm", SECONDARY_TEXT_COLOR_DIM)}
        aria-live="polite"
      >
        {empty
          ? t("imageGallery.empty")
          : total !== null && shown > 0
            ? t("imageGallery.showing", { shown, total })
            : null}
      </p>
    </div>
  );
}

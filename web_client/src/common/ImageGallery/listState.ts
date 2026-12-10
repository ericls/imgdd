import type { ImagesQueryQuery } from "~src/__generated__/graphql";

// The state of an infinitely scrolling image list that can grow in both
// directions: down as the user scrolls on, and up after it was restored to a
// saved position somewhere in the middle.

export type ImageEdge = ImagesQueryQuery["viewer"]["images"]["edges"][number];
export type ImageNode = ImageEdge["node"];

export type ImagesPage = {
  edges: ImageEdge[];
  hasNextPage: boolean;
  hasPreviousPage: boolean;
  totalCount: number | null;
};

export type PendingRestore = { anchorSlot: number; offsetRatio: number };

export type LoadDirection = "initial" | "next" | "prev";

export type ImageListState = {
  // Identifies the list (its filters); a new key starts a new list.
  key: string;
  edges: ImageEdge[];
  // Placeholder slots before the first loaded image: images known to be
  // there but not fetched yet. Never negative.
  lead: number;
  hasNext: boolean;
  hasPrev: boolean;
  totalCount: number | null;
  loading: Record<LoadDirection, boolean>;
  error: { direction: LoadDirection; error: Error } | null;
  // Bumped to fetch the first page again after it failed.
  attempt: number;
  // A saved scroll position to apply once the first page is on screen.
  pendingRestore: PendingRestore | null;
  // Rows the loaded images moved by when images were added above them; the
  // view scrolls by as much so that nothing on screen jumps. The id changes
  // on every adjustment.
  scrollAdjust: { id: number; rows: number };
};

export type ImageListAction =
  | { type: "reset"; key: string }
  | {
      type: "initialLoaded";
      page: ImagesPage;
      lead: number;
      restore: PendingRestore | null;
    }
  | { type: "loadStarted"; direction: "next" | "prev" }
  | { type: "nextLoaded"; page: ImagesPage }
  | { type: "prevLoaded"; page: ImagesPage; columns: number }
  | { type: "loadFailed"; direction: LoadDirection; error: Error }
  | { type: "retry" }
  | { type: "restored" }
  | { type: "removed"; id: string };

export function initialImageListState(key: string): ImageListState {
  return {
    key,
    edges: [],
    lead: 0,
    hasNext: false,
    hasPrev: false,
    totalCount: null,
    loading: { initial: true, next: false, prev: false },
    error: null,
    attempt: 0,
    pendingRestore: null,
    scrollAdjust: { id: 0, rows: 0 },
  };
}

function freshEdges(existing: ImageEdge[], incoming: ImageEdge[]) {
  // Images with equal sort keys can straddle a page boundary; never show one
  // twice.
  const seen = new Set(existing.map((edge) => edge.node.id));
  return incoming.filter((edge) => {
    if (seen.has(edge.node.id)) return false;
    seen.add(edge.node.id);
    return true;
  });
}

export function imageListReducer(
  state: ImageListState,
  action: ImageListAction,
): ImageListState {
  switch (action.type) {
    case "reset":
      return {
        ...initialImageListState(action.key),
        scrollAdjust: state.scrollAdjust,
      };
    case "initialLoaded": {
      const { page } = action;
      let lead = action.lead;
      let restore = action.restore;
      if (!page.hasPreviousPage && lead > 0) {
        // Fewer images above than when the position was saved: there are
        // none left, so the list starts at the first fetched image.
        if (restore) {
          restore = {
            ...restore,
            anchorSlot: Math.max(0, restore.anchorSlot - lead),
          };
        }
        lead = 0;
      }
      return {
        ...state,
        edges: freshEdges([], page.edges),
        lead,
        hasNext: page.hasNextPage,
        hasPrev: page.hasPreviousPage,
        totalCount: page.totalCount,
        loading: { initial: false, next: false, prev: false },
        error: null,
        pendingRestore: restore,
      };
    }
    case "loadStarted":
      return {
        ...state,
        loading: { ...state.loading, [action.direction]: true },
        error: null,
      };
    case "nextLoaded": {
      const added = freshEdges(state.edges, action.page.edges);
      return {
        ...state,
        edges: [...state.edges, ...added],
        // A page of nothing new would be fetched again and again.
        hasNext: action.page.hasNextPage && added.length > 0,
        totalCount: action.page.totalCount ?? state.totalCount,
        loading: { ...state.loading, next: false },
      };
    }
    case "prevLoaded": {
      const columns = Math.max(1, action.columns);
      const added = freshEdges(state.edges, action.page.edges);
      const hasPrev = action.page.hasPreviousPage && added.length > 0;
      let lead = state.lead - added.length;
      if (!hasPrev) {
        lead = 0;
      } else if (lead < 0) {
        // More images above than saved: make room by whole rows so that the
        // loaded images keep their columns.
        lead += Math.ceil(-lead / columns) * columns;
      }
      const oldFirstRow = Math.floor(state.lead / columns);
      const newFirstRow = Math.floor((lead + added.length) / columns);
      const rows = newFirstRow - oldFirstRow;
      return {
        ...state,
        edges: [...added, ...state.edges],
        lead,
        hasPrev,
        totalCount: action.page.totalCount ?? state.totalCount,
        loading: { ...state.loading, prev: false },
        scrollAdjust:
          rows === 0
            ? state.scrollAdjust
            : { id: state.scrollAdjust.id + 1, rows },
      };
    }
    case "loadFailed":
      return {
        ...state,
        loading: { ...state.loading, [action.direction]: false },
        error: { direction: action.direction, error: action.error },
      };
    case "retry":
      if (!state.error) return state;
      if (state.error.direction === "initial") {
        return {
          ...state,
          loading: { ...state.loading, initial: true },
          error: null,
          attempt: state.attempt + 1,
        };
      }
      return { ...state, error: null };
    case "restored":
      return state.pendingRestore ? { ...state, pendingRestore: null } : state;
    case "removed": {
      const edges = state.edges.filter((edge) => edge.node.id !== action.id);
      if (edges.length === state.edges.length) return state;
      return {
        ...state,
        edges,
        totalCount:
          state.totalCount === null ? null : Math.max(0, state.totalCount - 1),
      };
    }
  }
}

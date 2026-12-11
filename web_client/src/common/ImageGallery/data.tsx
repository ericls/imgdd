import React from "react";
import { useApolloClient, useMutation } from "@apollo/client/react";
import { gql } from "~src/__generated__";
import {
  ImageFilterInput,
  ImageOrderByInput,
  PaginationDirection,
} from "~src/__generated__/graphql";
import type { SavedPosition } from "./gridMath";
import {
  ImagesPage,
  imageListReducer,
  initialImageListState,
} from "./listState";

const ImagesQueryDoc = gql(`
  query ImagesQuery(
    $orderBy: ImageOrderByInput
    $filters: ImageFilterInput
    $after: String
    $before: String
  ) {
    viewer {
      id
      images(
        orderBy: $orderBy
        filters: $filters
        after: $after
        before: $before
      ) {
        pageInfo {
          hasNextPage
          hasPreviousPage
          totalCount
        }
        edges {
          cursor
          node {
            id
            url
            name
            nominalWidth
            nominalHeight
            nominalByteSize
            createdAt
            parent {
              id
              name
            }
            createdBy {
              id
              user {
                id
                avatarUrl
              }
            }
          }
        }
      }
    }
  }
`);

const ORDER_BY: ImageOrderByInput = { createdAt: PaginationDirection.Desc };

export type UseInfiniteImagesOptions = {
  createdById?: string;
  nameContains?: string;
  // A position to start the list at, as found in the URL when the gallery
  // mounted. It applies to the first list only: a new search starts at the
  // top.
  restoreFrom?: SavedPosition | null;
};

export function useInfiniteImages({
  nameContains,
  createdById,
  restoreFrom = null,
}: UseInfiniteImagesOptions) {
  const client = useApolloClient();
  const filters = React.useMemo<ImageFilterInput>(
    () => ({ nameContains, createdBy: createdById }),
    [nameContains, createdById],
  );
  const listKey = JSON.stringify(filters);
  const [state, dispatch] = React.useReducer(
    imageListReducer,
    listKey,
    initialImageListState,
  );
  if (state.key !== listKey) {
    dispatch({ type: "reset", key: listKey });
  }

  // Requests answer for the list they were made for: a response that
  // arrives after the filters changed is dropped.
  const generation = React.useRef(0);
  const inFlight = React.useRef({ next: false, prev: false });
  const stateRef = React.useRef(state);
  // The position to restore, tied to the list it was saved for, and
  // forgotten once a list has been shown (not when a request starts: in
  // development React runs effects twice, and the first run's request is
  // dropped).
  const restore = React.useRef({ key: listKey, position: restoreFrom });
  React.useLayoutEffect(() => {
    stateRef.current = state;
  });

  const fetchPage = React.useCallback(
    async (cursors: { after?: string; before?: string }) => {
      const { data } = await client.query({
        query: ImagesQueryDoc,
        variables: { orderBy: ORDER_BY, filters, ...cursors },
        // Each page is shown once and kept here; caching every page would
        // only grow the store.
        fetchPolicy: "no-cache",
      });
      if (!data) throw new Error("No data");
      const { edges, pageInfo } = data.viewer.images;
      return {
        edges,
        hasNextPage: pageInfo.hasNextPage,
        hasPreviousPage: pageInfo.hasPreviousPage,
        totalCount: pageInfo.totalCount ?? null,
      } satisfies ImagesPage;
    },
    [client, filters],
  );

  React.useEffect(() => {
    // Starting a new list makes the old one's page requests stale.
    generation.current++;
    inFlight.current = { next: false, prev: false };
    const saved =
      restore.current.key === listKey ? restore.current.position : null;
    let cancelled = false;
    const isCurrent = () => !cancelled;
    const shown = () => {
      restore.current = { key: "", position: null };
    };
    (async () => {
      if (saved?.cursor) {
        const page = await fetchPage({ after: saved.cursor });
        if (!isCurrent()) return;
        // An empty page means the saved place is gone: start at the top.
        if (page.edges.length > 0) {
          shown();
          dispatch({
            type: "initialLoaded",
            page,
            lead: saved.anchorSlot,
            restore: saved,
          });
          return;
        }
      }
      const page = await fetchPage({});
      if (!isCurrent()) return;
      shown();
      dispatch({
        type: "initialLoaded",
        page,
        lead: 0,
        restore: saved && saved.cursor === null ? saved : null,
      });
    })().catch((error: unknown) => {
      if (!isCurrent()) return;
      dispatch({
        type: "loadFailed",
        direction: "initial",
        error: error instanceof Error ? error : new Error(String(error)),
      });
    });
    return () => {
      cancelled = true;
    };
  }, [fetchPage, listKey, state.attempt]);

  const load = React.useCallback(
    (direction: "next" | "prev", columns: number) => {
      const s = stateRef.current;
      const more = direction === "next" ? s.hasNext : s.hasPrev;
      if (
        inFlight.current[direction] ||
        !more ||
        s.loading.initial ||
        s.error ||
        s.edges.length === 0
      ) {
        return;
      }
      const gen = generation.current;
      inFlight.current[direction] = true;
      dispatch({ type: "loadStarted", direction });
      const cursors =
        direction === "next"
          ? { after: s.edges[s.edges.length - 1].cursor }
          : { before: s.edges[0].cursor };
      fetchPage(cursors).then(
        (page) => {
          if (gen !== generation.current) return;
          inFlight.current[direction] = false;
          dispatch(
            direction === "next"
              ? { type: "nextLoaded", page }
              : { type: "prevLoaded", page, columns },
          );
        },
        (error: unknown) => {
          if (gen !== generation.current) return;
          inFlight.current[direction] = false;
          dispatch({
            type: "loadFailed",
            direction,
            error: error instanceof Error ? error : new Error(String(error)),
          });
        },
      );
    },
    [fetchPage],
  );

  const retry = React.useCallback(() => dispatch({ type: "retry" }), []);
  const markRestored = React.useCallback(
    () => dispatch({ type: "restored" }),
    [],
  );
  const removeImage = React.useCallback(
    (id: string) => dispatch({ type: "removed", id }),
    [],
  );

  return { state, load, retry, markRestored, removeImage };
}

const DeleteImageDoc = gql(`
  mutation DeleteImage($input: DeleteImageInput!) {
    deleteImage(input: $input) {
      id
    }
  }
`);

// Deletes an image and drops it from the Apollo cache, so that other views
// holding it (an album, the image's page) stop showing it.
export function useDeleteImage() {
  const [mutate] = useMutation(DeleteImageDoc);
  return React.useCallback(
    (imageId: string) =>
      mutate({
        variables: { input: { id: imageId } },
        update(cache) {
          cache.evict({
            id: cache.identify({ __typename: "Image", id: imageId }),
          });
          cache.gc();
        },
      }),
    [mutate],
  );
}

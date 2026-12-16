import React from "react";
import classNames from "classnames";
import dayjs from "dayjs";
import { Link } from "react-router";
import { useQuery } from "@apollo/client/react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import { gql } from "~src/__generated__";
import { ListAlbumsQuery } from "~src/__generated__/graphql";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";
import {
  LINK_COLOR,
  SECOND_LAYER,
  SECONDARY_TEXT_COLOR_DIM,
  TEXT_COLOR,
} from "~src/ui/classNames";

const PAGE_SIZE = 50;

const ALBUMS_QUERY = gql(`
  query ListAlbums(
    $filters: AlbumFilterInput
    $after: String
    $first: Int!
    $withIdentifier: Boolean!
  ) {
    viewer {
      id
      albums(filters: $filters, after: $after, first: $first) {
        albums {
          id
          identifier @include(if: $withIdentifier)
          title
          createdAt
          imageCount
          createdBy {
            id
            user {
              id
              email
            }
          }
        }
        hasNextPage
        endCursor
      }
    }
  }
`);

export type ListedAlbum = ListAlbumsQuery["viewer"]["albums"]["albums"][number];

// Who an album belongs to, linked to their images in the site admin.
export function AlbumOwner({ owner }: { owner: ListedAlbum["createdBy"] }) {
  const { t } = useTranslation();
  if (!owner) return <span>{t("siteadmin.albums.ownerDeleted")}</span>;
  return (
    <span>
      {t("siteadmin.albums.owner")}{" "}
      <Link to={routes.siteAdmin.userImages(owner.id)} className={LINK_COLOR}>
        {owner.user.email}
      </Link>
    </span>
  );
}

export function AlbumList({
  createdById,
  albumPath,
  emptyText,
  showOwner = false,
  renderShareLink,
}: {
  // Whose albums to list, or null for everyone's, which only site owners
  // get. Required, so that a page can't list everyone's by leaving it out.
  createdById: string | null;
  albumPath: (albumId: string) => string;
  emptyText: string;
  showOwner?: boolean;
  // Given each album's identifier, which opens its public page to anyone.
  // Identifiers are only requested when this is set.
  renderShareLink?: (identifier: string) => React.ReactNode;
}) {
  const { t } = useTranslation();
  const { data, loading, error, fetchMore } = useQuery(ALBUMS_QUERY, {
    variables: {
      first: PAGE_SIZE,
      withIdentifier: renderShareLink !== undefined,
      filters: createdById === null ? null : { createdBy: createdById },
    },
    fetchPolicy: "cache-and-network",
  });
  const [loadingMore, setLoadingMore] = React.useState(false);

  const result = data?.viewer.albums;
  const endCursor = result?.endCursor;
  const onLoadMore = React.useCallback(async () => {
    if (!endCursor) return;
    setLoadingMore(true);
    try {
      await fetchMore({
        variables: { after: endCursor },
        updateQuery: (prev, { fetchMoreResult }) => ({
          ...fetchMoreResult,
          viewer: {
            ...fetchMoreResult.viewer,
            albums: {
              ...fetchMoreResult.viewer.albums,
              albums: [
                ...prev.viewer.albums.albums,
                ...fetchMoreResult.viewer.albums.albums,
              ],
            },
          },
        }),
      });
    } catch (err) {
      toast.error((err as Error).message);
    } finally {
      setLoadingMore(false);
    }
  }, [endCursor, fetchMore]);

  if (loading && !data) return null;
  if (error && !data) {
    return <p className="text-red-600 dark:text-red-400">{error.message}</p>;
  }

  const albums = result?.albums ?? [];
  if (albums.length === 0) {
    return (
      <p className={classNames("text-sm", SECONDARY_TEXT_COLOR_DIM)}>
        {emptyText}
      </p>
    );
  }

  return (
    <>
      <ul className="space-y-2">
        {albums.map((album) => (
          <li
            key={album.id}
            className={classNames(
              "rounded-md p-3 flex flex-wrap items-center justify-between gap-4",
              SECOND_LAYER,
              TEXT_COLOR,
            )}
          >
            <div className="min-w-0">
              <Link
                to={albumPath(album.id)}
                className="font-medium truncate block hover:underline"
              >
                {album.title || t("album.untitled")}
              </Link>
              <div
                className={classNames(
                  "text-xs mt-1 flex flex-wrap gap-x-4",
                  SECONDARY_TEXT_COLOR_DIM,
                )}
              >
                {showOwner && <AlbumOwner owner={album.createdBy} />}
                <span>
                  {t("album.imageCount", { count: album.imageCount })}
                </span>
                <span>
                  {t("profile.albums.createdAt", {
                    time: dayjs(album.createdAt).format("YYYY-MM-DD HH:mm"),
                  })}
                </span>
              </div>
            </div>
            {album.identifier && renderShareLink?.(album.identifier)}
          </li>
        ))}
      </ul>
      {result?.hasNextPage && (
        <div className="mt-4 flex justify-center">
          <Button
            variant="secondary"
            onClick={onLoadMore}
            disabled={loadingMore}
          >
            {t("profile.albums.loadMore")}
          </Button>
        </div>
      )}
    </>
  );
}

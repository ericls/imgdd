import React from "react";
import classNames from "classnames";
import dayjs from "dayjs";
import { Link, useNavigate } from "react-router";
import { useMutation, useQuery } from "@apollo/client/react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import { gql } from "~src/__generated__";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";
import {
  HEADING_2,
  SECOND_LAYER,
  SECONDARY_TEXT_COLOR_DIM,
  TEXT_COLOR,
} from "~src/ui/classNames";
import { Input } from "~src/ui/input";
import { ShareLinkButtons } from "./shareLink";

const PAGE_SIZE = 50;
const MAX_TITLE_LENGTH = 255;

const ALBUMS_QUERY = gql(`
  query ProfileAlbums($after: String, $first: Int!) {
    viewer {
      id
      albums(after: $after, first: $first) {
        albums {
          id
          identifier
          title
          createdAt
          imageCount
        }
        totalCount
        hasNextPage
        endCursor
      }
    }
  }
`);

const CREATE_ALBUM_MUTATION = gql(`
  mutation CreateAlbum($input: CreateAlbumInput!) {
    createAlbum(input: $input) {
      id
    }
  }
`);

export function ListAlbums() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { data, loading, fetchMore } = useQuery(ALBUMS_QUERY, {
    variables: { first: PAGE_SIZE },
    fetchPolicy: "cache-and-network",
  });
  const [createAlbum, { loading: creating }] = useMutation(
    CREATE_ALBUM_MUTATION,
  );
  const [title, setTitle] = React.useState("");
  const [loadingMore, setLoadingMore] = React.useState(false);

  const onCreate = React.useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      try {
        const result = await createAlbum({
          variables: { input: { title: title.trim() } },
        });
        const id = result.data?.createAlbum.id;
        if (id) navigate(routes.profile.album(id));
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [createAlbum, navigate, title],
  );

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

  const albums = result?.albums ?? [];

  return (
    <div className="m-auto max-w-3xl mx-8">
      <h1 className={classNames(HEADING_2, "font-poppins")}>
        {t("profile.albums.title")}
      </h1>
      <p className={classNames("mt-2 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
        {t("profile.albums.description")}
      </p>

      <form className="mt-6 flex gap-2 max-w-md" onSubmit={onCreate}>
        <Input
          type="text"
          value={title}
          maxLength={MAX_TITLE_LENGTH}
          placeholder={t("profile.albums.titlePlaceholder")}
          aria-label={t("profile.albums.titlePlaceholder")}
          onChange={(e) => setTitle(e.target.value)}
        />
        <Button
          type="submit"
          disabled={creating}
          className="shrink-0 disabled:opacity-50 disabled:cursor-not-allowed"
        >
          {t("profile.albums.create")}
        </Button>
      </form>

      <div className="mt-6">
        {loading && !data ? null : albums.length === 0 ? (
          <p className={classNames("text-sm", SECONDARY_TEXT_COLOR_DIM)}>
            {t("profile.albums.empty")}
          </p>
        ) : (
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
                      to={routes.profile.album(album.id)}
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
                      <span>
                        {t("album.imageCount", { count: album.imageCount })}
                      </span>
                      <span>
                        {t("profile.albums.createdAt", {
                          time: dayjs(album.createdAt).format(
                            "YYYY-MM-DD HH:mm",
                          ),
                        })}
                      </span>
                    </div>
                  </div>
                  <ShareLinkButtons identifier={album.identifier} />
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
        )}
      </div>
    </div>
  );
}

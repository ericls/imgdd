import React from "react";
import { Link, useParams } from "react-router";
import { useApolloClient, useQuery } from "@apollo/client/react";
import classNames from "classnames";
import { useTranslation } from "react-i18next";
import { gql } from "~src/__generated__";
import { PublicAlbumImageFieldsFragment } from "~src/__generated__/graphql";
import {
  HEADING_2,
  LINK_COLOR,
  SECOND_LAYER,
  SECONDARY_TEXT_COLOR_DIM,
  TEXT_COLOR,
} from "~src/ui/classNames";
import { FullScreenLoader } from "~src/ui/fullscreenLoader";
import { useHumanizeDateTime } from "~src/lib/humanizeDateTime";
import { absoluteURL } from "~src/lib/url";
import { appendAlbumImages, lastAlbumImageNumber } from "~src/lib/albumImages";
import { routes } from "~src/routes";

// How often the page checks for new images while it is visible. A check only
// asks for images added since the last one shown.
const POLL_INTERVAL_MS = 5000;
// How often the whole album is loaded again while the page is visible, to
// drop removed and expired images and correct the count. It is also loaded
// again whenever the page becomes visible.
const RELOAD_INTERVAL_MS = 60000;
// How close to the bottom (in px) still counts as following the latest image.
const FOLLOW_THRESHOLD_PX = 200;

const _PublicAlbumImageFields = gql(`
  fragment PublicAlbumImageFields on PublicAlbumImage {
    caption
    addedAt
    number
    beforeNumber
    image {
      id
      url
      name
      nominalWidth
      nominalHeight
    }
  }
`);

const PublicAlbumDoc = gql(`
  query PublicAlbum($id: ID!) {
    publicAlbum(id: $id) {
      id
      title
      createdAt
      imageCount
      truncated
      images {
        ...PublicAlbumImageFields
      }
    }
  }
`);

const PublicAlbumImagesAfterDoc = gql(`
  query PublicAlbumImagesAfter($id: ID!, $number: Int!) {
    publicAlbum(id: $id) {
      id
      imagesAfter(number: $number) {
        truncated
        images {
          ...PublicAlbumImageFields
        }
      }
    }
  }
`);

function isNearBottom() {
  const doc = document.documentElement;
  return (
    doc.scrollHeight - (window.scrollY + window.innerHeight) <
    FOLLOW_THRESHOLD_PX
  );
}

function scrollToBottom(behavior: ScrollBehavior) {
  window.scrollTo({ top: document.documentElement.scrollHeight, behavior });
}

export function AlbumPage() {
  const { albumId } = useParams<{ albumId: string }>();
  const { t } = useTranslation();
  const client = useApolloClient();
  const { data, error, refetch } = useQuery(PublicAlbumDoc, {
    variables: { id: albumId ?? "" },
    skip: !albumId,
    pollInterval: RELOAD_INTERVAL_MS,
    // Don't poll from background tabs.
    skipPollAttempt: () => document.hidden,
  });
  const album = data?.publicAlbum;
  const images = album?.images;
  const shownCount = images?.length ?? 0;
  // Images by number, to show each "after" image next to its before image.
  const byNumber = React.useMemo(
    () => new Map((images ?? []).map((item) => [item.number, item])),
    [images],
  );

  // Poll for images added since the last one shown, and add them to the
  // album in the cache. Each poll reads the list from the cache, so it
  // continues from what the page shows now, full reloads included.
  const loaded = album != null;
  React.useEffect(() => {
    if (!albumId || !loaded) return;
    const albumQuery = { query: PublicAlbumDoc, variables: { id: albumId } };
    let active = true;
    let inFlight = false;
    const poll = async () => {
      const shown = client.cache.readQuery(albumQuery)?.publicAlbum?.images;
      if (document.hidden || inFlight || !shown) return;
      const after = lastAlbumImageNumber(shown);
      inFlight = true;
      try {
        const result = await client.query({
          query: PublicAlbumImagesAfterDoc,
          variables: { id: albumId, number: after },
          // Each result is merged into the album below; caching it under
          // its number would only keep stale copies.
          fetchPolicy: "no-cache",
        });
        if (!active) return;
        const update = result.data?.publicAlbum?.imagesAfter;
        if (!update || update.truncated) {
          // The album is gone, or more was added than one poll lists.
          void refetch();
          return;
        }
        if (update.images.length === 0) return;
        client.cache.updateQuery(albumQuery, (current) =>
          current?.publicAlbum
            ? {
                ...current,
                publicAlbum: appendAlbumImages(
                  current.publicAlbum,
                  update.images,
                ),
              }
            : current,
        );
      } catch {
        // Try again at the next poll; the full reload reports errors.
      } finally {
        inFlight = false;
      }
    };
    const timer = window.setInterval(poll, POLL_INTERVAL_MS);
    const onVisibilityChange = () => {
      if (!document.hidden) void refetch();
    };
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      active = false;
      window.clearInterval(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [albumId, loaded, client, refetch]);

  // Follow new images like a log: keep the latest in view while the reader
  // is at the bottom, otherwise offer a button instead of jumping.
  const following = React.useRef(true);
  // Ids of the images in the previous poll; undefined before the first
  // load. Comparing ids rather than list length keeps working once the album
  // is truncated, when new images push old ones out, and rather than times
  // because an image can be added with an earlier time than one already
  // shown. Only the previous poll counts, so an image removed and added
  // again is new again.
  const seen = React.useRef<Set<string> | undefined>(undefined);
  const [unseenCount, setUnseenCount] = React.useState(0);
  React.useEffect(() => {
    const onScroll = () => {
      following.current = isNearBottom();
      if (following.current) setUnseenCount(0);
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);
  React.useEffect(() => {
    if (images === undefined) return;
    const previous = seen.current;
    seen.current = new Set(images.map((item) => item.image.id));
    if (previous === undefined) {
      // First load: start at the latest image.
      if (images.length > 0) scrollToBottom("auto");
      return;
    }
    const added = images.filter((item) => !previous.has(item.image.id)).length;
    if (added <= 0) return;
    if (following.current) {
      scrollToBottom("smooth");
    } else {
      setUnseenCount((n) => n + added);
    }
  }, [images]);

  if (!data && !error) return <FullScreenLoader />;
  if (error && !data)
    return (
      <div className={classNames("p-8", TEXT_COLOR)}>
        {t("album.errorLoading")}: {error.message}
      </div>
    );
  if (!album)
    return (
      <div className={classNames("p-8", TEXT_COLOR)}>{t("album.notFound")}</div>
    );

  return (
    <div className="w-full max-w-4xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
      <header className="mb-6">
        <h1 className={classNames(HEADING_2, "font-poppins break-words")}>
          {album.title || t("album.untitled")}
        </h1>
        <div
          className={classNames(
            "mt-1 flex items-center gap-2 text-sm",
            SECONDARY_TEXT_COLOR_DIM,
          )}
        >
          <span>{t("album.imageCount", { count: album.imageCount })}</span>
          <span aria-hidden>&middot;</span>
          <span className="inline-flex items-center gap-1.5">
            <span className="relative flex h-2 w-2" aria-hidden>
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75" />
              <span className="relative inline-flex h-2 w-2 rounded-full bg-emerald-500" />
            </span>
            {t("album.live")}
          </span>
        </div>
        {album.truncated && (
          <p className={classNames("mt-2 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
            {t("album.truncated", { count: shownCount })}
          </p>
        )}
      </header>

      {shownCount === 0 ? (
        <p
          className={classNames(
            "rounded-md p-8 text-center",
            SECOND_LAYER,
            SECONDARY_TEXT_COLOR_DIM,
          )}
        >
          {t("album.empty")}
        </p>
      ) : (
        <ol className="space-y-6">
          {images?.map((item) => (
            <AlbumImage
              key={item.image.id}
              item={item}
              before={
                item.beforeNumber != null
                  ? byNumber.get(item.beforeNumber)
                  : undefined
              }
            />
          ))}
        </ol>
      )}

      {unseenCount > 0 && (
        <button
          type="button"
          onClick={() => {
            setUnseenCount(0);
            scrollToBottom("smooth");
          }}
          className="fixed bottom-6 left-1/2 -translate-x-1/2 rounded-full bg-indigo-600 px-4 py-2 text-sm font-medium text-white shadow-lg hover:bg-indigo-500"
        >
          {t("album.newImages", { count: unseenCount })} &darr;
        </button>
      )}
    </div>
  );
}

const IMAGE_CLASS =
  "mx-auto block h-auto max-w-full rounded ring-1 ring-neutral-200 dark:ring-neutral-700";

function AlbumPicture({
  image,
  alt,
}: {
  image: PublicAlbumImageFieldsFragment["image"];
  alt: string;
}) {
  const url = absoluteURL(image.url);
  return (
    <a href={url} target="_blank" rel="noopener noreferrer">
      <img
        src={url}
        alt={alt}
        loading="lazy"
        width={image.nominalWidth}
        height={image.nominalHeight}
        className={IMAGE_CLASS}
      />
    </a>
  );
}

// An "after" image is shown next to its before image, which also keeps its
// own place in the album. The before image is found among the images
// listed; when it is not listed (a truncated album), the image shows alone.
function AlbumImage({
  item,
  before,
}: {
  item: PublicAlbumImageFieldsFragment;
  before?: PublicAlbumImageFieldsFragment;
}) {
  const { t } = useTranslation();
  const { image, caption, addedAt } = item;
  const url = absoluteURL(image.url);
  // When the image joined this album, which is what the list is ordered by.
  const added = useHumanizeDateTime({ datetimeStr: addedAt });
  return (
    <li
      id={`album-image-${image.id}`}
      className={classNames("rounded-md p-3", SECOND_LAYER)}
    >
      <div className="mb-2 flex items-baseline gap-3">
        <span
          className={classNames(
            "font-mono text-sm shrink-0",
            SECONDARY_TEXT_COLOR_DIM,
          )}
        >
          #{item.number}
        </span>
        {/* Captions are plain text: never rendered as HTML or links. */}
        <p
          className={classNames(
            "min-w-0 grow whitespace-pre-wrap break-words",
            TEXT_COLOR,
          )}
        >
          {caption}
        </p>
        <time
          dateTime={addedAt}
          title={new Date(addedAt).toLocaleString()}
          className={classNames("shrink-0 text-sm", SECONDARY_TEXT_COLOR_DIM)}
        >
          {added}
        </time>
      </div>
      {before ? (
        <div className="grid gap-3 sm:grid-cols-2">
          <figure className="min-w-0">
            <figcaption
              className={classNames("mb-1 text-sm", SECONDARY_TEXT_COLOR_DIM)}
            >
              <a
                href={`#album-image-${before.image.id}`}
                className={LINK_COLOR}
              >
                {t("album.before", { number: before.number })}
              </a>
            </figcaption>
            <AlbumPicture
              image={before.image}
              alt={before.caption || before.image.name}
            />
          </figure>
          <figure className="min-w-0">
            <figcaption
              className={classNames("mb-1 text-sm", SECONDARY_TEXT_COLOR_DIM)}
            >
              {t("album.after", { number: item.number })}
            </figcaption>
            <AlbumPicture image={image} alt={caption || image.name} />
          </figure>
        </div>
      ) : (
        <AlbumPicture image={image} alt={caption || image.name} />
      )}
      <div className="mt-2 flex gap-4 text-sm">
        <a
          href={url}
          target="_blank"
          rel="noopener noreferrer"
          className={LINK_COLOR}
        >
          {t("album.openFullSize")}
        </a>
        <Link to={routes.image(image.id)} className={LINK_COLOR}>
          {t("album.details")}
        </Link>
      </div>
    </li>
  );
}

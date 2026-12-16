import React from "react";
import classNames from "classnames";
import { Link, useNavigate, useParams } from "react-router";
import { useMutation, useQuery } from "@apollo/client/react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import { HiCheckCircle } from "react-icons/hi2";
import { gql } from "~src/__generated__";
import { AlbumOwner } from "~src/common/AlbumList";
import { ImageGallery } from "~src/common/ImageGallery/render";
import { RenderingImageItem } from "~src/common/ImageGallery/types";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";
import {
  DEFAULT_INPUT,
  HEADING_2,
  LINK_COLOR,
  SECOND_LAYER,
  SECONDARY_TEXT_COLOR_DIM,
  TEXT_COLOR,
} from "~src/ui/classNames";
import { FullScreenLoader } from "~src/ui/fullscreenLoader";
import { Input } from "~src/ui/input";
import { prompt } from "~src/ui/prompt";
import { ShareLinkButtons } from "./shareLink";

const PAGE_SIZE = 100;
const MAX_TITLE_LENGTH = 255;
const MAX_CAPTION_LENGTH = 2000;
const MAX_IMAGES_PER_CHANGE = 100;

const ALBUM_QUERY = gql(`
  query ManageAlbum($id: ID!, $afterNumber: Int!, $limit: Int!) {
    viewer {
      id
      album(id: $id) {
        id
        identifier
        title
        createdAt
        imageCount
        viewerCanEdit
        createdBy {
          id
          user {
            id
            email
          }
        }
        images(afterNumber: $afterNumber, limit: $limit) {
          images {
            number
            caption
            addedAt
            image {
              id
              url
              name
            }
          }
          hasMore
        }
      }
    }
  }
`);

const UPDATE_ALBUM_MUTATION = gql(`
  mutation UpdateAlbum($input: UpdateAlbumInput!) {
    updateAlbum(input: $input) {
      id
      title
    }
  }
`);

const DELETE_ALBUM_MUTATION = gql(`
  mutation DeleteAlbum($input: DeleteAlbumInput!) {
    deleteAlbum(input: $input) {
      id
    }
  }
`);

const ADD_IMAGES_MUTATION = gql(`
  mutation AddImagesToAlbum($input: AddImagesToAlbumInput!) {
    addImagesToAlbum(input: $input) {
      added
    }
  }
`);

const REMOVE_IMAGES_MUTATION = gql(`
  mutation RemoveImagesFromAlbum($input: RemoveImagesFromAlbumInput!) {
    removeImagesFromAlbum(input: $input) {
      removed
    }
  }
`);

const UPDATE_CAPTION_MUTATION = gql(`
  mutation UpdateAlbumImageCaption($input: UpdateAlbumImageCaptionInput!) {
    updateAlbumImageCaption(input: $input) {
      number
      caption
    }
  }
`);

function TitleEditor({ albumId, title }: { albumId: string; title: string }) {
  const { t } = useTranslation();
  const [value, setValue] = React.useState(title);
  const [updateAlbum, { loading }] = useMutation(UPDATE_ALBUM_MUTATION);
  const onSubmit = React.useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      try {
        await updateAlbum({
          variables: { input: { id: albumId, title: value.trim() } },
        });
        toast(t("profile.albums.renamed"));
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [albumId, t, updateAlbum, value],
  );
  return (
    <form className="flex gap-2 max-w-md" onSubmit={onSubmit}>
      <Input
        type="text"
        value={value}
        maxLength={MAX_TITLE_LENGTH}
        placeholder={t("album.untitled")}
        aria-label={t("profile.albums.titleLabel")}
        onChange={(e) => setValue(e.target.value)}
      />
      <Button
        type="submit"
        variant="secondary"
        disabled={loading || value.trim() === title}
        className="shrink-0 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        {t("profile.albums.rename")}
      </Button>
    </form>
  );
}

type AlbumEntry = {
  number: number;
  caption?: string | null;
  image: { id: string; url: string; name: string };
};

function AlbumImageRow({
  albumId,
  entry,
  canEdit,
  onRemove,
}: {
  albumId: string;
  entry: AlbumEntry;
  canEdit: boolean;
  onRemove: (imageId: string) => void;
}) {
  const { t } = useTranslation();
  const saved = entry.caption ?? "";
  const [caption, setCaption] = React.useState(saved);
  const [savedCaption, setSavedCaption] = React.useState(saved);
  const [updateCaption, { loading }] = useMutation(UPDATE_CAPTION_MUTATION);
  const onSave = React.useCallback(async () => {
    const trimmed = caption.trim();
    if (trimmed === savedCaption) return;
    try {
      const result = await updateCaption({
        variables: {
          input: { albumId, imageId: entry.image.id, caption: trimmed },
        },
      });
      const next = result.data?.updateAlbumImageCaption.caption ?? "";
      setSavedCaption(next);
      setCaption(next);
      toast(t("profile.albums.captionSaved"));
    } catch (err) {
      toast.error((err as Error).message);
    }
  }, [albumId, caption, entry.image.id, savedCaption, t, updateCaption]);

  return (
    <li
      className={classNames(
        "rounded-md p-3 flex gap-4",
        SECOND_LAYER,
        TEXT_COLOR,
      )}
    >
      <Link
        to={routes.profile.image(entry.image.id)}
        className="shrink-0 w-32 h-24 rounded-sm overflow-hidden bg-neutral-100 dark:bg-neutral-900"
      >
        <img
          src={entry.image.url}
          alt={entry.image.name}
          className="w-full h-full object-cover"
        />
      </Link>
      <div className="min-w-0 grow flex flex-col gap-2">
        <div className="flex items-center justify-between gap-2">
          <span className="text-sm truncate" title={entry.image.name}>
            <span className={SECONDARY_TEXT_COLOR_DIM}>#{entry.number}</span>{" "}
            {entry.image.name}
          </span>
          {canEdit && (
            <Button
              variant="secondary"
              className="shrink-0 text-red-600 dark:text-red-400"
              onClick={() => onRemove(entry.image.id)}
            >
              {t("profile.albums.removeImage")}
            </Button>
          )}
        </div>
        {canEdit ? (
          <div className="flex gap-2 items-start">
            <textarea
              className={classNames(
                DEFAULT_INPUT,
                "w-full text-sm min-h-[2.5rem]",
              )}
              rows={2}
              value={caption}
              maxLength={MAX_CAPTION_LENGTH}
              placeholder={t("profile.albums.captionPlaceholder")}
              aria-label={t("profile.albums.captionLabel")}
              onChange={(e) => setCaption(e.target.value)}
            />
            <Button
              variant="secondary"
              onClick={onSave}
              disabled={loading || caption.trim() === savedCaption}
              className="shrink-0 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {t("profile.albums.saveCaption")}
            </Button>
          </div>
        ) : (
          savedCaption && (
            <p className="text-sm whitespace-pre-wrap break-words">
              {savedCaption}
            </p>
          )
        )}
      </div>
    </li>
  );
}

function ImagePicker({
  ownerId,
  inAlbum,
  onAdd,
  onCancel,
  adding,
}: {
  ownerId: string;
  inAlbum: Set<string>;
  onAdd: (imageIds: string[]) => void;
  onCancel: () => void;
  adding: boolean;
}) {
  const { t } = useTranslation();
  // In the order they were picked, which is the order they are added in.
  const [selected, setSelected] = React.useState<string[]>([]);
  const toggle = React.useCallback((id: string) => {
    setSelected((current) =>
      current.includes(id)
        ? current.filter((s) => s !== id)
        : current.length < MAX_IMAGES_PER_CHANGE
          ? [...current, id]
          : current,
    );
  }, []);
  const renderItem = React.useCallback(
    (image: RenderingImageItem) => {
      const already = inAlbum.has(image.id);
      const index = selected.indexOf(image.id);
      return (
        <button
          type="button"
          disabled={already}
          aria-pressed={index >= 0}
          onClick={() => toggle(image.id)}
          className={classNames(
            "relative w-full pb-[80%] overflow-hidden rounded-md border-2 text-left",
            index >= 0 ? "border-indigo-600" : "border-transparent",
            already && "opacity-40 cursor-not-allowed",
          )}
          title={image.name}
        >
          <img
            src={image.url}
            alt={image.name}
            className="absolute inset-0 w-full h-full object-cover"
          />
          {index >= 0 && (
            <span className="absolute top-2 right-2 rounded-full bg-indigo-600 text-white text-xs min-w-6 h-6 px-1 flex items-center justify-center">
              {index + 1}
            </span>
          )}
          {already && (
            <span className="absolute bottom-2 left-2 rounded-sm bg-neutral-900/70 text-white text-xs px-2 py-0.5 flex items-center gap-1">
              <HiCheckCircle />
              {t("profile.albums.alreadyInAlbum")}
            </span>
          )}
        </button>
      );
    },
    [inAlbum, selected, t, toggle],
  );
  return (
    <section
      className={classNames("rounded-md p-4 mt-4", SECOND_LAYER, TEXT_COLOR)}
    >
      <div className="flex flex-wrap items-center justify-between gap-2 mb-4">
        <h2 className="font-medium">{t("profile.albums.pickTitle")}</h2>
        <div className="flex gap-2">
          <Button variant="transparent" onClick={onCancel}>
            {t("profile.albums.cancel")}
          </Button>
          <Button
            disabled={selected.length === 0 || adding}
            onClick={() => onAdd(selected)}
            className="disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {t("profile.albums.addSelected", { count: selected.length })}
          </Button>
        </div>
      </div>
      <ImageGallery createdById={ownerId} itemRenderer={renderItem} />
    </section>
  );
}

// Also used by the site admin, with its own list to go back to.
export function ManageAlbum({
  listPath = routes.profile.albums,
  showOwner = false,
}: {
  listPath?: string;
  showOwner?: boolean;
}) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { albumId = "" } = useParams();
  const { data, loading, error, fetchMore, refetch } = useQuery(ALBUM_QUERY, {
    variables: { id: albumId, afterNumber: 0, limit: PAGE_SIZE },
    fetchPolicy: "cache-and-network",
  });
  const [deleteAlbum] = useMutation(DELETE_ALBUM_MUTATION);
  const [addImages, { loading: adding }] = useMutation(ADD_IMAGES_MUTATION);
  const [removeImages] = useMutation(REMOVE_IMAGES_MUTATION);
  const [picking, setPicking] = React.useState(false);
  const [loadingMore, setLoadingMore] = React.useState(false);

  const album = data?.viewer.album;
  const entries = React.useMemo(() => album?.images.images ?? [], [album]);
  const inAlbum = React.useMemo(
    () => new Set(entries.map((entry) => entry.image.id)),
    [entries],
  );

  const onDelete = React.useCallback(async () => {
    if (!album) return;
    const confirmed = await prompt({
      title: t("profile.albums.deleteConfirmTitle"),
      content: <p>{t("profile.albums.deleteConfirmBody")}</p>,
      yesText: t("profile.albums.delete"),
      yesDestructive: true,
    });
    if (!confirmed) return;
    try {
      await deleteAlbum({ variables: { input: { id: album.id } } });
      toast(t("profile.albums.deleted"));
      navigate(listPath);
    } catch (err) {
      toast.error((err as Error).message);
    }
  }, [album, deleteAlbum, listPath, navigate, t]);

  const onRemove = React.useCallback(
    async (imageId: string) => {
      if (!album) return;
      try {
        await removeImages({
          variables: { input: { albumId: album.id, imageIds: [imageId] } },
        });
        toast(t("profile.albums.imageRemoved"));
        await refetch();
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [album, refetch, removeImages, t],
  );

  const onAdd = React.useCallback(
    async (imageIds: string[]) => {
      if (!album) return;
      try {
        const result = await addImages({
          variables: {
            input: {
              albumId: album.id,
              images: imageIds.map((imageId) => ({ imageId })),
            },
          },
        });
        toast(
          t("profile.albums.imagesAdded", {
            count: result.data?.addImagesToAlbum.added ?? 0,
          }),
        );
        setPicking(false);
        await refetch();
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [addImages, album, refetch, t],
  );

  const onLoadMore = React.useCallback(async () => {
    const last = entries[entries.length - 1];
    if (!last) return;
    setLoadingMore(true);
    try {
      await fetchMore({
        variables: { afterNumber: last.number },
        updateQuery: (prev, { fetchMoreResult }) => {
          const prevAlbum = prev.viewer.album;
          const nextAlbum = fetchMoreResult.viewer.album;
          if (!prevAlbum || !nextAlbum) return fetchMoreResult;
          return {
            ...fetchMoreResult,
            viewer: {
              ...fetchMoreResult.viewer,
              album: {
                ...nextAlbum,
                images: {
                  ...nextAlbum.images,
                  images: [
                    ...prevAlbum.images.images,
                    ...nextAlbum.images.images,
                  ],
                },
              },
            },
          };
        },
      });
    } catch (err) {
      toast.error((err as Error).message);
    } finally {
      setLoadingMore(false);
    }
  }, [entries, fetchMore]);

  if (loading && !data) return <FullScreenLoader />;
  if (error && !data) {
    return (
      <p className="mx-8 text-red-600 dark:text-red-400">{error.message}</p>
    );
  }
  if (!album) {
    return (
      <div className="mx-8">
        <p className={TEXT_COLOR}>{t("album.notFound")}</p>
        <Link to={listPath} className={LINK_COLOR}>
          {t("profile.albums.backToList")}
        </Link>
      </div>
    );
  }

  return (
    <div className="m-auto max-w-4xl mx-8 pb-8">
      <Link to={listPath} className={classNames("text-sm", LINK_COLOR)}>
        {t("profile.albums.backToList")}
      </Link>
      <h1 className={classNames(HEADING_2, "font-poppins mt-2 break-words")}>
        {album.title || t("album.untitled")}
      </h1>
      <p className={classNames("mt-1 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
        {t("album.imageCount", { count: album.imageCount })}
      </p>
      {showOwner && (
        <p className={classNames("mt-1 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
          <AlbumOwner owner={album.createdBy} />
        </p>
      )}

      <div className="mt-4 flex flex-wrap items-center justify-between gap-4">
        <TitleEditor key={album.title} albumId={album.id} title={album.title} />
        <ShareLinkButtons identifier={album.identifier} />
      </div>
      <p className={classNames("mt-2 text-xs", SECONDARY_TEXT_COLOR_DIM)}>
        {t("profile.albums.shareWarning")}
      </p>

      <div className="mt-6 flex flex-wrap gap-2 justify-between items-center">
        <h2 className={classNames("font-medium", TEXT_COLOR)}>
          {t("profile.albums.imagesHeading")}
        </h2>
        <div className="flex gap-2">
          {album.viewerCanEdit && !picking && (
            <Button onClick={() => setPicking(true)}>
              {t("profile.albums.addImages")}
            </Button>
          )}
          <Button
            variant="secondary"
            className="text-red-600 dark:text-red-400"
            onClick={onDelete}
          >
            {t("profile.albums.delete")}
          </Button>
        </div>
      </div>
      {!album.viewerCanEdit && (
        <p className={classNames("mt-2 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
          {t("profile.albums.notCreator")}
        </p>
      )}

      {picking && album.createdBy && (
        <ImagePicker
          ownerId={album.createdBy.id}
          inAlbum={inAlbum}
          onAdd={onAdd}
          onCancel={() => setPicking(false)}
          adding={adding}
        />
      )}

      {entries.length === 0 ? (
        <p className={classNames("mt-4 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
          {t("profile.albums.noImages")}
        </p>
      ) : (
        <ul className="mt-4 space-y-2">
          {entries.map((entry) => (
            <AlbumImageRow
              key={`${entry.image.id}:${entry.caption ?? ""}`}
              albumId={album.id}
              entry={entry}
              canEdit={album.viewerCanEdit}
              onRemove={onRemove}
            />
          ))}
        </ul>
      )}
      {album.images.hasMore && (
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
    </div>
  );
}

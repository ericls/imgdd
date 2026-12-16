import React from "react";
import classNames from "classnames";
import { useNavigate } from "react-router";
import { useMutation } from "@apollo/client/react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import { gql } from "~src/__generated__";
import { AlbumList } from "~src/common/AlbumList";
import { useAuth } from "~src/lib/auth";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";
import { HEADING_2, SECONDARY_TEXT_COLOR_DIM } from "~src/ui/classNames";
import { FullScreenLoader } from "~src/ui/fullscreenLoader";
import { Input } from "~src/ui/input";
import { ShareLinkButtons } from "./shareLink";

const MAX_TITLE_LENGTH = 255;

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
  const { data: authData } = useAuth();
  const userId = authData?.viewer.organizationUser?.id;
  const [createAlbum, { loading: creating }] = useMutation(
    CREATE_ALBUM_MUTATION,
  );
  const [title, setTitle] = React.useState("");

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

  if (!userId) return <FullScreenLoader />;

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
        <AlbumList
          createdById={userId}
          albumPath={routes.profile.album}
          emptyText={t("profile.albums.empty")}
          renderShareLink={(identifier) => (
            <ShareLinkButtons identifier={identifier} />
          )}
        />
      </div>
    </div>
  );
}

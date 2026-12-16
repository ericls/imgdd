import React from "react";
import classNames from "classnames";
import { useTranslation } from "react-i18next";
import { AlbumList } from "~src/common/AlbumList";
import { routes } from "~src/routes";
import { HEADING_2 } from "~src/ui/classNames";

export function ListAlbums() {
  const { t } = useTranslation();
  return (
    <div className="m-auto max-w-5xl">
      <h1 className={classNames(HEADING_2, "font-poppins")}>
        {t("siteadmin.albums.title")}
      </h1>
      <div className="mt-6">
        {/* Share links are left to the album's own page. */}
        <AlbumList
          createdById={null}
          albumPath={routes.siteAdmin.album}
          emptyText={t("siteadmin.albums.empty")}
          showOwner
        />
      </div>
    </div>
  );
}

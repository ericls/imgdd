import { t } from "i18next";
import React from "react";
import classNames from "classnames";
import { ADMIN_MENU_CONFIG } from "~src/common/ImageGallery/menu";
import { ImageGallery } from "~src/common/ImageGallery/render";
import { useSearchParamState } from "~src/lib/hooks";
import { HEADING_2 } from "~src/ui/classNames";
import { Input } from "~src/ui/input";

export function ListImages() {
  const [searchTerm, setSearchTerm, committedSearchTerm] = useSearchParamState(
    "q",
    500,
  );
  return (
    <div className="m-auto max-w-full mx-8">
      <h1 className={classNames(HEADING_2, "font-poppins")}>
        {t("siteadmin.images.list.title")}
      </h1>
      <div className="my-4 w-full max-w-md mt-2">
        <Input
          type="text"
          placeholder={t("siteadmin.images.list.searchPlaceholder")}
          value={searchTerm}
          onChange={(e) => setSearchTerm(e.target.value)}
        />
      </div>
      <div className="mt-6">
        <ImageGallery
          menuConfig={ADMIN_MENU_CONFIG}
          nameContains={committedSearchTerm || undefined}
          persistKey="site-admin-images"
          showCreatorInfo
        />
      </div>
    </div>
  );
}

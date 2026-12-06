import React from "react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import {
  HiOutlineArrowTopRightOnSquare,
  HiOutlineClipboardDocumentList,
} from "react-icons/hi2";
import { copyText } from "~src/lib/copyText";
import { absoluteURL } from "~src/lib/url";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";

// The album's share link. Its identifier opens the public page to anyone,
// so it is shown and copied here but never put in this app's own URLs.
export function albumShareURL(identifier: string) {
  return absoluteURL(routes.album(identifier));
}

export function ShareLinkButtons({ identifier }: { identifier: string }) {
  const { t } = useTranslation();
  const url = albumShareURL(identifier);
  const onCopy = React.useCallback(() => {
    copyText(url, () => toast(t("common.toast.copied")));
  }, [url, t]);
  return (
    <div className="flex gap-2 shrink-0">
      <Button
        variant="secondary"
        onClick={onCopy}
        className="flex items-center gap-1"
        title={url}
      >
        <HiOutlineClipboardDocumentList />
        {t("profile.albums.copyLink")}
      </Button>
      {/* A plain link: the album page must load as its own document. */}
      <a
        href={url}
        target="_blank"
        rel="noreferrer noopener"
        className="flex items-center gap-1 rounded-md px-3 py-2 text-sm bg-neutral-50 dark:bg-neutral-700 hover:bg-neutral-100 dark:hover:bg-neutral-600"
      >
        <HiOutlineArrowTopRightOnSquare />
        {t("profile.albums.open")}
      </a>
    </div>
  );
}

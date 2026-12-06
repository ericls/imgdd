import React from "react";
import classNames from "classnames";
import dayjs from "dayjs";
import { Link } from "react-router";
import { useMutation, useQuery } from "@apollo/client/react";
import { useTranslation } from "react-i18next";
import { toast } from "react-toastify";
import { HiOutlineClipboardDocumentList } from "react-icons/hi2";
import { gql } from "~src/__generated__";
import { copyText } from "~src/lib/copyText";
import { routes } from "~src/routes";
import { Button } from "~src/ui/button";
import {
  HEADING_2,
  LINK_COLOR,
  SECOND_LAYER,
  SECONDARY_TEXT_COLOR_DIM,
  TEXT_COLOR,
} from "~src/ui/classNames";
import { Input } from "~src/ui/input";
import { prompt } from "~src/ui/prompt";
import { SelectWithLabel } from "~src/ui/select";
import { ApiKeyScope } from "~src/__generated__/graphql";
import {
  IMAGE_EXPIRY_CHOICES,
  KEY_EXPIRY_CHOICES,
  useFormatDuration,
} from "./expiry";

const API_KEYS_QUERY = gql(`
  query APIKeys {
    viewer {
      id
      apiKeys {
        id
        name
        keyPrefix
        scope
        expiresAt
        expired
        imageExpiresIn
        createdAt
        lastUsedAt
      }
    }
  }
`);

const CREATE_API_KEY_MUTATION = gql(`
  mutation CreateAPIKey($input: CreateAPIKeyInput!) {
    createAPIKey(input: $input) {
      apiKey {
        id
      }
      secret
    }
  }
`);

const REVOKE_API_KEY_MUTATION = gql(`
  mutation RevokeAPIKey($input: RevokeAPIKeyInput!) {
    revokeAPIKey(input: $input) {
      id
    }
  }
`);

function formatTime(value: string | null | undefined) {
  if (!value) return null;
  return dayjs(value).format("YYYY-MM-DD HH:mm");
}

function NewSecret({ secret, onDone }: { secret: string; onDone: () => void }) {
  const { t } = useTranslation();
  const onCopy = React.useCallback(() => {
    copyText(secret, () => toast(t("common.toast.copied")));
  }, [secret, t]);
  return (
    <div
      className={classNames(
        "rounded-md border border-green-600/50 p-4 my-4",
        SECOND_LAYER,
        TEXT_COLOR,
      )}
    >
      <p className="font-medium mb-2">{t("profile.apiKeys.newKeyTitle")}</p>
      <p className={classNames("text-sm mb-3", SECONDARY_TEXT_COLOR_DIM)}>
        {t("profile.apiKeys.newKeyWarning")}
      </p>
      <div className="flex gap-2 items-center">
        <code className="grow break-all font-mono text-sm bg-neutral-100 dark:bg-neutral-900 rounded-sm p-2 select-all">
          {secret}
        </code>
        <Button
          variant="secondary"
          onClick={onCopy}
          className="flex items-center gap-1 shrink-0"
        >
          <HiOutlineClipboardDocumentList />
          {t("profile.apiKeys.copy")}
        </Button>
      </div>
      <div className="mt-3 flex justify-end">
        <Button variant="transparent" onClick={onDone}>
          {t("profile.apiKeys.done")}
        </Button>
      </div>
    </div>
  );
}

export function APIKeys() {
  const { t } = useTranslation();
  const { data, loading, refetch } = useQuery(API_KEYS_QUERY, {
    fetchPolicy: "cache-and-network",
  });
  const [createAPIKey, { loading: creating }] = useMutation(
    CREATE_API_KEY_MUTATION,
  );
  const [revokeAPIKey] = useMutation(REVOKE_API_KEY_MUTATION);
  const [name, setName] = React.useState("");
  const [scope, setScope] = React.useState<ApiKeyScope>(ApiKeyScope.Full);
  // Seconds; 0 for never.
  const [expiresIn, setExpiresIn] = React.useState(0);
  const [imageExpiresIn, setImageExpiresIn] = React.useState(0);
  const [newSecret, setNewSecret] = React.useState<string | null>(null);
  const formatDuration = useFormatDuration();

  const onCreate = React.useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      const trimmed = name.trim();
      if (!trimmed) return;
      try {
        const result = await createAPIKey({
          variables: {
            input: {
              name: trimmed,
              scope,
              expiresIn: expiresIn || null,
              imageExpiresIn: imageExpiresIn || null,
            },
          },
        });
        const secret = result.data?.createAPIKey.secret;
        if (secret) {
          setNewSecret(secret);
          setName("");
        }
        await refetch();
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [createAPIKey, expiresIn, imageExpiresIn, name, refetch, scope],
  );

  const onRevoke = React.useCallback(
    async (id: string, keyName: string) => {
      const confirmed = await prompt({
        title: t("profile.apiKeys.revokeConfirmTitle"),
        content: (
          <p>{t("profile.apiKeys.revokeConfirmBody", { name: keyName })}</p>
        ),
        yesText: t("profile.apiKeys.revoke"),
        yesDestructive: true,
      });
      if (!confirmed) return;
      try {
        await revokeAPIKey({ variables: { input: { id } } });
        toast(t("profile.apiKeys.revoked"));
        await refetch();
      } catch (err) {
        toast.error((err as Error).message);
      }
    },
    [refetch, revokeAPIKey, t],
  );

  const apiKeys = data?.viewer.apiKeys ?? [];

  return (
    <div className="m-auto max-w-3xl mx-8">
      <h1 className={classNames(HEADING_2, "font-poppins")}>
        {t("profile.apiKeys.title")}
      </h1>
      <p className={classNames("mt-2 text-sm", SECONDARY_TEXT_COLOR_DIM)}>
        {t("profile.apiKeys.description")}{" "}
        <Link to={routes.apiDocs} className={LINK_COLOR}>
          {t("profile.apiKeys.docsLink")}
        </Link>
      </p>

      <form className="mt-6 max-w-xl" onSubmit={onCreate}>
        <div className="flex gap-2">
          <Input
            type="text"
            value={name}
            maxLength={100}
            placeholder={t("profile.apiKeys.namePlaceholder")}
            aria-label={t("profile.apiKeys.namePlaceholder")}
            onChange={(e) => setName(e.target.value)}
          />
          <Button
            type="submit"
            disabled={creating || !name.trim()}
            className="shrink-0 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {t("profile.apiKeys.create")}
          </Button>
        </div>
        <div
          className={classNames(
            "mt-3 grid gap-3 sm:grid-cols-3 text-sm",
            TEXT_COLOR,
          )}
        >
          <SelectWithLabel
            label={t("profile.apiKeys.scopeLabel")}
            value={scope}
            onChange={(e) => setScope(e.target.value as ApiKeyScope)}
          >
            <option value={ApiKeyScope.Full}>
              {t("profile.apiKeys.scopeFull")}
            </option>
            <option value={ApiKeyScope.Upload}>
              {t("profile.apiKeys.scopeUpload")}
            </option>
          </SelectWithLabel>
          <SelectWithLabel
            label={t("profile.apiKeys.expiresInLabel")}
            value={expiresIn}
            onChange={(e) => setExpiresIn(Number(e.target.value))}
          >
            {KEY_EXPIRY_CHOICES.map((seconds) => (
              <option key={seconds} value={seconds}>
                {seconds ? formatDuration(seconds) : t("profile.apiKeys.never")}
              </option>
            ))}
          </SelectWithLabel>
          <SelectWithLabel
            label={t("profile.apiKeys.imageExpiresInLabel")}
            value={imageExpiresIn}
            onChange={(e) => setImageExpiresIn(Number(e.target.value))}
          >
            {IMAGE_EXPIRY_CHOICES.map((seconds) => (
              <option key={seconds} value={seconds}>
                {seconds
                  ? formatDuration(seconds)
                  : t("profile.apiKeys.keepImages")}
              </option>
            ))}
          </SelectWithLabel>
        </div>
        <p className={classNames("mt-2 text-xs", SECONDARY_TEXT_COLOR_DIM)}>
          {t("profile.apiKeys.agentHint")}
        </p>
      </form>

      {newSecret && (
        <NewSecret secret={newSecret} onDone={() => setNewSecret(null)} />
      )}

      <div className="mt-6">
        {loading && !data ? null : apiKeys.length === 0 ? (
          <p className={classNames("text-sm", SECONDARY_TEXT_COLOR_DIM)}>
            {t("profile.apiKeys.empty")}
          </p>
        ) : (
          <ul className="space-y-2">
            {apiKeys.map((key) => (
              <li
                key={key.id}
                className={classNames(
                  "rounded-md p-3 flex items-center justify-between gap-4",
                  SECOND_LAYER,
                  TEXT_COLOR,
                )}
              >
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium truncate">{key.name}</span>
                    {key.scope === ApiKeyScope.Upload && (
                      <span className="text-xs rounded-sm px-1.5 py-0.5 bg-indigo-100 text-indigo-700 dark:bg-indigo-900/60 dark:text-indigo-200">
                        {t("profile.apiKeys.scopeUpload")}
                      </span>
                    )}
                    {key.expired && (
                      <span className="text-xs rounded-sm px-1.5 py-0.5 bg-red-100 text-red-700 dark:bg-red-900/60 dark:text-red-200">
                        {t("profile.apiKeys.expired")}
                      </span>
                    )}
                  </div>
                  <div
                    className={classNames(
                      "text-xs mt-1 flex flex-wrap gap-x-4",
                      SECONDARY_TEXT_COLOR_DIM,
                    )}
                  >
                    <code className="font-mono">{key.keyPrefix}…</code>
                    <span>
                      {t("profile.apiKeys.createdAt", {
                        time: formatTime(key.createdAt),
                      })}
                    </span>
                    <span>
                      {key.lastUsedAt
                        ? t("profile.apiKeys.lastUsedAt", {
                            time: formatTime(key.lastUsedAt),
                          })
                        : t("profile.apiKeys.neverUsed")}
                    </span>
                    {key.expiresAt && !key.expired && (
                      <span>
                        {t("profile.apiKeys.expiresAt", {
                          time: formatTime(key.expiresAt),
                        })}
                      </span>
                    )}
                    {key.imageExpiresIn && (
                      <span>
                        {t("profile.apiKeys.imagesExpireAfter", {
                          duration: formatDuration(key.imageExpiresIn),
                        })}
                      </span>
                    )}
                  </div>
                </div>
                <Button
                  variant="secondary"
                  className="shrink-0 text-red-600 dark:text-red-400"
                  onClick={() => onRevoke(key.id, key.name)}
                >
                  {t("profile.apiKeys.revoke")}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </div>
  );
}

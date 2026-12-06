import React from "react";
import Markdown, { Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { Link, useLocation } from "react-router";
import { useAuth } from "~src/lib/auth";
import { humanFileSize } from "~src/lib/humanizeFileSize";
import { headingIds } from "~src/lib/markdownHeadings";
import { FullScreenLoader } from "~src/ui/fullscreenLoader";
import { routes } from "~src/routes";

// The reference itself is the server's markdown, with this instance's
// limits and URLs filled in, so the page and /docs/api.md cannot drift.
const API_DOCS_MARKDOWN_PATH = "/docs/api.md";

// Ids this page used before it was rendered from the markdown, so links to
// them keep working.
const LEGACY_ANCHORS: Record<string, string> = {
  "create-album": "createalbum",
  "create-images": "createimages",
  "add-images-to-album": "addimagestoalbum",
  "remove-images-from-album": "removeimagesfromalbum",
  errors: "error-codes",
};

type HeadingTag = "h1" | "h2" | "h3" | "h4" | "h5" | "h6";

function useAPIDocsMarkdown() {
  const [state, setState] = React.useState<{
    markdown?: string;
    error?: string;
  }>({});
  React.useEffect(() => {
    let active = true;
    fetch(API_DOCS_MARKDOWN_PATH)
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.text();
      })
      .then((markdown) => active && setState({ markdown }))
      .catch((err: Error) => active && setState({ error: err.message }));
    return () => {
      active = false;
    };
  }, []);
  return state;
}

// The page renders after the markdown arrives, too late for the browser to
// scroll to the URL's #section by itself.
function useScrollToHash(ready: boolean) {
  const { hash } = useLocation();
  React.useEffect(() => {
    if (!ready || !hash) return;
    const id = decodeURIComponent(hash.slice(1));
    const target = document.getElementById(LEGACY_ANCHORS[id] ?? id);
    target?.scrollIntoView();
  }, [ready, hash]);
}

function AccountNote() {
  const { data } = useAuth();
  const isAuthenticated = !!data?.viewer.organizationUser;
  const uploadLimit = data?.viewer.uploadLimitBytes;
  const limit = uploadLimit ? (
    <>
      {" "}
      Each image can be up to <strong>{humanFileSize(uploadLimit)}</strong>
      {isAuthenticated ? " for your account." : " for anonymous uploads."}
    </>
  ) : null;
  return (
    <aside className="not-prose mb-8 rounded-md border border-neutral-200 p-4 text-sm dark:border-neutral-700">
      {isAuthenticated ? (
        <>
          Manage your API keys on the{" "}
          <Link to={routes.profile.apiKeys} className="underline">
            API keys page
          </Link>
          .
        </>
      ) : (
        <>
          <Link to="/auth" className="underline">
            Sign in
          </Link>{" "}
          to create API keys.
        </>
      )}
      {limit}
    </aside>
  );
}

export function APIDocsPage() {
  const { markdown, error } = useAPIDocsMarkdown();
  useScrollToHash(markdown !== undefined);

  const components = React.useMemo<Components>(() => {
    const ids = markdown ? headingIds(markdown) : new Map<number, string>();
    const heading =
      (Tag: HeadingTag): Components[HeadingTag] =>
      ({ node, ...props }) => (
        <Tag id={ids.get(node?.position?.start.line ?? 0)} {...props} />
      );
    return {
      h1: heading("h1"),
      h2: heading("h2"),
      h3: heading("h3"),
      h4: heading("h4"),
      h5: heading("h5"),
      h6: heading("h6"),
      // Wide tables scroll on their own instead of widening the page.
      // eslint-disable-next-line @typescript-eslint/no-unused-vars
      table: ({ node, ...props }) => (
        <div className="overflow-x-auto">
          <table {...props} />
        </div>
      ),
    };
  }, [markdown]);

  if (markdown === undefined && error === undefined) {
    return <FullScreenLoader />;
  }
  // Inline code in text can hold long URLs, so it may wrap anywhere to fit
  // a phone. In tables it stays whole, since the table scrolls instead.
  // Headings leave room for the fixed header when jumped to.
  return (
    <article className="prose prose-neutral dark:prose-invert prose-code:before:content-none prose-code:after:content-none prose-headings:scroll-mt-20 [&_p>code]:[overflow-wrap:anywhere] [&_li>code]:[overflow-wrap:anywhere] [&_td>code]:whitespace-nowrap max-w-3xl mx-auto px-4 py-8">
      <AccountNote />
      {markdown !== undefined ? (
        <Markdown remarkPlugins={[remarkGfm]} components={components}>
          {markdown}
        </Markdown>
      ) : (
        <p>
          The API reference could not be loaded ({error}). It is also available
          as <a href={API_DOCS_MARKDOWN_PATH}>plain markdown</a>.
        </p>
      )}
    </article>
  );
}

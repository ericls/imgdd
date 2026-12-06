declare global {
  interface Window {
    // Set by the server's page template: true when this document was served
    // as a private-link page (an album), without analytics and with
    // no-referrer and noindex. See isPrivateLinkPage in
    // httpserver/app_handlers.go.
    PRIVATE_LINK?: boolean;
  }
}

// Whether navigating to target, a private-link page, must load it as a new
// document rather than render it in this one. The server only protects such
// a page (no analytics, no referrer, noindex) when it serves the document.
// Rendered inside a document served as an ordinary page, analytics already
// running there could record the private URL.
//
// documentURL is the URL this document was loaded from. Navigating there is
// never reloaded, whatever the server said about it, so a page cannot reload
// itself forever. privateLink is undefined when there is no server template,
// as with a development server; nothing is reloaded then either.
export function needsFullPageLoad(
  target: URL,
  privateLink: boolean | undefined,
  documentURL: URL,
): boolean {
  if (privateLink !== false) return false;
  return (
    target.origin !== documentURL.origin ||
    target.pathname !== documentURL.pathname
  );
}

// A route loader for private-link pages: when needed, loads the page as a
// new document instead, and holds the navigation until the browser leaves.
// React Router runs loaders before it changes the URL, so the private URL
// never enters this document's history.
export function privateLinkLoader({ request }: { request: Request }) {
  const target = new URL(request.url);
  if (!needsFullPageLoad(target, window.PRIVATE_LINK, documentLoadURL())) {
    return null;
  }
  window.location.assign(target.href);
  return new Promise<never>(() => {});
}

// The URL this document was loaded from, which history changes don't affect.
function documentLoadURL(): URL {
  const [entry] = performance.getEntriesByType("navigation");
  return new URL(entry?.name ?? window.location.href);
}

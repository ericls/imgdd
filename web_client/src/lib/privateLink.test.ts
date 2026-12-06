import { describe, expect, it } from "vitest";
import { needsFullPageLoad } from "./privateLink";

const url = (path: string) => new URL(path, "https://img.example.com");

describe("needsFullPageLoad", () => {
  it("loads an album in full from a page that may run analytics", () => {
    expect(needsFullPageLoad(url("/albums/abc"), false, url("/"))).toBe(true);
    expect(needsFullPageLoad(url("/albums/abc"), false, url("/images/1"))).toBe(
      true,
    );
  });

  it("renders it in place when the document is already private", () => {
    expect(
      needsFullPageLoad(url("/albums/def"), true, url("/albums/abc")),
    ).toBe(false);
  });

  it("never reloads the URL the document was loaded from", () => {
    expect(
      needsFullPageLoad(url("/albums/abc"), false, url("/albums/abc")),
    ).toBe(false);
    expect(
      needsFullPageLoad(url("/albums/abc?x=1"), false, url("/albums/abc")),
    ).toBe(false);
  });

  it("does nothing without the server's template", () => {
    expect(needsFullPageLoad(url("/albums/abc"), undefined, url("/"))).toBe(
      false,
    );
  });
});

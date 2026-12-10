import React from "react";
import { render, screen, waitFor } from "@testing-library/react";
import { MockedProvider } from "@apollo/client/testing/react";
import { MemoryRouter } from "react-router";
import { mockResizeObserver } from "jsdom-testing-mocks";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ImagesQueryDocument } from "~src/__generated__/graphql";
import { ImageGallery } from "./render";

mockResizeObserver();

type Cursors = { after?: string | null; before?: string | null };

function imagesPage(
  from: number,
  to: number,
  { hasNext, hasPrev }: { hasNext: boolean; hasPrev: boolean },
) {
  const edges = [];
  for (let n = from; n < to; n++) {
    edges.push({
      __typename: "ImageEdge",
      cursor: `c${n}`,
      node: {
        __typename: "Image",
        id: `img${n}`,
        url: `/image/${n}.png`,
        name: `image ${n}`,
        nominalWidth: 10,
        nominalHeight: 10,
        nominalByteSize: 100,
        createdAt: "2026-01-01T00:00:00Z",
        parent: null,
        createdBy: null,
      },
    });
  }
  return {
    data: {
      viewer: {
        __typename: "Viewer",
        id: "viewer",
        images: {
          __typename: "ImagesResult",
          pageInfo: {
            __typename: "ImagePageInfo",
            hasNextPage: hasNext,
            hasPreviousPage: hasPrev,
            totalCount: 40,
          },
          edges,
        },
      },
    },
  };
}

// Answers the images query made with exactly these cursors, and counts the
// requests.
function imagesMock(cursors: Cursors, result: ReturnType<typeof imagesPage>) {
  const matched = vi.fn();
  return {
    matched,
    mock: {
      request: {
        query: ImagesQueryDocument,
        variables: (vars: Record<string, unknown>) => {
          const ok =
            (vars.after ?? null) === (cursors.after ?? null) &&
            (vars.before ?? null) === (cursors.before ?? null);
          if (ok) matched();
          return ok;
        },
      },
      result,
    },
  };
}

function renderGallery(
  mocks: ReturnType<typeof imagesMock>[],
  props: React.ComponentProps<typeof ImageGallery> = {},
  url = "/",
) {
  return render(
    <MockedProvider mocks={mocks.map((m) => m.mock)}>
      <MemoryRouter initialEntries={[url]}>
        <ImageGallery {...props} />
      </MemoryRouter>
    </MockedProvider>,
  );
}

const preview = (n: number) => `preview of image file: image ${n}`;

beforeEach(() => {
  // jsdom does no layout: make the grid one 280px column wide, sitting at
  // the top of the viewport, and its rows 100px tall.
  vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(100);
  vi.spyOn(Element.prototype, "getBoundingClientRect").mockReturnValue({
    x: 0,
    y: 0,
    top: 0,
    left: 0,
    right: 280,
    bottom: 0,
    width: 280,
    height: 0,
    toJSON: () => ({}),
  });
});

afterEach(() => {
  vi.restoreAllMocks();
});

describe("ImageGallery", () => {
  it("loads the next page on its own while the end is near", async () => {
    // 10 rows of 108px: the end is within a viewport (768px) of the top.
    const first = imagesMock(
      {},
      imagesPage(0, 10, { hasNext: true, hasPrev: false }),
    );
    const second = imagesMock(
      { after: "c9" },
      imagesPage(10, 30, { hasNext: false, hasPrev: true }),
    );
    renderGallery([first, second]);

    expect(await screen.findByAltText(preview(0))).toBeInTheDocument();
    expect(await screen.findByAltText(preview(15))).toBeInTheDocument();
    expect(second.matched).toHaveBeenCalled();
    // Only the rows near the viewport (8 visible and 8 more) are rendered.
    expect(screen.queryByAltText(preview(16))).not.toBeInTheDocument();
    // Nothing more to load: no button.
    expect(
      screen.queryByRole("button", { name: "imageGallery.loadMore" }),
    ).not.toBeInTheDocument();
  });

  it("does not load more while the end is far away", async () => {
    const first = imagesMock(
      {},
      imagesPage(0, 24, { hasNext: true, hasPrev: false }),
    );
    const second = imagesMock(
      { after: "c23" },
      imagesPage(24, 30, { hasNext: false, hasPrev: true }),
    );
    renderGallery([first, second]);

    expect(await screen.findByAltText(preview(0))).toBeInTheDocument();
    expect(
      await screen.findByRole("button", { name: "imageGallery.loadMore" }),
    ).toBeInTheDocument();
    expect(second.matched).not.toHaveBeenCalled();
  });

  describe("with a position in the URL", () => {
    let scrollBy: ReturnType<typeof vi.fn>;
    beforeEach(() => {
      scrollBy = vi.fn();
      window.scrollBy = scrollBy as unknown as typeof window.scrollBy;
    });

    it("starts at the saved image and fills in the images above", async () => {
      const fromTop = imagesMock(
        {},
        imagesPage(0, 24, { hasNext: true, hasPrev: false }),
      );
      const restored = imagesMock(
        { after: "c11" },
        imagesPage(12, 24, { hasNext: false, hasPrev: true }),
      );
      const above = imagesMock(
        { before: "c12" },
        imagesPage(0, 12, { hasNext: true, hasPrev: false }),
      );
      renderGallery(
        [fromTop, restored, above],
        { keepPositionInUrl: true },
        "/?from=c11&at=12.5",
      );

      expect(await screen.findByAltText(preview(12))).toBeInTheDocument();
      expect(restored.matched).toHaveBeenCalled();
      expect(fromTop.matched).not.toHaveBeenCalled();
      // One column, rows 100px + 8px gap: row 12 and a half.
      expect(scrollBy).toHaveBeenCalledWith(0, 12.5 * 108);
      // The images above are fetched into their placeholders.
      expect(await screen.findByAltText(preview(0))).toBeInTheDocument();
      expect(above.matched).toHaveBeenCalled();
    });

    it("starts at the top when the saved image is gone", async () => {
      const restored = imagesMock(
        { after: "c11" },
        imagesPage(0, 0, { hasNext: false, hasPrev: false }),
      );
      const fromTop = imagesMock(
        {},
        imagesPage(0, 6, { hasNext: false, hasPrev: false }),
      );
      renderGallery(
        [restored, fromTop],
        { keepPositionInUrl: true },
        "/?from=c11&at=12",
      );

      expect(await screen.findByAltText(preview(0))).toBeInTheDocument();
      await waitFor(() => expect(fromTop.matched).toHaveBeenCalled());
      expect(scrollBy).not.toHaveBeenCalled();
    });

    it("ignores it in a gallery that does not keep its position", async () => {
      const fromTop = imagesMock(
        {},
        imagesPage(0, 24, { hasNext: true, hasPrev: false }),
      );
      const restored = imagesMock(
        { after: "c11" },
        imagesPage(12, 24, { hasNext: false, hasPrev: true }),
      );
      renderGallery([fromTop, restored], {}, "/?from=c11&at=12.5");

      expect(await screen.findByAltText(preview(0))).toBeInTheDocument();
      expect(fromTop.matched).toHaveBeenCalled();
      expect(restored.matched).not.toHaveBeenCalled();
      expect(scrollBy).not.toHaveBeenCalled();
    });
  });

  it("starts a new list when the search changes", async () => {
    const consoleError = vi.spyOn(console, "error");
    const page = (name: string, from: number) => ({
      request: {
        query: ImagesQueryDocument,
        variables: (vars: Record<string, unknown>) =>
          (vars.filters as { nameContains?: string }).nameContains === name,
      },
      result: imagesPage(from, from + 3, { hasNext: false, hasPrev: false }),
      // Strict mode runs the loading effect twice.
      maxUsageCount: 2,
    });
    const tree = (name: string) => (
      <React.StrictMode>
        <MockedProvider mocks={[page("a", 0), page("b", 100)]}>
          <MemoryRouter>
            <ImageGallery nameContains={name} />
          </MemoryRouter>
        </MockedProvider>
      </React.StrictMode>
    );
    const { rerender } = render(tree("a"));
    expect(await screen.findByAltText(preview(0))).toBeInTheDocument();

    rerender(tree("b"));
    expect(await screen.findByAltText(preview(100))).toBeInTheDocument();
    expect(screen.queryByAltText(preview(0))).not.toBeInTheDocument();
    expect(consoleError).not.toHaveBeenCalled();
  });
});

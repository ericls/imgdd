import React from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { InMemoryCache } from "@apollo/client";
import { MockedProvider } from "@apollo/client/testing/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import {
  AuthDocument,
  ListAlbumsDocument,
  ListAlbumsQueryVariables,
} from "~src/__generated__/graphql";
import { AuthProvider } from "~src/lib/auth";
import { ListAlbums as ProfileAlbums } from "~src/profile/pages/albums/listAlbums";
import { ListAlbums as AdminAlbums } from "~src/site-admin/pages/albums/listAlbums";

// A site owner, who gets everyone's albums unless the query filters them.
const authMock = {
  request: { query: AuthDocument },
  result: {
    data: {
      viewer: {
        __typename: "Viewer",
        id: "viewer",
        organizationUser: {
          __typename: "OrganizationUser",
          id: "me",
          user: {
            __typename: "User",
            id: "my-user",
            email: "me@home.arpa",
            name: "me",
          },
        },
        hasAdminAccess: true,
        hasSiteOwnerAccess: true,
        uploadLimitBytes: 1,
      },
    },
  },
};

function album(id: string, ownerId: string | null) {
  return {
    __typename: "Album",
    id,
    identifier: `secret-${id}`,
    title: `title ${id}`,
    createdAt: "2026-01-01T00:00:00Z",
    imageCount: 1,
    createdBy: ownerId && {
      __typename: "OrganizationUser",
      id: ownerId,
      user: {
        __typename: "User",
        id: `user-${ownerId}`,
        email: `${ownerId}@home.arpa`,
      },
    },
  };
}

// Answers any albums query with the next page, and records its variables.
function renderPage(
  page: React.ReactNode,
  pages: ReturnType<typeof album>[][],
) {
  const sent = vi.fn();
  const cache = new InMemoryCache();
  const albumMocks = pages.map((albums, i) => ({
    request: {
      query: ListAlbumsDocument,
      variables: (vars: ListAlbumsQueryVariables) => {
        sent(vars);
        return true;
      },
    },
    result: {
      data: {
        viewer: {
          __typename: "Viewer",
          id: "viewer",
          albums: {
            __typename: "AlbumsResult",
            albums,
            hasNextPage: i < pages.length - 1,
            endCursor: `c${i}`,
          },
        },
      },
    },
  }));
  render(
    <MockedProvider mocks={[authMock, ...albumMocks]} cache={cache}>
      <AuthProvider>
        <MemoryRouter>{page}</MemoryRouter>
      </AuthProvider>
    </MockedProvider>,
  );
  return { sent, cache };
}

describe("album lists", () => {
  it("asks for only the viewer's own albums in the profile", async () => {
    const { sent } = renderPage(<ProfileAlbums />, [[album("a", "me")]]);
    const link = await screen.findByRole("link", { name: "title a" });
    expect(link).toHaveAttribute("href", "/profile/albums/a");
    expect(sent).toHaveBeenCalled();
    for (const [vars] of sent.mock.calls) {
      expect(vars.filters).toEqual({ createdBy: "me" });
    }
    expect(
      screen.getByRole("link", { name: "profile.albums.open" }),
    ).toHaveAttribute("href", expect.stringContaining("/albums/secret-a"));
  });

  it("keeps the owner filter when loading more", async () => {
    const { sent } = renderPage(<ProfileAlbums />, [
      [album("a", "me")],
      [album("b", "me")],
    ]);
    await userEvent.click(
      await screen.findByRole("button", { name: "profile.albums.loadMore" }),
    );
    await screen.findByRole("link", { name: "title b" });
    expect(screen.getByRole("link", { name: "title a" })).toBeInTheDocument();
    expect(sent).toHaveBeenLastCalledWith(
      expect.objectContaining({ filters: { createdBy: "me" }, after: "c0" }),
    );
  });

  it("lists everyone's albums with their owners in the site admin", async () => {
    const { sent, cache } = renderPage(<AdminAlbums />, [
      [album("a", "someone"), album("b", null)],
    ]);
    const link = await screen.findByRole("link", { name: "title a" });
    expect(link).toHaveAttribute("href", "/site-admin/albums/a");
    expect(
      screen.getByRole("link", { name: "someone@home.arpa" }),
    ).toHaveAttribute("href", "/site-admin/users/someone/images");
    expect(
      screen.getByText("siteadmin.albums.ownerDeleted"),
    ).toBeInTheDocument();
    expect(sent.mock.calls[0][0].filters).toBeNull();
    // The secret share links are neither requested nor shown.
    for (const [vars] of sent.mock.calls) {
      expect(vars.withIdentifier).toBe(false);
    }
    expect(JSON.stringify(cache.extract())).not.toContain("secret-");
    expect(document.body.innerHTML).not.toContain("secret-");
  });
});

/**
 * IMGDD - A simple image hosting program
 * Copyright (C) 2025 @ericls
 *
 * Licensed under the GNU Affero General Public License v3.0.
 * See https://www.gnu.org/licenses/agpl-3.0.txt for details.
 */
import "./lib/sessionTokenInterceptor";

import React from "react";
import { createRoot } from "react-dom/client";
import { ToastContainer } from "react-toastify";
import { ApolloProvider } from "@apollo/client/react";
import { createBrowserRouter, Navigate } from "react-router";
import { routes, routeSegments } from "~src/routes";
import { RouterProvider } from "react-router/dom";

import "./entry.css";
import "../node_modules/react-toastify/dist/ReactToastify.css";
import { DarkModeContext, DarkModeProvider } from "./lib/darkMode";

import { i18nReady } from "./i18n";
import { apolloClient } from "./apollo";
import { AuthProvider } from "./lib/auth";
import { AppLayout } from "./app/layout";
import { AppMainPage } from "./app/pages/main";
import { PromptContainer } from "./ui/prompt";
import { SlotsProvider } from "./lib/slot";
import { privateLinkLoader } from "./lib/privateLink";

function AutoDarkToastContainer() {
  const darkContext = React.useContext(DarkModeContext);
  return (
    <ToastContainer
      position="bottom-center"
      theme={darkContext.isDarkMode ? "dark" : "light"}
    />
  );
}

function ErrorPage() {
  return <div>Something went wrong</div>;
}

const router = createBrowserRouter([
  {
    path: routeSegments.siteAdmin,
    lazy: async () => {
      const { SiteAdminLayout } = await import("~src/site-admin/layout");
      return {
        element: <SiteAdminLayout />,
      };
    },
    errorElement: <ErrorPage />,
    children: [
      {
        path: "",
        element: <Navigate to={routes.siteAdmin.images} replace />,
      },
      {
        path: `${routeSegments.users}/*`,
        lazy: async () => {
          const { Users } =
            await import("~src/site-admin/pages/users/usersIndex");
          return {
            element: <Users />,
          };
        },
      },
      {
        path: `${routeSegments.images}/*`,
        lazy: async () => {
          const { Images } =
            await import("~src/site-admin/pages/images/imagesIndex");
          return {
            element: <Images />,
          };
        },
      },
      {
        path: `${routeSegments.albums}/*`,
        lazy: async () => {
          const { Albums } =
            await import("~src/site-admin/pages/albums/albumsIndex");
          return {
            element: <Albums />,
          };
        },
      },
      {
        path: `${routeSegments.storage}/*`,
        index: true,
        lazy: async () => {
          const { StorageConfig } =
            await import("~src/site-admin/pages/storageConfig/storageConfigIndex");
          return {
            element: <StorageConfig />,
          };
        },
      },
    ],
  },
  {
    path: routeSegments.profile,
    lazy: async () => {
      const { ProfileLayout } = await import("~src/profile/layout");
      return {
        element: <ProfileLayout />,
      };
    },
    children: [
      {
        path: "",
        element: <Navigate to={routes.profile.images} replace />,
      },
      {
        path: routeSegments.images,
        element: <Navigate to="list" replace />,
      },
      {
        path: `${routeSegments.images}/list`,
        lazy: async () => {
          const { ListImages } =
            await import("~src/profile/pages/images/listImages");
          return {
            element: <ListImages />,
          };
        },
      },
      {
        path: `${routeSegments.images}/:imageId`,
        lazy: async () => {
          const { ImageDetail } = await import("~src/editor/ImageDetail");
          return {
            element: <ImageDetail />,
          };
        },
      },
      {
        path: routeSegments.albums,
        lazy: async () => {
          const { ListAlbums } =
            await import("~src/profile/pages/albums/listAlbums");
          return {
            element: <ListAlbums />,
          };
        },
      },
      {
        path: `${routeSegments.albums}/:albumId`,
        lazy: async () => {
          const { ManageAlbum } =
            await import("~src/profile/pages/albums/manageAlbum");
          return {
            element: <ManageAlbum />,
          };
        },
      },
      {
        path: routeSegments.apiKeys,
        lazy: async () => {
          const { APIKeys } =
            await import("~src/profile/pages/apiKeys/apiKeys");
          return {
            element: <APIKeys />,
          };
        },
      },
      {
        path: `${routeSegments.images}/:imageId/edit`,
        lazy: async () => {
          const { ImageEditor } = await import("~src/editor/ImageEditor");
          return {
            element: <ImageEditor />,
          };
        },
      },
    ],
  },
  {
    path: "/",
    element: <AppLayout />,
    errorElement: <ErrorPage />,
    children: [
      {
        path: "/",
        index: true,
        element: <AppMainPage />,
      },
      {
        path: `${routeSegments.images}/:imageId`,
        lazy: async () => {
          const { PublicImageDetail } = await import("~src/editor/ImageDetail");
          return {
            element: <PublicImageDetail />,
          };
        },
      },
      {
        path: `${routeSegments.albums}/:albumId`,
        // An album's URL is its only protection: reaching one by in-app
        // navigation loads it as a new document, which the server serves
        // without analytics.
        loader: privateLinkLoader,
        lazy: async () => {
          const { AlbumPage } = await import("./app/pages/album");
          return {
            element: <AlbumPage />,
          };
        },
      },
      {
        path: routes.apiDocs,
        lazy: async () => {
          const { APIDocsPage } = await import("./app/pages/apiDocs");
          return {
            element: <APIDocsPage />,
          };
        },
      },
      {
        path: "/auth/forgot-password",
        lazy: async () => {
          const { ForgotPasswordPage } =
            await import("./app/pages/forgotPassword");
          return {
            element: <ForgotPasswordPage />,
          };
        },
      },
      {
        path: "/auth/reset-password",
        lazy: async () => {
          const { ResetPasswordPage } =
            await import("./app/pages/resetPassword");
          return {
            element: <ResetPasswordPage />,
          };
        },
      },
      {
        path: "/auth",
        lazy: async () => {
          const { AuthPage } = await import("./app/pages/auth");
          return {
            element: <AuthPage />,
          };
        },
      },
    ],
  },
]);

function Root() {
  return (
    <React.StrictMode>
      <SlotsProvider>
        <ApolloProvider client={apolloClient}>
          <AuthProvider>
            <DarkModeProvider>
              <PromptContainer />
              <RouterProvider router={router} />
              <AutoDarkToastContainer />
            </DarkModeProvider>
          </AuthProvider>
        </ApolloProvider>
      </SlotsProvider>
    </React.StrictMode>
  );
}

const appRoot = document.getElementById("app");
if (appRoot) {
  const domRoot = createRoot(appRoot);
  i18nReady.finally(() => {
    domRoot.render(<Root />);
  });
} else {
  console.error("Failed to load dom");
}

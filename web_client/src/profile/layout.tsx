import React from "react";
import { Navigate, Outlet } from "react-router";
import {
  PiBooks as AlbumsIcon,
  PiImages as ImagesIcon,
  PiKey as KeyIcon,
} from "react-icons/pi";
import { DashboardLayout } from "~src/common/layout/dashboardLayout";
import { useTranslation } from "react-i18next";
import { useAuth } from "~src/lib/auth";
import { FullScreenLoader } from "~src/ui/fullscreenLoader";
import { routes } from "~src/routes";

export function ProfileLayout() {
  const { t } = useTranslation();
  const { data: authData, isLoading } = useAuth();

  const sideBarMenuGroups = React.useMemo(
    () => [
      {
        title: t("profile.nav.general"),
        items: [
          {
            title: t("profile.nav.images"),
            to: "/profile/images",
            icon: <ImagesIcon />,
            active: (location: { pathname: string }) =>
              location.pathname.startsWith("/profile/images"),
          },
          {
            title: t("profile.nav.albums"),
            to: routes.profile.albums,
            icon: <AlbumsIcon />,
            active: (location: { pathname: string }) =>
              location.pathname.startsWith(routes.profile.albums),
          },
          {
            title: t("profile.nav.apiKeys"),
            to: routes.profile.apiKeys,
            icon: <KeyIcon />,
            active: (location: { pathname: string }) =>
              location.pathname.startsWith(routes.profile.apiKeys),
          },
        ],
      },
    ],
    [t],
  );

  if (isLoading) return <FullScreenLoader />;
  if (!authData?.viewer.organizationUser) return <Navigate to="/" replace />;

  return (
    <DashboardLayout
      menuGroups={sideBarMenuGroups}
      mainAreaClassName="profile-main"
    >
      <Outlet />
    </DashboardLayout>
  );
}

export default ProfileLayout;

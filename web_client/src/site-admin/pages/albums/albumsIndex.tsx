import React from "react";
import { Route, Routes } from "react-router";
import { ManageAlbum } from "~src/profile/pages/albums/manageAlbum";
import { routes } from "~src/routes";
import { ListAlbums } from "./listAlbums";

export function Albums() {
  return (
    <Routes>
      <Route path="/" element={<ListAlbums />} />
      <Route
        path=":albumId"
        element={<ManageAlbum listPath={routes.siteAdmin.albums} showOwner />}
      />
    </Routes>
  );
}

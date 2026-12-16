export const routeSegments = {
  siteAdmin: "site-admin",
  profile: "profile",
  users: "users",
  images: "images",
  storage: "storage",
  apiKeys: "api-keys",
  albums: "albums",
} as const;

export const routes = {
  image: (imageId: string) => `/${routeSegments.images}/${imageId}`,
  // The public album page. albumId is the album's identifier, a capability:
  // keep it out of every other route's URL (see privateLinkLoader).
  album: (albumId: string) => `/${routeSegments.albums}/${albumId}`,
  apiDocs: "/docs/api",
  siteAdmin: {
    root: `/${routeSegments.siteAdmin}`,
    images: `/${routeSegments.siteAdmin}/${routeSegments.images}`,
    albums: `/${routeSegments.siteAdmin}/${routeSegments.albums}`,
    // By internal id, like profile.album.
    album: (albumId: string) =>
      `/${routeSegments.siteAdmin}/${routeSegments.albums}/${albumId}`,
    users: `/${routeSegments.siteAdmin}/${routeSegments.users}`,
    userImages: (orgUserId: string) =>
      `/${routeSegments.siteAdmin}/${routeSegments.users}/${orgUserId}/${routeSegments.images}`,
  },
  profile: {
    root: `/${routeSegments.profile}`,
    images: `/${routeSegments.profile}/${routeSegments.images}`,
    apiKeys: `/${routeSegments.profile}/${routeSegments.apiKeys}`,
    albums: `/${routeSegments.profile}/${routeSegments.albums}`,
    // Addressed by the album's internal id, not its identifier: this page
    // is an ordinary page that analytics may record.
    album: (albumId: string) =>
      `/${routeSegments.profile}/${routeSegments.albums}/${albumId}`,
    image: (imageId: string) =>
      `/${routeSegments.profile}/${routeSegments.images}/${imageId}`,
    editImage: (imageId: string) =>
      `/${routeSegments.profile}/${routeSegments.images}/${imageId}/edit`,
  },
};

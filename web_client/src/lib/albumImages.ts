// Adds images from a poll to the end of an album's list. Only images
// numbered above the last one listed are added: numbers are taken in the
// order images join the album, so anything at or below it is already listed
// or was removed since. imageCount grows by the number added; the next full
// load of the album sets it exactly.
export function appendAlbumImages<
  Item extends { number: number },
  Album extends { images: Item[]; imageCount: number },
>(album: Album, newImages: readonly Item[]): Album {
  const last = lastAlbumImageNumber(album.images);
  const fresh = newImages.filter((item) => item.number > last);
  if (fresh.length === 0) return album;
  return {
    ...album,
    images: [...album.images, ...fresh],
    imageCount: album.imageCount + fresh.length,
  };
}

// The number of the last image listed, or 0 for an empty list, which is
// below every image's number.
export function lastAlbumImageNumber(
  images: readonly { number: number }[],
): number {
  return images.length > 0 ? images[images.length - 1].number : 0;
}

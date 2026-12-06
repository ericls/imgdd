package image

import (
	"fmt"
	"time"

	dm "github.com/ericls/imgdd/domainmodels"
)

// ImageNotAddableError names an image that cannot be added to an album: it
// does not exist, belongs to someone else, or has expired. These are
// reported alike, so nobody can learn about someone else's images.
type ImageNotAddableError struct {
	ImageId string
}

func (e *ImageNotAddableError) Error() string {
	return fmt.Sprintf("image %s not found", e.ImageId)
}

// AddOwnImagesToAlbum adds images to an album for editor, enforcing the
// album permission model (see dm.Album): editor must have created the album
// and own every image, and the images must not have expired, since an
// expired image would never show in the album. The request is all or
// nothing. It returns how many images were newly added.
func AddOwnImagesToAlbum(repo ImageRepo, album *dm.Album, editor *dm.OrganizationUser, entries []dm.AlbumImageEntry, now time.Time) (int, error) {
	if album == nil || !album.CanBeEditedBy(editor) {
		return 0, ErrAlbumNotFound
	}
	ids := make([]string, len(entries))
	for i, entry := range entries {
		ids[i] = entry.ImageId
	}
	images, err := repo.GetImagesByIds(ids)
	if err != nil {
		return 0, err
	}
	addable := make(map[string]bool, len(images))
	for _, img := range images {
		if img != nil && img.CreatedById == editor.Id && !img.IsExpiredAt(now) {
			addable[img.Id] = true
		}
	}
	for _, id := range ids {
		if !addable[id] {
			return 0, &ImageNotAddableError{ImageId: id}
		}
	}
	return repo.AddImagesToAlbum(album.Id, entries, editor.Id)
}

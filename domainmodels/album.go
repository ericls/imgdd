package domainmodels

import "time"

// AlbumMaxTitleLength is the maximum length of an album title, in characters.
const AlbumMaxTitleLength = 255

// AlbumMaxImagesPerChange caps how many images one call adds to or removes
// from an album.
const AlbumMaxImagesPerChange = 100

// ImageMaxCaptionLength is the maximum length of an image's caption in an
// album, in characters.
const ImageMaxCaptionLength = 2000

// Album groups images in the order they were added, e.g. the screenshots of
// one agent run. Albums and images are many-to-many: an image can be in any
// number of albums, with a different caption in each.
//
// Permission model:
//   - View: anyone holding the Identifier (it is a capability URL, like an
//     image link). An album page never reveals the image's other albums.
//   - Create: authenticated users only, who become the owner.
//   - Add: only the owner. Uploading into the album adds the new image; an
//     upload-only API key may upload only into albums created with that same
//     key (CanBeUploadedToWith);
//     adding an existing image also requires owning that image, so nobody can
//     put someone else's image on their album page.
//   - Remove, and edit an image's caption in the album: only the owner.
//     Removing an image from an album never deletes the image.
//   - Rename and delete: whoever can manage the owner (OrganizationUser.
//     CanManage: the owner, their organization's admins, the site owner).
//     Deleting an album never deletes its images.
//
// Identifier is the capability: it opens the album page, so it must never
// appear in the URL of any page but that one. Id is internal. The
// authenticated API exposes it to address albums when managing them, which
// is safe since it does not open the album page.
type Album struct {
	Id          string
	Identifier  string
	Title       string
	CreatedById string
	// CreatedByAPIKeyId is the API key the album was created with, or "" when
	// it was created without one (or the key was deleted).
	CreatedByAPIKeyId string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CanBeEditedBy reports whether ou may add and remove the album's images and
// edit their captions there: only the album's creator.
func (a *Album) CanBeEditedBy(ou *OrganizationUser) bool {
	return ou != nil && a.CreatedById == ou.Id
}

// CanBeUploadedToWith reports whether ou, calling with key (nil for none),
// may upload images into the album. Only the creator may; an upload-only key
// only into albums it created itself, since the ids of the owner's other
// albums are in their share links and a leaked key must not post there.
func (a *Album) CanBeUploadedToWith(ou *OrganizationUser, key *APIKey) bool {
	if !a.CanBeEditedBy(ou) {
		return false
	}
	if key != nil && key.Scope != APIKeyScopeFull {
		return a.CreatedByAPIKeyId != "" && a.CreatedByAPIKeyId == key.Id
	}
	return true
}

// AlbumMembership is an album an image is in, with the image's caption,
// time added and number there.
type AlbumMembership struct {
	Album   *Album
	Caption string
	AddedAt time.Time
	Number  int
}

// AlbumImageEntry is an image to add to an album, with its caption there.
type AlbumImageEntry struct {
	ImageId string
	// Caption describes the image in this album, or "" for none.
	Caption string
}

// AlbumImage is an image as listed in an album.
type AlbumImage struct {
	Image *Image
	// Caption describes the image in this album, or "" for none.
	Caption string
	// AddedAt is when the image was added to this album.
	AddedAt time.Time
	// Number is the image's number in the album, from 1 for the first image
	// added, and sets its place in the album's order. It never changes:
	// removing or expiring an image leaves a gap in the numbers rather than
	// renumbering the images after it.
	Number int
	// BeforeNumber is the number in the same album of the image this one is
	// the "after" of (see createImages' parent), or 0 when it has none, or
	// that image is not a live image in this album.
	BeforeNumber int
}

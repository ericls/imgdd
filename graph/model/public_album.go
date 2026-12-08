package model

import "time"

type PublicAlbum struct {
	// AlbumID is the album's internal id, used to resolve imagesAfter. It is
	// not part of the schema.
	AlbumID string `json:"-"`
	// ID is the album's public identifier, never its internal id.
	ID         string              `json:"id"`
	Title      string              `json:"title"`
	CreatedAt  time.Time           `json:"createdAt"`
	Images     []*PublicAlbumImage `json:"images"`
	ImageCount int                 `json:"imageCount"`
	Truncated  bool                `json:"truncated"`
}

// PublicAlbumImage is an image's place in an album.
type PublicAlbumImage struct {
	Image   *PublicImage `json:"image"`
	Caption *string      `json:"caption"`
	AddedAt time.Time    `json:"addedAt"`
	Number  int          `json:"number"`
	// BeforeNumber is null when the image has no before image in the album.
	BeforeNumber *int `json:"beforeNumber"`
}

// Album is an album as seen by those who can manage it.
type Album struct {
	ID         string    `json:"id"`
	Identifier string    `json:"identifier"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
	// CreatedByID is the creator's organization user id, for resolving
	// createdBy and permissions. It is not part of the schema.
	CreatedByID string `json:"-"`
	// KnownImageCount is the album's image count when it was fetched along
	// with the album, saving imageCount a query. It is not part of the schema.
	KnownImageCount *int `json:"-"`
}

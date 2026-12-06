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
}

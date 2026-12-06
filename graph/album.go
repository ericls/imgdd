package graph

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/graph/model"
)

// DefaultPublicAlbumMaxImages caps how many images the public album query
// returns, unless Resolver.PublicAlbumMaxImages says otherwise. The album page
// polls this query, so the cap also bounds the cost of a poll. When an album
// has more, the newest images are kept, since the page is a live view of what
// the agent is doing now.
const DefaultPublicAlbumMaxImages = 500

func (r *Resolver) publicAlbumMaxImages() int {
	if r.PublicAlbumMaxImages > 0 {
		return r.PublicAlbumMaxImages
	}
	return DefaultPublicAlbumMaxImages
}

// requestsAlbumListing reports whether the publicAlbum field being resolved
// selects any field filled from the album's full listing.
func requestsAlbumListing(ctx context.Context) bool {
	for _, field := range graphql.CollectFieldsCtx(ctx, nil) {
		switch field.Name {
		case "images", "imageCount", "truncated":
			return true
		}
	}
	return false
}

func publicAlbumImages(images []*dm.AlbumImage) []*model.PublicAlbumImage {
	result := make([]*model.PublicAlbumImage, len(images))
	for i, entry := range images {
		item := &model.PublicAlbumImage{
			Image:   model.FromPublicImage(entry.Image.ToPublic()),
			AddedAt: entry.AddedAt,
			Number:  entry.Number,
		}
		if entry.Caption != "" {
			caption := entry.Caption
			item.Caption = &caption
		}
		result[i] = item
	}
	return result
}

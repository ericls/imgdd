package graph

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/99designs/gqlgen/graphql"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/graph/model"
	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/google/uuid"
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
		if entry.BeforeNumber > 0 {
			before := entry.BeforeNumber
			item.BeforeNumber = &before
		}
		result[i] = item
	}
	return result
}

// MaxAlbumsPerPage caps viewer.albums' first.
const MaxAlbumsPerPage = 100

// MaxAlbumImagesPerPage caps Album.images' limit.
const MaxAlbumImagesPerPage = 100

// errAlbumNotFound is returned for an album that does not exist or that the
// viewer cannot manage, alike, so nobody learns about others' albums.
var errAlbumNotFound = errors.New("album not found")

// errRateLimited is returned when a rate limiter refuses a request.
var errRateLimited = errors.New("rate limited, slow down")

// checkRateLimit returns errRateLimited when limiter refuses viewer.
func checkRateLimit(limiter *ratelimit.RateLimiter, viewer *dm.OrganizationUser) error {
	if limiter != nil && viewer != nil && limiter.IsRateLimited(viewer.Id) {
		return errRateLimited
	}
	return nil
}

// limitAlbumChange applies limiter to the viewer before a mutation changes
// an album, so lookups are limited too.
func (r *Resolver) limitAlbumChange(ctx context.Context, limiter *ratelimit.RateLimiter) error {
	viewer := identity.GetCurrentOrganizationUser(r.ContextUserManager, ctx)
	if viewer == nil {
		return fmt.Errorf("unauthorized")
	}
	return checkRateLimit(limiter, viewer)
}

// errAlbumNotEditable is returned to those who can manage an album but did
// not create it, when they try to change its images. See dm.Album.
var errAlbumNotEditable = errors.New("only the album's creator can change its images")

func albumModel(album *dm.Album) *model.Album {
	return &model.Album{
		ID:          album.Id,
		Identifier:  album.Identifier,
		Title:       album.Title,
		CreatedAt:   album.CreatedAt,
		UpdatedAt:   album.UpdatedAt,
		CreatedByID: album.CreatedById,
	}
}

func albumImageModel(entry *dm.AlbumImage) *model.AlbumImage {
	return &model.AlbumImage{
		Image:   model.FromImage(entry.Image),
		Caption: optionalCaption(entry.Caption),
		AddedAt: entry.AddedAt,
		Number:  entry.Number,
	}
}

func optionalCaption(caption string) *string {
	if caption == "" {
		return nil
	}
	return &caption
}

// albumManageChecker answers canManageAlbum for many albums of one viewer,
// looking up each creator once. The viewer's own albums and the site owner
// need no lookup at all.
type albumManageChecker struct {
	r       *Resolver
	viewer  *dm.OrganizationUser
	answers map[string]bool
}

func (r *Resolver) newAlbumManageChecker(viewer *dm.OrganizationUser) *albumManageChecker {
	return &albumManageChecker{r: r, viewer: viewer, answers: map[string]bool{}}
}

func (c *albumManageChecker) canManage(album *dm.Album) bool {
	if c.viewer == nil {
		return false
	}
	if album.CreatedById == c.viewer.Id || c.viewer.IsSiteOwner() {
		return true
	}
	answer, ok := c.answers[album.CreatedById]
	if !ok {
		answer = c.r.canManageAlbum(c.viewer, album)
		c.answers[album.CreatedById] = answer
	}
	return answer
}

// canManageAlbum reports whether viewer may see, rename and delete album:
// whoever can manage its creator. Only the site owner can manage an album
// whose creator was deleted.
func (r *Resolver) canManageAlbum(viewer *dm.OrganizationUser, album *dm.Album) bool {
	if viewer == nil {
		return false
	}
	var creator *dm.OrganizationUser
	if album.CreatedById != "" {
		creator = r.IdentityRepo.GetOrganizationUserById(album.CreatedById)
	}
	return viewer.CanManage(creator)
}

// manageableAlbum returns the live album with the given internal id if the
// viewer can manage it, and the viewer; errAlbumNotFound otherwise.
func (r *Resolver) manageableAlbum(ctx context.Context, id string) (*dm.Album, *dm.OrganizationUser, error) {
	viewer := identity.GetCurrentOrganizationUser(r.ContextUserManager, ctx)
	if viewer == nil {
		return nil, nil, fmt.Errorf("unauthorized")
	}
	album, err := r.ImageRepo.GetAlbumById(id)
	if err != nil {
		return nil, nil, err
	}
	if album == nil || !r.canManageAlbum(viewer, album) {
		return nil, nil, errAlbumNotFound
	}
	return album, viewer, nil
}

// editableAlbum is manageableAlbum for changes to the album's images, which
// only its creator may make.
func (r *Resolver) editableAlbum(ctx context.Context, id string) (*dm.Album, *dm.OrganizationUser, error) {
	album, viewer, err := r.manageableAlbum(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !album.CanBeEditedBy(viewer) {
		return nil, nil, errAlbumNotEditable
	}
	return album, viewer, nil
}

// albumTitle trims and checks a title.
func albumTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) > dm.AlbumMaxTitleLength {
		return "", fmt.Errorf("the title can be at most %d characters", dm.AlbumMaxTitleLength)
	}
	if !dm.ValidText(title) {
		return "", fmt.Errorf("the title cannot contain control characters")
	}
	return title, nil
}

// albumCaption trims and checks a caption.
func albumCaption(caption string) (string, error) {
	caption = strings.TrimSpace(caption)
	if utf8.RuneCountInString(caption) > dm.ImageMaxCaptionLength {
		return "", fmt.Errorf("a caption can be at most %d characters", dm.ImageMaxCaptionLength)
	}
	if !dm.ValidText(caption) {
		return "", fmt.Errorf("a caption cannot contain control characters")
	}
	return caption, nil
}

// albumImageIds checks the image ids of a change to an album, 1 to
// dm.AlbumMaxImagesPerChange valid, distinct ids, and returns them in
// canonical form.
func albumImageIds(ids []string) ([]string, error) {
	if len(ids) == 0 || len(ids) > dm.AlbumMaxImagesPerChange {
		return nil, fmt.Errorf("give 1 to %d images", dm.AlbumMaxImagesPerChange)
	}
	canonical := make([]string, len(ids))
	seen := make(map[string]bool, len(ids))
	for i, id := range ids {
		parsed, err := uuid.Parse(strings.TrimSpace(id))
		if err != nil {
			return nil, fmt.Errorf("image %s not found", id)
		}
		canonical[i] = parsed.String()
		if seen[canonical[i]] {
			return nil, fmt.Errorf("image %s is given more than once", id)
		}
		seen[canonical[i]] = true
	}
	return canonical, nil
}

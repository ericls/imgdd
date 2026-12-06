package graph_test

import (
	"fmt"

	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/ratelimit"
	"testing"
	"time"

	"github.com/99designs/gqlgen/client"
	"github.com/stretchr/testify/require"
)

type managedAlbum struct {
	ID            string
	Identifier    string
	Title         string
	ImageCount    int
	ViewerCanEdit bool
	CreatedBy     *struct{ ID string }
}

const managedAlbumFields = `id identifier title imageCount viewerCanEdit createdBy { id }`

func listAlbums(tc *TestContext, vars ...client.Option) (struct {
	Viewer struct {
		Albums struct {
			Albums      []managedAlbum
			TotalCount  int
			HasNextPage bool
			EndCursor   *string
		}
	}
}, error) {
	var resp struct {
		Viewer struct {
			Albums struct {
				Albums      []managedAlbum
				TotalCount  int
				HasNextPage bool
				EndCursor   *string
			}
		}
	}
	err := tc.client.Post(`
	query albums($createdBy: ID, $after: String, $first: Int! = 20) {
		viewer {
			albums(filters: { createdBy: $createdBy }, after: $after, first: $first) {
				albums { `+managedAlbumFields+` }
				totalCount
				hasNextPage
				endCursor
			}
		}
	}`, &resp, vars...)
	return resp, err
}

func getAlbum(tc *TestContext, id string) (*managedAlbum, error) {
	var resp struct{ Viewer struct{ Album *managedAlbum } }
	err := tc.client.Post(`query album($id: ID!) { viewer { album(id: $id) { `+managedAlbumFields+` } } }`, &resp, client.Var("id", id))
	return resp.Viewer.Album, err
}

func tAlbumsListsOwnAlbumsWithCounts(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	other := tc.forceAuthenticate()
	_, err := tc.imageRepo.CreateAlbum("other's", other.Id)
	require.NoError(t, err)
	owner := tc.forceAuthenticate()
	older, err := tc.imageRepo.CreateAlbum("older", owner.Id)
	require.NoError(t, err)
	createAlbumImage(t, tc, owner.Id, sd.Id, older.Id, "")
	expired := createAlbumImage(t, tc, owner.Id, sd.Id, older.Id, "")
	past := time.Now().Add(-time.Minute)
	_, err = tc.imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
	require.NoError(t, err)
	newer, err := tc.imageRepo.CreateAlbum("newer", owner.Id)
	require.NoError(t, err)

	resp, err := listAlbums(tc)
	require.NoError(t, err)
	got := resp.Viewer.Albums
	require.Equal(t, 2, got.TotalCount)
	require.False(t, got.HasNextPage)
	require.Len(t, got.Albums, 2)
	require.Equal(t, newer.Id, got.Albums[0].ID)
	require.Equal(t, newer.Identifier, got.Albums[0].Identifier)
	require.Equal(t, 0, got.Albums[0].ImageCount)
	require.True(t, got.Albums[0].ViewerCanEdit)
	require.Equal(t, owner.Id, got.Albums[0].CreatedBy.ID)
	require.Equal(t, older.Id, got.Albums[1].ID)
	require.Equal(t, 1, got.Albums[1].ImageCount)

	// Paging.
	resp, err = listAlbums(tc, client.Var("first", 1))
	require.NoError(t, err)
	require.True(t, resp.Viewer.Albums.HasNextPage)
	require.Equal(t, newer.Id, resp.Viewer.Albums.Albums[0].ID)
	resp, err = listAlbums(tc, client.Var("first", 1), client.Var("after", *resp.Viewer.Albums.EndCursor))
	require.NoError(t, err)
	require.False(t, resp.Viewer.Albums.HasNextPage)
	require.Equal(t, older.Id, resp.Viewer.Albums.Albums[0].ID)

	// Someone else's albums are off limits.
	_, err = listAlbums(tc, client.Var("createdBy", other.Id))
	require.Error(t, err)
	album, err := getAlbum(tc, older.Id)
	require.NoError(t, err)
	require.Equal(t, 1, album.ImageCount)
	tc.setAuthenticatedUser(other)
	album, err = getAlbum(tc, older.Id)
	require.NoError(t, err)
	require.Nil(t, album)

	// Anonymous viewers get nothing.
	tc.clearAuthenticationInfo()
	_, err = listAlbums(tc)
	require.Error(t, err)
}

func tSiteOwnerManagesButCannotEditOthersAlbums(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("owner's", owner.Id)
	require.NoError(t, err)
	img := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	siteOwner := tc.forceAuthenticate(asSiteOwner)
	_, err = tc.imageRepo.CreateAlbum("site owner's", siteOwner.Id)
	require.NoError(t, err)

	resp, err := listAlbums(tc)
	require.NoError(t, err)
	require.Equal(t, 2, resp.Viewer.Albums.TotalCount)
	resp, err = listAlbums(tc, client.Var("createdBy", owner.Id))
	require.NoError(t, err)
	require.Len(t, resp.Viewer.Albums.Albums, 1)
	require.False(t, resp.Viewer.Albums.Albums[0].ViewerCanEdit)

	// Rename: allowed.
	var renamed struct{ UpdateAlbum managedAlbum }
	require.NoError(t, tc.client.Post(`mutation { updateAlbum(input: {id: "`+album.Id+`", title: "  renamed  "}) { `+managedAlbumFields+` } }`, &renamed))
	require.Equal(t, "renamed", renamed.UpdateAlbum.Title)

	// Changing the images: not allowed.
	var out map[string]any
	require.ErrorContains(t, tc.client.Post(`mutation { removeImagesFromAlbum(input: {albumId: "`+album.Id+`", imageIds: ["`+img.Id+`"]}) { removed } }`, &out), "only the album's creator")
	require.ErrorContains(t, tc.client.Post(`mutation { updateAlbumImageCaption(input: {albumId: "`+album.Id+`", imageId: "`+img.Id+`", caption: "x"}) { number } }`, &out), "only the album's creator")

	// Delete: allowed; the image is kept.
	var deleted struct{ DeleteAlbum struct{ ID string } }
	require.NoError(t, tc.client.Post(`mutation { deleteAlbum(input: {id: "`+album.Id+`"}) { id } }`, &deleted))
	require.Equal(t, album.Id, deleted.DeleteAlbum.ID)
	gone, err := tc.imageRepo.GetAlbumById(album.Id)
	require.NoError(t, err)
	require.Nil(t, gone)
	kept, err := tc.imageRepo.GetImageById(img.Id)
	require.NoError(t, err)
	require.NotNil(t, kept)
	resp, err = listAlbums(tc, client.Var("createdBy", owner.Id))
	require.NoError(t, err)
	require.Empty(t, resp.Viewer.Albums.Albums)
}

func tOthersCannotManageAlbums(t *testing.T, tc *TestContext) {
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("owner's", owner.Id)
	require.NoError(t, err)
	tc.forceAuthenticate()
	var out map[string]any
	require.ErrorContains(t, tc.client.Post(`mutation { updateAlbum(input: {id: "`+album.Id+`", title: "x"}) { id } }`, &out), "album not found")
	require.ErrorContains(t, tc.client.Post(`mutation { deleteAlbum(input: {id: "`+album.Id+`"}) { id } }`, &out), "album not found")
	require.ErrorContains(t, tc.client.Post(`mutation { deleteAlbum(input: {id: "not-a-uuid"}) { id } }`, &out), "album not found")
	still, err := tc.imageRepo.GetAlbumById(album.Id)
	require.NoError(t, err)
	require.Equal(t, "owner's", still.Title)
}

func tCreatorEditsAlbumImages(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	other := tc.forceAuthenticate()
	othersImage := createAlbumImage(t, tc, other.Id, sd.Id, "", "")
	owner := tc.forceAuthenticate()
	a := createAlbumImage(t, tc, owner.Id, sd.Id, "", "")
	b := createAlbumImage(t, tc, owner.Id, sd.Id, "", "")
	expired := createAlbumImage(t, tc, owner.Id, sd.Id, "", "")
	past := time.Now().Add(-time.Minute)
	_, err := tc.imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
	require.NoError(t, err)

	var created struct{ CreateAlbum managedAlbum }
	require.NoError(t, tc.client.Post(`mutation { createAlbum(input: {title: "mine"}) { `+managedAlbumFields+` } }`, &created))
	albumId := created.CreateAlbum.ID
	require.True(t, created.CreateAlbum.ViewerCanEdit)
	require.NotEqual(t, albumId, created.CreateAlbum.Identifier)

	add := func(images string) (int, error) {
		var resp struct{ AddImagesToAlbum struct{ Added int } }
		err := tc.client.Post(`mutation { addImagesToAlbum(input: {albumId: "`+albumId+`", images: [`+images+`]}) { added } }`, &resp)
		return resp.AddImagesToAlbum.Added, err
	}
	// All or nothing: someone else's or an expired image fails the request.
	_, err = add(`{imageId: "` + a.Id + `"}, {imageId: "` + othersImage.Id + `"}`)
	require.ErrorContains(t, err, "image "+othersImage.Id+" not found")
	_, err = add(`{imageId: "` + expired.Id + `"}`)
	require.ErrorContains(t, err, "not found")
	_, err = add(`{imageId: "` + a.Id + `"}, {imageId: "` + a.Id + `"}`)
	require.ErrorContains(t, err, "more than once")
	added, err := add(`{imageId: "` + a.Id + `", caption: "first"}, {imageId: "` + b.Id + `"}`)
	require.NoError(t, err)
	require.Equal(t, 2, added)
	added, err = add(`{imageId: "` + a.Id + `"}`)
	require.NoError(t, err)
	require.Equal(t, 0, added)

	var caption struct {
		UpdateAlbumImageCaption struct {
			Caption *string
			Number  int
			Image   struct{ ID string }
		}
	}
	require.NoError(t, tc.client.Post(`mutation { updateAlbumImageCaption(input: {albumId: "`+albumId+`", imageId: "`+b.Id+`", caption: "second"}) { caption number image { id } } }`, &caption))
	require.Equal(t, "second", *caption.UpdateAlbumImageCaption.Caption)
	require.Equal(t, 2, caption.UpdateAlbumImageCaption.Number)
	require.NoError(t, tc.client.Post(`mutation { updateAlbumImageCaption(input: {albumId: "`+albumId+`", imageId: "`+a.Id+`", caption: ""}) { caption number image { id } } }`, &caption))
	require.Nil(t, caption.UpdateAlbumImageCaption.Caption)
	var out map[string]any
	require.ErrorContains(t, tc.client.Post(`mutation { updateAlbumImageCaption(input: {albumId: "`+albumId+`", imageId: "`+othersImage.Id+`", caption: "x"}) { number } }`, &out), "not in the album")

	var page struct {
		Viewer struct {
			Album struct {
				Images struct {
					Images []struct {
						Caption *string
						Number  int
						Image   struct{ ID string }
					}
					HasMore bool
				}
			}
		}
	}
	query := `query { viewer { album(id: "` + albumId + `") { images(afterNumber: %d, limit: 1) { images { caption number image { id } } hasMore } } } }`
	require.NoError(t, tc.client.Post(sprintf(query, 0), &page))
	require.True(t, page.Viewer.Album.Images.HasMore)
	require.Equal(t, a.Id, page.Viewer.Album.Images.Images[0].Image.ID)
	require.NoError(t, tc.client.Post(sprintf(query, 1), &page))
	require.False(t, page.Viewer.Album.Images.HasMore)
	require.Equal(t, "second", *page.Viewer.Album.Images.Images[0].Caption)

	// An image lists the albums it is in, for those who can manage them.
	var imageAlbums struct {
		Viewer struct {
			Image struct {
				Albums []struct {
					Album   struct{ ID string }
					Caption *string
					Number  int
				}
			}
		}
	}
	require.NoError(t, tc.client.Post(`query { viewer { image(id: "`+b.Id+`") { albums { album { id } caption number } } } }`, &imageAlbums))
	require.Len(t, imageAlbums.Viewer.Image.Albums, 1)
	require.Equal(t, albumId, imageAlbums.Viewer.Image.Albums[0].Album.ID)
	require.Equal(t, "second", *imageAlbums.Viewer.Image.Albums[0].Caption)

	var removed struct{ RemoveImagesFromAlbum struct{ Removed int } }
	require.NoError(t, tc.client.Post(`mutation { removeImagesFromAlbum(input: {albumId: "`+albumId+`", imageIds: ["`+a.Id+`", "`+othersImage.Id+`"]}) { removed } }`, &removed))
	require.Equal(t, 1, removed.RemoveImagesFromAlbum.Removed)
	kept, err := tc.imageRepo.GetImageById(a.Id)
	require.NoError(t, err)
	require.NotNil(t, kept)
	album, err := getAlbum(tc, albumId)
	require.NoError(t, err)
	require.Equal(t, 1, album.ImageCount)
}

func tImageAlbumsHidesAlbumsViewerCannotManage(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	img := createAlbumImage(t, tc, owner.Id, sd.Id, "", "")
	mine, err := tc.imageRepo.CreateAlbum("mine", owner.Id)
	require.NoError(t, err)
	other := tc.forceAuthenticate()
	theirs, err := tc.imageRepo.CreateAlbum("theirs", other.Id)
	require.NoError(t, err)
	for _, albumId := range []string{mine.Id, theirs.Id} {
		_, err = tc.imageRepo.AddImagesToAlbum(albumId, imageEntries(img.Id), owner.Id)
		require.NoError(t, err)
	}
	tc.setAuthenticatedUser(owner)
	var resp struct {
		Viewer struct {
			Image struct {
				Albums []struct{ Album struct{ ID string } }
			}
		}
	}
	require.NoError(t, tc.client.Post(`query { viewer { image(id: "`+img.Id+`") { albums { album { id } } } } }`, &resp))
	require.Len(t, resp.Viewer.Image.Albums, 1)
	require.Equal(t, mine.Id, resp.Viewer.Image.Albums[0].Album.ID)
}

func tMalformedCreatorIdIsRejected(t *testing.T, tc *TestContext) {
	tc.forceAuthenticate()
	for _, id := range []string{"x", ""} {
		_, err := listAlbums(tc, client.Var("createdBy", id))
		require.ErrorContains(t, err, "unauthorized", id)
		var out map[string]any
		err = tc.client.Post(`query($id: ID!) { viewer { images(filters: {createdBy: $id}) { edges { cursor } } } }`, &out, client.Var("id", id))
		require.Error(t, err, id)
		require.NotContains(t, err.Error(), "panic", id)
	}
}

func tAlbumMutationsAreRateLimited(t *testing.T, tc *TestContext) {
	tc.forceAuthenticate()
	// The first call of each user is always allowed; with no burst, nothing after.
	tc.resolver.AlbumCreateLimiter = ratelimit.NewRateLimiter(0, 0)
	tc.resolver.AlbumEditLimiter = ratelimit.NewRateLimiter(0, 0)
	defer func() {
		tc.resolver.AlbumCreateLimiter = nil
		tc.resolver.AlbumEditLimiter = nil
	}()
	var created struct{ CreateAlbum managedAlbum }
	require.NoError(t, tc.client.Post(`mutation { createAlbum(input: {title: "one"}) { id } }`, &created))
	var out map[string]any
	require.ErrorContains(t, tc.client.Post(`mutation { createAlbum(input: {title: "two"}) { id } }`, &out), "rate limited")
	id := created.CreateAlbum.ID
	require.NoError(t, tc.client.Post(`mutation { updateAlbum(input: {id: "`+id+`", title: "renamed"}) { id } }`, &out))
	require.ErrorContains(t, tc.client.Post(`mutation { deleteAlbum(input: {id: "`+id+`"}) { id } }`, &out), "rate limited")
	require.ErrorContains(t, tc.client.Post(`mutation { removeImagesFromAlbum(input: {albumId: "`+id+`", imageIds: ["`+id+`"]}) { removed } }`, &out), "rate limited")
	// Reading is not limited.
	album, err := getAlbum(tc, id)
	require.NoError(t, err)
	require.Equal(t, "renamed", album.Title)
}

func TestAlbumManagementResolvers(t *testing.T) {
	tc := newTestContext(t)
	tc.runTestCases(
		tAlbumsListsOwnAlbumsWithCounts,
		tSiteOwnerManagesButCannotEditOthersAlbums,
		tOthersCannotManageAlbums,
		tCreatorEditsAlbumImages,
		tImageAlbumsHidesAlbumsViewerCannotManage,
		tMalformedCreatorIdIsRejected,
		tAlbumMutationsAreRateLimited,
	)
}

func sprintf(format string, args ...any) string { return fmt.Sprintf(format, args...) }

func imageEntries(ids ...string) []domainmodels.AlbumImageEntry {
	entries := make([]domainmodels.AlbumImageEntry, len(ids))
	for i, id := range ids {
		entries[i] = domainmodels.AlbumImageEntry{ImageId: id}
	}
	return entries
}

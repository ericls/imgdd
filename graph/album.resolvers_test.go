package graph_test

import (
	"testing"
	"time"

	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/image"

	"github.com/99designs/gqlgen/client"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type publicAlbumResp struct {
	PublicAlbum *struct {
		ID         string
		Title      string
		Truncated  bool
		ImageCount int
		Images     []struct {
			Caption *string
			AddedAt string
			Number  int
			Image   struct {
				ID            string
				URL           string
				ViewerIsOwner bool
			}
		}
	}
}

func queryPublicAlbum(tc *TestContext, id string) (*publicAlbumResp, error) {
	var resp publicAlbumResp
	err := tc.client.Post(`
	query publicAlbum($id: ID!) {
		publicAlbum(id: $id) {
			id
			title
			truncated
			imageCount
			images {
				caption
				addedAt
				number
				image { id url viewerIsOwner }
			}
		}
	}`, &resp, client.Var("id", id))
	return &resp, err
}

func createAlbumImage(t *testing.T, tc *TestContext, ownerId string, storageDefId string, albumId string, caption string) *domainmodels.Image {
	t.Helper()
	identifier := uuid.New().String()
	img := domainmodels.Image{
		CreatedById:     ownerId,
		MIMEType:        "image/png",
		Name:            identifier + ".png",
		Identifier:      identifier,
		NominalByteSize: 100,
		NominalWidth:    100,
		NominalHeight:   100,
	}
	var si *domainmodels.StoredImage
	var err error
	if albumId != "" {
		si, err = tc.imageRepo.CreateAndSaveUploadedImageInAlbum(&img, "image/png", []byte(""), storageDefId, mockSaveFunc, albumId, caption, "")
	} else {
		si, err = tc.imageRepo.CreateAndSaveUploadedImage(&img, "image/png", []byte(""), storageDefId, mockSaveFunc)
	}
	require.NoError(t, err)
	// added_at has microsecond resolution; keep insertion order unambiguous.
	time.Sleep(2 * time.Millisecond)
	return si.Image
}

func tPublicAlbumIsReadableByLinkHolders(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("Fix login layout", owner.Id)
	require.NoError(t, err)
	first := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "before fix")
	expired := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "expired")
	deleted := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "deleted")
	second := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	createAlbumImage(t, tc, owner.Id, sd.Id, "", "not in album")

	past := time.Now().Add(-time.Minute)
	_, err = tc.imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
	require.NoError(t, err)
	require.NoError(t, tc.imageRepo.DeleteImageById(deleted.Id))

	// Anonymous visitors can read the album.
	tc.clearAuthenticationInfo()
	resp, err := queryPublicAlbum(tc, album.Identifier)
	require.NoError(t, err)
	got := resp.PublicAlbum
	require.NotNil(t, got)
	require.Equal(t, album.Identifier, got.ID)
	require.Equal(t, "Fix login layout", got.Title)
	require.False(t, got.Truncated)
	require.Equal(t, 2, got.ImageCount)
	require.Len(t, got.Images, 2)
	require.Equal(t, first.Id, got.Images[0].Image.ID)
	require.Equal(t, "before fix", *got.Images[0].Caption)
	require.NotEmpty(t, got.Images[0].Image.URL)
	require.False(t, got.Images[0].Image.ViewerIsOwner)
	require.Equal(t, second.Id, got.Images[1].Image.ID)
	require.Nil(t, got.Images[1].Caption)

	// The owner sees the same album, marked as theirs.
	tc.setAuthenticatedUser(owner)
	resp, err = queryPublicAlbum(tc, album.Identifier)
	require.NoError(t, err)
	require.True(t, resp.PublicAlbum.Images[0].Image.ViewerIsOwner)
}

func tPublicAlbumDoesNotExposeOwner(t *testing.T, tc *TestContext) {
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("private owner", owner.Id)
	require.NoError(t, err)
	for _, field := range []string{"createdBy { id }", "createdById", "owner { id }"} {
		var resp publicAlbumResp
		err := tc.client.Post(`
		query publicAlbum($id: ID!) {
			publicAlbum(id: $id) {
				id
				`+field+`
			}
		}`, &resp, client.Var("id", album.Identifier))
		require.Error(t, err, field)
	}
}

func tPublicAlbumNotFound(t *testing.T, tc *TestContext) {
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("album", owner.Id)
	require.NoError(t, err)

	// The internal id is not a valid handle.
	for _, id := range []string{"", "does-not-exist", album.Id} {
		resp, err := queryPublicAlbum(tc, id)
		require.NoError(t, err, id)
		require.Nil(t, resp.PublicAlbum, id)
	}
}

func tPublicAlbumKeepsNewestImagesWhenTruncated(t *testing.T, tc *TestContext) {
	tc.resolver.PublicAlbumMaxImages = 2
	defer func() { tc.resolver.PublicAlbumMaxImages = 0 }()

	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("long run", owner.Id)
	require.NoError(t, err)
	createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "oldest")
	middle := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "middle")
	newest := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "newest")

	resp, err := queryPublicAlbum(tc, album.Identifier)
	require.NoError(t, err)
	got := resp.PublicAlbum
	require.NotNil(t, got)
	require.True(t, got.Truncated)
	require.Equal(t, 3, got.ImageCount)
	require.Len(t, got.Images, 2)
	require.Equal(t, middle.Id, got.Images[0].Image.ID)
	require.Equal(t, newest.Id, got.Images[1].Image.ID)
	// Numbers are places in the whole album, not in the list.
	require.Equal(t, 2, got.Images[0].Number)
	require.Equal(t, 3, got.Images[1].Number)
}

// Numbers never change, so a removed image leaves a gap.
func tPublicAlbumNumbersKeepGaps(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("gaps", owner.Id)
	require.NoError(t, err)
	first := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	removed := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	last := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	_, err = tc.imageRepo.RemoveImagesFromAlbum(album.Id, []string{removed.Id})
	require.NoError(t, err)

	resp, err := queryPublicAlbum(tc, album.Identifier)
	require.NoError(t, err)
	got := resp.PublicAlbum
	require.Equal(t, 2, got.ImageCount)
	require.False(t, got.Truncated)
	require.Len(t, got.Images, 2)
	require.Equal(t, first.Id, got.Images[0].Image.ID)
	require.Equal(t, 1, got.Images[0].Number)
	require.Equal(t, last.Id, got.Images[1].Image.ID)
	require.Equal(t, 3, got.Images[1].Number)
}

func tPublicAlbumShowsEachAlbumsOwnCaption(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	run, err := tc.imageRepo.CreateAlbum("run", owner.Id)
	require.NoError(t, err)
	showcase, err := tc.imageRepo.CreateAlbum("showcase", owner.Id)
	require.NoError(t, err)
	earlier := createAlbumImage(t, tc, owner.Id, sd.Id, showcase.Id, "already here")
	shot := createAlbumImage(t, tc, owner.Id, sd.Id, run.Id, "step 3: button still wraps")
	time.Sleep(2 * time.Millisecond)
	_, err = tc.imageRepo.AddImagesToAlbum(showcase.Id, []domainmodels.AlbumImageEntry{{ImageId: shot.Id, Caption: "wrapping bug"}}, owner.Id)
	require.NoError(t, err)

	tc.clearAuthenticationInfo()
	resp, err := queryPublicAlbum(tc, showcase.Identifier)
	require.NoError(t, err)
	got := resp.PublicAlbum
	require.NotNil(t, got)
	require.Len(t, got.Images, 2)
	require.Equal(t, earlier.Id, got.Images[0].Image.ID)
	// Ordered by when the image joined this album, with this album's caption.
	require.Equal(t, shot.Id, got.Images[1].Image.ID)
	require.Equal(t, "wrapping bug", *got.Images[1].Caption)
	first, err := time.Parse(time.RFC3339Nano, got.Images[0].AddedAt)
	require.NoError(t, err)
	second, err := time.Parse(time.RFC3339Nano, got.Images[1].AddedAt)
	require.NoError(t, err)
	require.True(t, second.After(first))

	resp, err = queryPublicAlbum(tc, run.Identifier)
	require.NoError(t, err)
	require.Len(t, resp.PublicAlbum.Images, 1)
	require.Equal(t, "step 3: button still wraps", *resp.PublicAlbum.Images[0].Caption)
}

type publicAlbumAfterResp struct {
	PublicAlbum *struct {
		ID          string
		ImagesAfter struct {
			Truncated bool
			Images    []struct {
				Caption *string
				Number  int
				Image   struct {
					ID  string
					URL string
				}
			}
		}
	}
}

func queryPublicAlbumAfter(tc *TestContext, id string, number int) (*publicAlbumAfterResp, error) {
	var resp publicAlbumAfterResp
	err := tc.client.Post(`
	query publicAlbumAfter($id: ID!, $number: Int!) {
		publicAlbum(id: $id) {
			id
			imagesAfter(number: $number) {
				truncated
				images {
					caption
					number
					image { id url }
				}
			}
		}
	}`, &resp, client.Var("id", id), client.Var("number", number))
	return &resp, err
}

// countingImageRepo counts full album listings.
type countingImageRepo struct {
	image.ImageRepo
	listings int
}

func (r *countingImageRepo) ListAlbumImages(albumId string, limit int) ([]*domainmodels.AlbumImage, int, error) {
	r.listings++
	return r.ImageRepo.ListAlbumImages(albumId, limit)
}

// A page polls imagesAfter with the number of the last image it shows and
// gets only what was added since.
func tPublicAlbumImagesAfter(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("polled", owner.Id)
	require.NoError(t, err)
	first := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "first")
	removed := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "")
	_, err = tc.imageRepo.RemoveImagesFromAlbum(album.Id, []string{removed.Id})
	require.NoError(t, err)

	counting := &countingImageRepo{ImageRepo: tc.resolver.ImageRepo}
	tc.resolver.ImageRepo = counting
	defer func() { tc.resolver.ImageRepo = counting.ImageRepo }()

	tc.clearAuthenticationInfo()
	resp, err := queryPublicAlbumAfter(tc, album.Identifier, 1)
	require.NoError(t, err)
	require.Equal(t, album.Identifier, resp.PublicAlbum.ID)
	require.Empty(t, resp.PublicAlbum.ImagesAfter.Images)
	require.False(t, resp.PublicAlbum.ImagesAfter.Truncated)
	// A poll does not list or count the whole album.
	require.Zero(t, counting.listings)

	second := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "second")
	third := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "third")
	resp, err = queryPublicAlbumAfter(tc, album.Identifier, 1)
	require.NoError(t, err)
	got := resp.PublicAlbum.ImagesAfter
	require.False(t, got.Truncated)
	require.Len(t, got.Images, 2)
	require.Equal(t, second.Id, got.Images[0].Image.ID)
	require.Equal(t, 3, got.Images[0].Number)
	require.Equal(t, "second", *got.Images[0].Caption)
	require.NotEmpty(t, got.Images[0].Image.URL)
	require.Equal(t, third.Id, got.Images[1].Image.ID)
	require.Equal(t, 4, got.Images[1].Number)
	require.Zero(t, counting.listings)

	// More new images than the page can list: it should load the album again.
	tc.resolver.PublicAlbumMaxImages = 1
	defer func() { tc.resolver.PublicAlbumMaxImages = 0 }()
	resp, err = queryPublicAlbumAfter(tc, album.Identifier, 0)
	require.NoError(t, err)
	got = resp.PublicAlbum.ImagesAfter
	require.True(t, got.Truncated)
	require.Len(t, got.Images, 1)
	require.Equal(t, first.Id, got.Images[0].Image.ID)

	// The full query still lists the album.
	full, err := queryPublicAlbum(tc, album.Identifier)
	require.NoError(t, err)
	require.Equal(t, 3, full.PublicAlbum.ImageCount)
	require.Equal(t, 1, counting.listings)
}

func TestAlbumResolvers(t *testing.T) {
	tc := newTestContext(t)
	tc.runTestCases(
		tPublicAlbumIsReadableByLinkHolders,
		tPublicAlbumDoesNotExposeOwner,
		tPublicAlbumNotFound,
		tPublicAlbumKeepsNewestImagesWhenTruncated,
		tPublicAlbumNumbersKeepGaps,
		tPublicAlbumShowsEachAlbumsOwnCaption,
		tPublicAlbumImagesAfter,
		tPublicAlbumShowsBeforeAndAfter,
	)
}

func tPublicAlbumShowsBeforeAndAfter(t *testing.T, tc *TestContext) {
	sd := createStorageDefinition(t, tc)
	owner := tc.forceAuthenticate()
	album, err := tc.imageRepo.CreateAlbum("before and after", owner.Id)
	require.NoError(t, err)
	before := createAlbumImage(t, tc, owner.Id, sd.Id, album.Id, "before")
	identifier := uuid.New().String()
	after, err := tc.imageRepo.CreateAndSaveUploadedImageInAlbum(&domainmodels.Image{
		CreatedById: owner.Id, MIMEType: "image/png", Name: identifier + ".png", Identifier: identifier,
	}, "image/png", []byte(""), sd.Id, mockSaveFunc, album.Id, "after", before.Id)
	require.NoError(t, err)

	type resp struct {
		PublicAlbum *struct {
			Images []struct {
				Number       int
				BeforeNumber *int
				Image        struct{ ID string }
			}
			ImagesAfter struct {
				Images []struct {
					Number       int
					BeforeNumber *int
				}
			}
		}
	}
	query := func() resp {
		t.Helper()
		var r resp
		require.NoError(t, tc.client.Post(`
		query publicAlbum($id: ID!) {
			publicAlbum(id: $id) {
				images { number beforeNumber image { id } }
				imagesAfter(number: 1) { images { number beforeNumber } }
			}
		}`, &r, client.Var("id", album.Identifier)))
		require.NotNil(t, r.PublicAlbum)
		return r
	}

	tc.clearAuthenticationInfo()
	r := query()
	require.Len(t, r.PublicAlbum.Images, 2)
	require.Nil(t, r.PublicAlbum.Images[0].BeforeNumber)
	require.Equal(t, after.Image.Id, r.PublicAlbum.Images[1].Image.ID)
	require.Equal(t, 1, *r.PublicAlbum.Images[1].BeforeNumber)
	require.Len(t, r.PublicAlbum.ImagesAfter.Images, 1)
	require.Equal(t, 1, *r.PublicAlbum.ImagesAfter.Images[0].BeforeNumber)

	// The link does not keep the before image from being deleted, and the
	// album stops showing it once it is.
	tc.setAuthenticatedUser(owner)
	var deleted struct{ DeleteImage *struct{ ID string } }
	require.NoError(t, tc.client.Post(`
	mutation del($id: ID!) { deleteImage(input: {id: $id}) { id } }`, &deleted, client.Var("id", before.Id)))
	require.NotNil(t, deleted.DeleteImage)
	r = query()
	require.Len(t, r.PublicAlbum.Images, 1)
	require.Nil(t, r.PublicAlbum.Images[0].BeforeNumber)
}

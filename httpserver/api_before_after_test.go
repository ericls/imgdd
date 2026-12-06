package httpserver_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericls/imgdd/db"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/httpserver"
	"github.com/ericls/imgdd/identity"
	imgddimage "github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/test_support"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAPICreateImagesParent(t *testing.T) {
	dbConf := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConf)
	conn := db.GetConnection(dbConf)
	identityRepo := identity.NewDBIdentityRepo(conn)
	imageRepo := imgddimage.NewDBImageRepo(conn)
	storageDefRepo := storage.NewInMemoryStorageDefRepo()
	_, err := storageDefRepo.CreateStorageDefinition("fs", `{"mediaRoot": "`+t.TempDir()+`"}`, "parenttest", true, 0)
	require.NoError(t, err)
	conf := &httpserver.HttpServerConfigDef{AllowUpload: true, ImageMaxUploadBytes: 1 << 20, DefaultURLFormat: "canonical"}
	img := pngBytes(t, 5, 5)

	owner, err := identityRepo.CreateUserWithOrganization("parent@home.arpa", "parent", "pw")
	require.NoError(t, err)
	_, secret, err := identityRepo.CreateAPIKey(owner.Id, "full")
	require.NoError(t, err)
	uploadKey, uploadSecret, err := identityRepo.CreateAPIKeyWithOptions(owner.Id, "agent", dm.APIKeyOptions{Scope: dm.APIKeyScopeUpload})
	require.NoError(t, err)

	serve := func(req *http.Request, secret string) *httptest.ResponseRecorder {
		t.Helper()
		if secret != "" {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		res := httptest.NewRecorder()
		limiter := ratelimit.NewRateLimiter(100, 100)
		httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter, limiter).ServeHTTP(res, req)
		return res
	}
	upload := func(secret string, fields [][2]string, count int) *httptest.ResponseRecorder {
		t.Helper()
		files := make([]apiTestFile, count)
		for i := range files {
			files[i] = apiTestFile{"image", "shot.png", img}
		}
		return serve(newCreateImagesRequestWithFields(t, fields, files...), secret)
	}
	uploadedId := func(res *httptest.ResponseRecorder) string {
		t.Helper()
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		return decodeCreateImages(t, res).Results[0].Image.ID
	}
	errorCode := func(res *httptest.ResponseRecorder) string {
		t.Helper()
		out := decodeCreateImages(t, res)
		require.NotNil(t, out.Error, res.Body.String())
		return out.Error.Code
	}
	beforeNumbers := func(album *dm.Album) map[int]int {
		t.Helper()
		images, _, err := imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		result := map[int]int{}
		for _, img := range images {
			result[img.Number] = img.BeforeNumber
		}
		return result
	}

	album, err := imageRepo.CreateAlbum("fix", owner.Id)
	require.NoError(t, err)
	before := uploadedId(upload(secret, [][2]string{{"album", album.Identifier}, {"caption", "before"}}, 1))

	t.Run("an upload links to its before image", func(t *testing.T) {
		res := upload(secret, [][2]string{{"album", album.Identifier}, {"caption", "after"}, {"parent", before}}, 1)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		uploaded := decodeCreateImages(t, res).Results[0].Image
		require.Equal(t, before, *uploaded.Parent)
		// One parent for every image, given in any case.
		res = upload(secret, [][2]string{{"album", album.Identifier}, {"parent", strings.ToUpper(before)}}, 2)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		for _, result := range decodeCreateImages(t, res).Results {
			require.Equal(t, before, *result.Image.Parent)
		}
		require.Equal(t, map[int]int{1: 0, 2: 1, 3: 1, 4: 1}, beforeNumbers(album))
		// Without parent, nothing is linked.
		res = upload(secret, [][2]string{{"album", album.Identifier}}, 1)
		require.Nil(t, decodeCreateImages(t, res).Results[0].Image.Parent)
	})

	t.Run("a raw body takes parent from the query string", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/createImages?album="+album.Identifier+"&parent="+before, bytes.NewReader(img))
		req.Header.Set("Content-Type", "image/png")
		res := serve(req, secret)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.Equal(t, before, *decodeCreateImages(t, res).Results[0].Image.Parent)
	})

	t.Run("upload-only keys link within their own albums", func(t *testing.T) {
		own, err := imageRepo.CreateAlbumWithAPIKey("agent run", owner.Id, uploadKey.Id)
		require.NoError(t, err)
		first := uploadedId(upload(uploadSecret, [][2]string{{"album", own.Identifier}}, 1))
		uploadedId(upload(uploadSecret, [][2]string{{"album", own.Identifier}, {"parent", first}}, 1))
		require.Equal(t, map[int]int{1: 0, 2: 1}, beforeNumbers(own))
		// An image of the owner's other album is not in this one.
		res := upload(uploadSecret, [][2]string{{"album", own.Identifier}, {"parent", before}}, 1)
		require.Equal(t, http.StatusNotFound, res.Code)
		require.Equal(t, "parent_not_found", errorCode(res))
	})

	t.Run("invalid parents are refused before anything is stored", func(t *testing.T) {
		other, err := imageRepo.CreateAlbum("other", owner.Id)
		require.NoError(t, err)
		outside := uploadedId(upload(secret, [][2]string{{"album", other.Identifier}}, 1))
		count, err := imageRepo.CountImages(&imgddimage.ListImagesFilters{})
		require.NoError(t, err)

		for name, tc := range map[string]struct {
			fields [][2]string
			files  int
			status int
			code   string
		}{
			"no album":           {[][2]string{{"parent", before}}, 1, http.StatusBadRequest, "invalid_parent"},
			"empty":              {[][2]string{{"album", album.Identifier}, {"parent", " "}}, 1, http.StatusBadRequest, "invalid_parent"},
			"too many":           {[][2]string{{"album", album.Identifier}, {"parent", before}, {"parent", before}}, 1, http.StatusBadRequest, "invalid_parent"},
			"too few":            {[][2]string{{"album", album.Identifier}, {"parent", before}, {"parent", before}}, 3, http.StatusBadRequest, "invalid_parent"},
			"in another album":   {[][2]string{{"album", album.Identifier}, {"parent", outside}}, 1, http.StatusNotFound, "parent_not_found"},
			"unknown":            {[][2]string{{"album", album.Identifier}, {"parent", uuid.New().String()}}, 1, http.StatusNotFound, "parent_not_found"},
			"not an id":          {[][2]string{{"album", album.Identifier}, {"parent", "step-1"}}, 1, http.StatusNotFound, "parent_not_found"},
			"one of two unknown": {[][2]string{{"album", album.Identifier}, {"parent", before}, {"parent", outside}}, 2, http.StatusNotFound, "parent_not_found"},
		} {
			res := upload(secret, tc.fields, tc.files)
			require.Equal(t, tc.status, res.Code, name)
			require.Equal(t, tc.code, errorCode(res), name)
		}
		// Anonymous callers have no albums, so no parents either.
		res := upload("", [][2]string{{"album", album.Identifier}, {"parent", before}}, 1)
		require.Equal(t, http.StatusNotFound, res.Code)
		require.Equal(t, "album_not_found", errorCode(res))

		after, err := imageRepo.CountImages(&imgddimage.ListImagesFilters{})
		require.NoError(t, err)
		require.Equal(t, count, after)
	})
}

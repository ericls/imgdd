package httpserver_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/httpserver"
	"github.com/ericls/imgdd/identity"
	imgddimage "github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/test_support"
	"github.com/stretchr/testify/require"
)

func TestAPICreateImagesRawBody(t *testing.T) {
	dbConf := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConf)
	conn := db.GetConnection(dbConf)
	identityRepo := identity.NewDBIdentityRepo(conn)
	imageRepo := imgddimage.NewDBImageRepo(conn)
	storageDefRepo := storage.NewInMemoryStorageDefRepo()
	_, err := storageDefRepo.CreateStorageDefinition("fs", `{"mediaRoot": "`+t.TempDir()+`"}`, "rawtest", true, 0)
	require.NoError(t, err)
	conf := &httpserver.HttpServerConfigDef{AllowUpload: true, ImageMaxUploadBytes: 1 << 20, DefaultURLFormat: "canonical"}
	img := pngBytes(t, 6, 4)

	owner, err := identityRepo.CreateUserWithOrganization("raw@home.arpa", "raw", "pw")
	require.NoError(t, err)
	_, secret, err := identityRepo.CreateAPIKey(owner.Id, "raw")
	require.NoError(t, err)

	upload := func(secret string, contentType string, query url.Values, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		target := "/api/v1/createImages"
		if len(query) > 0 {
			target += "?" + query.Encode()
		}
		req := httptest.NewRequest(http.MethodPost, target, bytes.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if secret != "" {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		res := httptest.NewRecorder()
		limiter := ratelimit.NewRateLimiter(100, 100)
		httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter, limiter).ServeHTTP(res, req)
		return res
	}
	errorCode := func(res *httptest.ResponseRecorder) string {
		t.Helper()
		out := decodeCreateImages(t, res)
		if out.Error != nil {
			return out.Error.Code
		}
		require.Len(t, out.Results, 1)
		require.NotNil(t, out.Results[0].Error, res.Body.String())
		return out.Results[0].Error.Code
	}

	t.Run("anonymous upload of a raw body", func(t *testing.T) {
		res := upload("", "image/png", nil, img)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		out := decodeCreateImages(t, res)
		require.Len(t, out.Results, 1)
		uploaded := out.Results[0].Image
		require.Equal(t, "image.png", uploaded.Filename)
		require.Equal(t, "image/png", uploaded.MIMEType)
		require.Equal(t, 6, uploaded.Width)
		require.Equal(t, 4, uploaded.Height)
		require.Nil(t, uploaded.AlbumURL)
	})

	t.Run("filenames", func(t *testing.T) {
		for given, want := range map[string]string{
			"step-3":             "step-3.png",
			"shot.png":           "shot.png",
			"SHOT.PNG":           "SHOT.PNG",
			"../../etc/x.png":    "x.png",
			"  spaced name.png ": "spaced name.png",
			"/":                  "image.png",
			// No dot, so no extension, even though it names one.
			"png": "png.png",
			"jpg": "jpg.png",
		} {
			res := upload("", "image/png; charset=binary", url.Values{"filename": {given}}, img)
			require.Equal(t, http.StatusOK, res.Code, res.Body.String())
			require.Equal(t, want, decodeCreateImages(t, res).Results[0].Image.Filename, given)
		}
		res := upload("", "image/png", url.Values{"filename": {"shot.jpg"}}, img)
		require.Equal(t, http.StatusBadRequest, res.Code)
		require.Equal(t, "mime_type_mismatch", errorCode(res))
		res = upload("", "image/png", url.Values{"filename": {"a", "b"}}, img)
		require.Equal(t, http.StatusBadRequest, res.Code)
		require.Equal(t, "invalid_request", errorCode(res))
		// Names the database cannot store, or that display misleadingly,
		// fail before anything is stored.
		for _, bad := range []string{"a\x00b.png", "\xff.png", "two\nlines.png", "gnp\u202e.exe.png", strings.Repeat("x", 252) + ".png"} {
			res = upload("", "image/png", url.Values{"filename": {bad}}, img)
			require.Equal(t, http.StatusBadRequest, res.Code, bad)
			require.Equal(t, "invalid_filename", errorCode(res), bad)
		}
	})

	t.Run("the Content-Type must match the content", func(t *testing.T) {
		res := upload("", "image/jpeg", nil, img)
		require.Equal(t, http.StatusBadRequest, res.Code)
		require.Equal(t, "mime_type_mismatch", errorCode(res))
		// image/jpg is read as image/jpeg.
		res = upload("", "image/jpg", nil, img)
		require.Equal(t, "mime_type_mismatch", errorCode(res))
	})

	t.Run("album, caption and expiry from the query string", func(t *testing.T) {
		album, err := imageRepo.CreateAlbum("piped", owner.Id)
		require.NoError(t, err)
		before := time.Now()
		res := upload(secret, "image/png", url.Values{
			"album":      {album.Identifier},
			"caption":    {"étape 2: ça marche"},
			"expires_in": {"600"},
			"filename":   {"step-2"},
		}, img)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		uploaded := decodeCreateImages(t, res).Results[0].Image
		require.Equal(t, "step-2.png", uploaded.Filename)
		require.NotNil(t, uploaded.AlbumURL)
		require.Equal(t, "étape 2: ça marche", *uploaded.Caption)
		require.WithinDuration(t, before.Add(10*time.Minute), *uploaded.ExpiresAt, 5*time.Second)
		images, _, err := imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)
		require.Equal(t, uploaded.ID, images[0].Image.Id)

		// The usual checks apply to query fields.
		res = upload(secret, "image/png", url.Values{"album": {album.Identifier}, "caption": {"a", "b"}}, img)
		require.Equal(t, "invalid_caption", errorCode(res))
		res = upload("", "image/png", url.Values{"album": {album.Identifier}}, img)
		require.Equal(t, http.StatusNotFound, res.Code)
		require.Equal(t, "album_not_found", errorCode(res))
		res = upload(secret, "image/png", url.Values{"expires_in": {"1"}}, img)
		require.Equal(t, "invalid_expires_in", errorCode(res))
		for _, bad := range []string{"nul\x00", "\xff"} {
			res = upload(secret, "image/png", url.Values{"album": {album.Identifier}, "caption": {bad}}, img)
			require.Equal(t, http.StatusBadRequest, res.Code, bad)
			require.Equal(t, "invalid_caption", errorCode(res), bad)
		}
		images, _, err = imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)

		// A query string that does not parse is refused, not partly read:
		// dropping the bad pair would put the image outside its album.
		for _, rawQuery := range []string{"album=" + album.Identifier + ";caption=x", "album=" + album.Identifier + "%zz", "caption=50% done&album=" + album.Identifier} {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/createImages", bytes.NewReader(img))
			req.URL.RawQuery = rawQuery
			req.Header.Set("Content-Type", "image/png")
			req.Header.Set("Authorization", "Bearer "+secret)
			rec := httptest.NewRecorder()
			limiter := ratelimit.NewRateLimiter(100, 100)
			httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter, limiter).ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, rawQuery)
			require.Equal(t, "invalid_request", errorCode(rec), rawQuery)
		}
	})

	t.Run("bad requests", func(t *testing.T) {
		// A misspelled field must not drop the image outside its album.
		res := upload(secret, "image/png", url.Values{"albm": {"x"}}, img)
		require.Equal(t, http.StatusBadRequest, res.Code)
		require.Equal(t, "invalid_request", errorCode(res))

		res = upload("", "image/png", nil, nil)
		require.Equal(t, http.StatusBadRequest, res.Code)
		require.Equal(t, "no_images", errorCode(res))

		res = upload("", "image/png", nil, make([]byte, conf.ImageMaxUploadBytes+1))
		require.Equal(t, http.StatusRequestEntityTooLarge, res.Code)
		require.Equal(t, "request_too_large", errorCode(res))

		// curl --data-binary sends this type unless told otherwise.
		for _, contentType := range []string{"application/x-www-form-urlencoded", "application/octet-stream", ""} {
			res = upload("", contentType, nil, img)
			require.Equal(t, http.StatusBadRequest, res.Code, contentType)
			require.Equal(t, "invalid_request", errorCode(res), contentType)
		}

		// Multipart requests still take fields from the body only.
		req := newCreateImagesRequest(t, apiTestFile{"image", "a.png", img})
		req.URL.RawQuery = "filename=b.png"
		rec := httptest.NewRecorder()
		limiter := ratelimit.NewRateLimiter(100, 100)
		httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter, limiter).ServeHTTP(rec, req)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		require.Equal(t, "invalid_request", errorCode(rec))
	})
}

package httpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ericls/imgdd/db"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/httpserver"
	"github.com/ericls/imgdd/identity"
	imgddimage "github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/test_support"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyScopeAndExpiry(t *testing.T) {
	dbConf := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConf)
	conn := db.GetConnection(dbConf)
	identityRepo := identity.NewDBIdentityRepo(conn)
	imageRepo := imgddimage.NewDBImageRepo(conn)
	storageDefRepo := storage.NewInMemoryStorageDefRepo()
	_, err := storageDefRepo.CreateStorageDefinition("fs", `{"mediaRoot": "`+t.TempDir()+`"}`, "scopetest", true, 0)
	require.NoError(t, err)
	conf := &httpserver.HttpServerConfigDef{AllowUpload: true, ImageMaxUploadBytes: 1 << 20, DefaultURLFormat: "canonical"}
	img := pngBytes(t, 4, 3)

	owner, err := identityRepo.CreateUserWithOrganization("scope@home.arpa", "scope", "pw")
	require.NoError(t, err)
	hour := 3600
	uploadKey, uploadSecret, err := identityRepo.CreateAPIKeyWithOptions(owner.Id, "agent", dm.APIKeyOptions{
		Scope:                 dm.APIKeyScopeUpload,
		ImageExpiresInSeconds: &hour,
	})
	require.NoError(t, err)
	_, otherUploadSecret, err := identityRepo.CreateAPIKeyWithOptions(owner.Id, "other agent", dm.APIKeyOptions{Scope: dm.APIKeyScopeUpload})
	require.NoError(t, err)
	_, fullSecret, err := identityRepo.CreateAPIKey(owner.Id, "full")
	require.NoError(t, err)
	limiter := func() *ratelimit.RateLimiter { return ratelimit.NewRateLimiter(100, 100) }

	createImagesWith := func(keyLimiter *ratelimit.RateLimiter, secret string, fields [][2]string, files ...apiTestFile) *httptest.ResponseRecorder {
		t.Helper()
		if len(files) == 0 {
			files = []apiTestFile{{"image", "a.png", img}}
		}
		req := newCreateImagesRequestWithFields(t, fields, files...)
		if secret != "" {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		res := httptest.NewRecorder()
		httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter(), keyLimiter).ServeHTTP(res, req)
		return res
	}
	createImages := func(secret string, fields [][2]string) *httptest.ResponseRecorder {
		t.Helper()
		return createImagesWith(limiter(), secret, fields)
	}
	jsonCall := func(handler http.Handler, secret string, body string) (int, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/x", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+secret)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		var out struct {
			Album *struct{ ID string }
			Error *struct{ Code, Message string }
		}
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out), res.Body.String())
		if out.Error != nil {
			return res.Code, out.Error.Code
		}
		if out.Album != nil {
			// Successful album calls give the album's id instead.
			return res.Code, out.Album.ID
		}
		return res.Code, ""
	}
	createAlbum := httpserver.MakeAPICreateAlbumHandler(conf, identityRepo, imageRepo, limiter())
	addImages := httpserver.MakeAPIAddImagesToAlbumHandler(conf, identityRepo, imageRepo, limiter())
	removeImages := httpserver.MakeAPIRemoveImagesFromAlbumHandler(conf, identityRepo, imageRepo, limiter())
	listAlbums := httpserver.MakeAPIListAlbumsHandler(conf, identityRepo, imageRepo, limiter())

	t.Run("upload-only keys upload and create albums", func(t *testing.T) {
		code, runIdentifier := jsonCall(createAlbum, uploadSecret, `{"title":"run"}`)
		require.Equal(t, http.StatusOK, code, runIdentifier)
		run, err := imageRepo.GetAlbumByIdentifier(runIdentifier)
		require.NoError(t, err)
		require.Equal(t, uploadKey.Id, run.CreatedByAPIKeyId)

		before := time.Now()
		res := createImages(uploadSecret, [][2]string{{"album", runIdentifier}, {"caption", "shot"}})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		uploaded := decodeCreateImages(t, res).Results[0].Image
		require.NotNil(t, uploaded.AlbumURL)
		// The key's default image lifetime applies.
		require.NotNil(t, uploaded.ExpiresAt)
		require.WithinDuration(t, before.Add(time.Hour), *uploaded.ExpiresAt, 5*time.Second)

		// A shorter expires_in is allowed; a longer one is not, so a leaked
		// key cannot keep images around.
		res = createImages(uploadSecret, [][2]string{{"expires_in", "120"}})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.WithinDuration(t, time.Now().Add(2*time.Minute), *decodeCreateImages(t, res).Results[0].Image.ExpiresAt, 5*time.Second)
		res = createImages(uploadSecret, [][2]string{{"expires_in", "3601"}})
		require.Equal(t, http.StatusBadRequest, res.Code, res.Body.String())
		require.Equal(t, "invalid_expires_in", decodeCreateImages(t, res).Error.Code)

		// A key without an image lifetime keeps images, or sets any.
		res = createImages(fullSecret, nil)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.Nil(t, decodeCreateImages(t, res).Results[0].Image.ExpiresAt)
		res = createImages(fullSecret, [][2]string{{"expires_in", "86400"}})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())

		// Everything else is refused.
		body := `{"album":"` + runIdentifier + `","images":[{"id":"` + uploaded.ID + `"}]}`
		for name, handler := range map[string]http.Handler{"add": addImages, "list": listAlbums} {
			reqBody := body
			if name == "list" {
				reqBody = `{}`
			}
			code, errCode := jsonCall(handler, uploadSecret, reqBody)
			require.Equal(t, http.StatusForbidden, code, name)
			require.Equal(t, "insufficient_scope", errCode, name)
		}
		code, errCode := jsonCall(removeImages, uploadSecret, `{"album":"`+runIdentifier+`","images":["`+uploaded.ID+`"]}`)
		require.Equal(t, http.StatusForbidden, code)
		require.Equal(t, "insufficient_scope", errCode)
		images, _, err := imageRepo.ListAlbumImages(run.Id, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)

		// A full key may.
		code, errCode = jsonCall(listAlbums, fullSecret, `{}`)
		require.Equal(t, http.StatusOK, code, errCode)
	})

	t.Run("upload-only keys upload only into their own albums", func(t *testing.T) {
		// The owner's other albums have their ids in their share links; a
		// leaked upload-only key must not post into them.
		existing, err := imageRepo.CreateAlbum("shared with the team", owner.Id)
		require.NoError(t, err)
		code, fullKeyAlbum := jsonCall(createAlbum, fullSecret, `{"title":"full"}`)
		require.Equal(t, http.StatusOK, code, fullKeyAlbum)
		code, otherKeyAlbum := jsonCall(createAlbum, otherUploadSecret, `{"title":"other agent"}`)
		require.Equal(t, http.StatusOK, code, otherKeyAlbum)

		for _, identifier := range []string{existing.Identifier, fullKeyAlbum, otherKeyAlbum} {
			res := createImages(uploadSecret, [][2]string{{"album", identifier}})
			require.Equal(t, http.StatusNotFound, res.Code, res.Body.String())
			require.Equal(t, "album_not_found", decodeCreateImages(t, res).Error.Code)
		}
		// The owner's full key may upload into any of them.
		for _, identifier := range []string{existing.Identifier, fullKeyAlbum, otherKeyAlbum} {
			res := createImages(fullSecret, [][2]string{{"album", identifier}})
			require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		}
	})

	t.Run("uploads with a key are rate limited per user", func(t *testing.T) {
		keyLimiter := ratelimit.NewRateLimiter(0, 0)
		files := []apiTestFile{{"image", "a.png", img}, {"image", "b.png", img}}
		res := createImagesWith(keyLimiter, fullSecret, nil, files...)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		results := decodeCreateImages(t, res).Results
		require.NotNil(t, results[0].Image)
		require.Equal(t, "rate_limited", results[1].Error.Code)
		// The same user's other key shares the budget.
		res = createImagesWith(keyLimiter, uploadSecret, nil)
		require.Equal(t, http.StatusTooManyRequests, res.Code, res.Body.String())
		// Anonymous uploads are limited per IP instead.
		res = createImagesWith(keyLimiter, "", nil)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	})

	t.Run("expired keys are refused", func(t *testing.T) {
		key, secret, err := identityRepo.CreateAPIKeyWithOptions(owner.Id, "short", dm.APIKeyOptions{ExpiresInSeconds: &hour})
		require.NoError(t, err)
		res := createImages(secret, nil)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		_, err = conn.Exec(`UPDATE api_key_table SET expires_at = now() - interval '1 second' WHERE id = $1`, key.Id)
		require.NoError(t, err)

		res = createImages(secret, nil)
		require.Equal(t, http.StatusUnauthorized, res.Code)
		require.Equal(t, "invalid_api_key", decodeCreateImages(t, res).Error.Code)
		code, errCode := jsonCall(createAlbum, secret, `{}`)
		require.Equal(t, http.StatusUnauthorized, code)
		require.Equal(t, "invalid_api_key", errCode)
	})
}

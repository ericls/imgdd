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
	_, uploadSecret, err := identityRepo.CreateAPIKeyWithOptions(owner.Id, "agent", dm.APIKeyOptions{
		Scope:                 dm.APIKeyScopeUpload,
		ImageExpiresInSeconds: &hour,
	})
	require.NoError(t, err)
	_, fullSecret, err := identityRepo.CreateAPIKey(owner.Id, "full")
	require.NoError(t, err)
	limiter := func() *ratelimit.RateLimiter { return ratelimit.NewRateLimiter(100, 100) }

	createImages := func(secret string, fields [][2]string) *httptest.ResponseRecorder {
		t.Helper()
		req := newCreateImagesRequestWithFields(t, fields, apiTestFile{"image", "a.png", img})
		req.Header.Set("Authorization", "Bearer "+secret)
		res := httptest.NewRecorder()
		httpserver.MakeAPICreateImagesHandler(conf, identityRepo, storageDefRepo, imageRepo, limiter()).ServeHTTP(res, req)
		return res
	}
	jsonCall := func(handler http.Handler, secret string, body string) (int, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/x", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+secret)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		var out struct {
			Error *struct{ Code, Message string }
		}
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out), res.Body.String())
		code := ""
		if out.Error != nil {
			code = out.Error.Code
		}
		return res.Code, code
	}
	createAlbum := httpserver.MakeAPICreateAlbumHandler(conf, identityRepo, imageRepo, limiter())
	addImages := httpserver.MakeAPIAddImagesToAlbumHandler(conf, identityRepo, imageRepo, limiter())
	removeImages := httpserver.MakeAPIRemoveImagesFromAlbumHandler(conf, identityRepo, imageRepo, limiter())
	listAlbums := httpserver.MakeAPIListAlbumsHandler(conf, identityRepo, imageRepo, limiter())

	t.Run("upload-only keys upload and create albums", func(t *testing.T) {
		code, errCode := jsonCall(createAlbum, uploadSecret, `{"title":"run"}`)
		require.Equal(t, http.StatusOK, code, errCode)
		album, err := imageRepo.CreateAlbum("existing", owner.Id)
		require.NoError(t, err)

		before := time.Now()
		res := createImages(uploadSecret, [][2]string{{"album", album.Identifier}, {"caption", "shot"}})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		uploaded := decodeCreateImages(t, res).Results[0].Image
		require.NotNil(t, uploaded.AlbumURL)
		// The key's default image lifetime applies.
		require.NotNil(t, uploaded.ExpiresAt)
		require.WithinDuration(t, before.Add(time.Hour), *uploaded.ExpiresAt, 5*time.Second)

		// An explicit expires_in wins over the default.
		res = createImages(uploadSecret, [][2]string{{"expires_in", "120"}})
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.WithinDuration(t, time.Now().Add(2*time.Minute), *decodeCreateImages(t, res).Results[0].Image.ExpiresAt, 5*time.Second)

		// A key without a default keeps images.
		res = createImages(fullSecret, nil)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.Nil(t, decodeCreateImages(t, res).Results[0].Image.ExpiresAt)

		// Everything else is refused.
		body := `{"album":"` + album.Identifier + `","images":[{"id":"` + uploaded.ID + `"}]}`
		for name, handler := range map[string]http.Handler{"add": addImages, "list": listAlbums} {
			reqBody := body
			if name == "list" {
				reqBody = `{}`
			}
			code, errCode := jsonCall(handler, uploadSecret, reqBody)
			require.Equal(t, http.StatusForbidden, code, name)
			require.Equal(t, "insufficient_scope", errCode, name)
		}
		code, errCode = jsonCall(removeImages, uploadSecret, `{"album":"`+album.Identifier+`","images":["`+uploaded.ID+`"]}`)
		require.Equal(t, http.StatusForbidden, code)
		require.Equal(t, "insufficient_scope", errCode)
		images, _, err := imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		require.Len(t, images, 1)

		// A full key may.
		code, errCode = jsonCall(listAlbums, fullSecret, `{}`)
		require.Equal(t, http.StatusOK, code, errCode)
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

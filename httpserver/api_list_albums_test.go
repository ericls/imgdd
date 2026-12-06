package httpserver_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/httpserver"
	"github.com/ericls/imgdd/identity"
	imgddimage "github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/test_support"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type listAlbumsResponse struct {
	Albums []struct {
		ID         string
		URL        string
		Title      string
		CreatedAt  time.Time
		ImageCount int
	}
	Next  *string
	Error *struct{ Code string }
}

func TestAPIListAlbums(t *testing.T) {
	dbConf := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConf)
	conn := db.GetConnection(dbConf)
	identityRepo := identity.NewDBIdentityRepo(conn)
	imageRepo := imgddimage.NewDBImageRepo(conn)
	conf := &httpserver.HttpServerConfigDef{DefaultURLFormat: "canonical", WebUIHost: "app.example.net"}

	owner, err := identityRepo.CreateUserWithOrganization("lister@home.arpa", "lister", "pw")
	require.NoError(t, err)
	_, ownerSecret, err := identityRepo.CreateAPIKey(owner.Id, "lister")
	require.NoError(t, err)
	other, err := identityRepo.CreateUserWithOrganization("other-lister@home.arpa", "other", "pw")
	require.NoError(t, err)
	_, otherSecret, err := identityRepo.CreateAPIKey(other.Id, "other")
	require.NoError(t, err)

	list := func(secret string, contentType string, body string, query string) (int, listAlbumsResponse) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/listAlbums"+query, bytes.NewBufferString(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if secret != "" {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		res := httptest.NewRecorder()
		httpserver.MakeAPIListAlbumsHandler(conf, identityRepo, imageRepo, ratelimit.NewRateLimiter(100, 100)).ServeHTTP(res, req)
		var out listAlbumsResponse
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &out), res.Body.String())
		return res.Code, out
	}
	newImage := func(expiresAt *time.Time) *domainmodels.Image {
		t.Helper()
		id := uuid.New().String()
		img, err := imageRepo.CreateImage(&domainmodels.Image{Identifier: id, Name: id + ".png", MIMEType: "image/png", CreatedById: owner.Id, ExpiresAt: expiresAt})
		require.NoError(t, err)
		return img
	}

	t.Run("lists only the caller's albums, newest first, with live image counts", func(t *testing.T) {
		code, out := list(ownerSecret, "", "", "")
		require.Equal(t, http.StatusOK, code)
		require.Empty(t, out.Albums)
		require.Nil(t, out.Next)

		older, err := imageRepo.CreateAlbum("older", owner.Id)
		require.NoError(t, err)
		newer, err := imageRepo.CreateAlbum("newer", owner.Id)
		require.NoError(t, err)
		_, err = imageRepo.CreateAlbum("someone else's", other.Id)
		require.NoError(t, err)
		deleted, err := imageRepo.CreateAlbum("deleted", owner.Id)
		require.NoError(t, err)
		_, err = imageRepo.DeleteAlbum(deleted.Id)
		require.NoError(t, err)
		past := time.Now().Add(-time.Minute)
		_, err = imageRepo.AddImagesToAlbum(older.Id, []domainmodels.AlbumImageEntry{{ImageId: newImage(nil).Id}, {ImageId: newImage(nil).Id}, {ImageId: newImage(&past).Id}}, owner.Id)
		require.NoError(t, err)

		code, out = list(ownerSecret, "application/json", "", "")
		require.Equal(t, http.StatusOK, code)
		require.Len(t, out.Albums, 2)
		require.Equal(t, newer.Identifier, out.Albums[0].ID)
		require.Equal(t, "newer", out.Albums[0].Title)
		require.Equal(t, "http://app.example.net/albums/"+newer.Identifier, out.Albums[0].URL)
		require.Zero(t, out.Albums[0].ImageCount)
		require.Equal(t, older.Identifier, out.Albums[1].ID)
		require.Equal(t, 2, out.Albums[1].ImageCount)
		require.WithinDuration(t, older.CreatedAt, out.Albums[1].CreatedAt, time.Millisecond)
		require.Nil(t, out.Next)

		code, out = list(otherSecret, "", "", "")
		require.Equal(t, http.StatusOK, code)
		require.Len(t, out.Albums, 1)
		require.Equal(t, "someone else's", out.Albums[0].Title)
	})

	t.Run("pages through many albums", func(t *testing.T) {
		pager, err := identityRepo.CreateUserWithOrganization("pager@home.arpa", "pager", "pw")
		require.NoError(t, err)
		_, pagerSecret, err := identityRepo.CreateAPIKey(pager.Id, "pager")
		require.NoError(t, err)
		const total = 53
		for i := 0; i < total; i++ {
			_, err := imageRepo.CreateAlbum("album "+strconv.Itoa(i), pager.Id)
			require.NoError(t, err)
		}
		seen := map[string]bool{}
		body := ""
		pages := 0
		for {
			contentType := ""
			if body != "" {
				contentType = "application/json"
			}
			code, out := list(pagerSecret, contentType, body, "")
			require.Equal(t, http.StatusOK, code)
			pages++
			for _, album := range out.Albums {
				require.False(t, seen[album.ID], "album listed twice")
				seen[album.ID] = true
			}
			if out.Next == nil {
				break
			}
			next, err := json.Marshal(map[string]string{"after": *out.Next})
			require.NoError(t, err)
			body = string(next)
		}
		require.Equal(t, 2, pages)
		require.Len(t, seen, total)
	})

	t.Run("request errors", func(t *testing.T) {
		code, out := list("", "", "", "")
		require.Equal(t, http.StatusUnauthorized, code)
		require.Equal(t, "invalid_api_key", out.Error.Code)

		for _, tc := range [][3]string{
			{"application/json", `{"after":"not-a-cursor"}`, ""},
			{"application/json", `{"cursor":"x"}`, ""},
			{"text/plain", "after", ""},
			{"", `{"after":"x"}`, ""},
			{"", "", "?after=x"},
		} {
			code, out := list(ownerSecret, tc[0], tc[1], tc[2])
			require.Equal(t, http.StatusBadRequest, code, tc)
			want := "invalid_request"
			if tc[1] == `{"after":"not-a-cursor"}` {
				want = "invalid_cursor"
			}
			require.Equal(t, want, out.Error.Code, tc)
		}
	})
}

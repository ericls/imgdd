package httpserver

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
)

const apiListAlbumsPath = apiPathPrefix + apiListAlbumsIntention

// apiListAlbumsPageSize is how many albums one listAlbums call returns.
const apiListAlbumsPageSize = 50

// apiMaxListAlbumsBodyBytes caps the listAlbums body, which holds at most a
// cursor.
const apiMaxListAlbumsBodyBytes = 4 << 10

type apiListAlbumsRequest struct {
	After string `json:"after"`
}

type apiListedAlbum struct {
	apiAlbum
	CreatedAt time.Time `json:"createdAt"`
	// ImageCount counts the album's live images.
	ImageCount int `json:"imageCount"`
}

type apiListAlbumsResponse struct {
	Albums []apiListedAlbum `json:"albums"`
	// Next is the "after" value for the next page, or null on the last.
	Next *string `json:"next"`
}

var errInvalidListAlbumsBody = errors.New("invalid listAlbums body")

// readListAlbumsRequest reads the optional body: nothing, or JSON with
// "after". Anything else is an error, so a misspelled cursor is not ignored.
func readListAlbumsRequest(r *http.Request) (apiListAlbumsRequest, error) {
	var req apiListAlbumsRequest
	if r.URL.Query().Has("after") {
		return req, errInvalidListAlbumsBody
	}
	switch requestMediaType(r) {
	case "application/json":
		if err := decodeStrictJSON(r.Body, &req); err != nil && !errors.Is(err, io.EOF) {
			return req, err
		}
		return req, nil
	case "":
		n, err := io.ReadFull(r.Body, make([]byte, 1))
		if n > 0 {
			return req, errInvalidListAlbumsBody
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return req, err
		}
		return req, nil
	default:
		return req, errInvalidListAlbumsBody
	}
}

// makeAPIListAlbumsHandler serves POST /api/v1/listAlbums.
//
// Request: no body for the first page, or {"after": next} for the next one.
// It lists the API key owner's own albums, newest first, so an agent can
// find its albums again.
//
// Response: {"albums": [{"id", "url", "title", "createdAt", "imageCount"}],
// "next": cursor or null}.
func makeAPIListAlbumsHandler(
	conf *HttpServerConfigDef,
	identityRepo identity.IdentityRepo,
	imageRepo image.ImageRepo,
	limiter *ratelimit.RateLimiter,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgUser, _ := apiKeyRequest(w, r, identityRepo, limiter, apiListAlbumsIntention, "to list albums")
		if orgUser == nil {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, apiMaxListAlbumsBodyBytes)
		req, err := readListAlbumsRequest(r)
		if err != nil {
			writeBodyError(w, err, `Send no body, or JSON (Content-Type: application/json) like {"after": "..."} with the "next" of the previous page`)
			return
		}
		var after *image.AlbumCursor
		if req.After != "" {
			if after, err = image.DecodeAlbumCursor(req.After); err != nil {
				writeAPIError(w, http.StatusBadRequest, "invalid_cursor", `"after" must be the "next" value of a previous listAlbums response`)
				return
			}
		}
		albums, more, err := imageRepo.ListAlbums(image.ListAlbumsFilters{CreatedById: orgUser.Id}, after, apiListAlbumsPageSize)
		if err != nil {
			httpLogger.Error().Err(err).Msg("Unable to list albums")
			writeAPIError(w, http.StatusInternalServerError, "internal_error", "Internal error")
			return
		}
		ids := make([]string, len(albums))
		for i, album := range albums {
			ids[i] = album.Id
		}
		counts, err := imageRepo.CountAlbumImages(ids)
		if err != nil {
			httpLogger.Error().Err(err).Msg("Unable to count album images")
			writeAPIError(w, http.StatusInternalServerError, "internal_error", "Internal error")
			return
		}
		resp := apiListAlbumsResponse{Albums: make([]apiListedAlbum, len(albums))}
		for i, album := range albums {
			resp.Albums[i] = apiListedAlbum{
				apiAlbum:   apiAlbumFor(r, conf, album),
				CreatedAt:  album.CreatedAt.UTC(),
				ImageCount: counts[album.Id],
			}
		}
		if more {
			last := albums[len(albums)-1]
			next := image.EncodeAlbumCursor(image.AlbumCursor{CreatedAt: last.CreatedAt, Id: last.Id})
			resp.Next = &next
		}
		writeAPIJSON(w, http.StatusOK, resp)
	}
}

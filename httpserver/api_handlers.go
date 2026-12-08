package httpserver

// The HTTP API is intention based, not resource based: every endpoint is named
// after the one thing a caller wants to do (createImages), and is invoked with
// POST at /api/v1/<intention>. There are no resource URLs whose meaning
// depends on the HTTP method. New capabilities get new intention endpoints.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/google/uuid"
)

// apiPathPrefix is where intentions are served: apiPathPrefix + intention.
const apiPathPrefix = "/api/v1/"

// Intention names, which API key scopes refer to (see
// domainmodels.APIKeyScope).
const (
	apiCreateImagesIntention          = "createImages"
	apiCreateAlbumIntention           = "createAlbum"
	apiAddImagesToAlbumIntention      = "addImagesToAlbum"
	apiRemoveImagesFromAlbumIntention = "removeImagesFromAlbum"
	apiListAlbumsIntention            = "listAlbums"
)

const apiCreateImagesPath = apiPathPrefix + apiCreateImagesIntention
const apiCreateAlbumPath = apiPathPrefix + apiCreateAlbumIntention

// apiMaxCreateAlbumBodyBytes caps the createAlbum request body, which only
// carries a title.
const apiMaxCreateAlbumBodyBytes = 64 << 10

// apiMaxImagesPerRequest caps how many images one createImages call accepts.
const apiMaxImagesPerRequest = 5

// Bounds for the optional expires_in field, in seconds.
const apiMinExpiresInSeconds = domainmodels.ImageMinExpiresInSeconds
const apiMaxExpiresInSeconds = domainmodels.ImageMaxExpiresInSeconds

// apiMultipartOverheadBytes is room for multipart boundaries and headers on
// top of the image bytes themselves.
const apiMultipartOverheadBytes = 1 << 20

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiErrorResponse struct {
	Error apiError `json:"error"`
}

type apiImage struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	URL      string `json:"url"`
	MIMEType string `json:"mimeType"`
	Width    int32  `json:"width"`
	Height   int32  `json:"height"`
	ByteSize int32  `json:"byteSize"`
	// ExpiresAt is null for images that never expire.
	ExpiresAt *time.Time `json:"expiresAt"`
	// PageURL is the image's page in the web UI.
	PageURL string `json:"pageUrl"`
	// Caption is null for images without one.
	Caption *string `json:"caption"`
	// AlbumURL is null for images uploaded without an album.
	AlbumURL *string `json:"albumUrl"`
	// Parent is the id of the image this one is the "after" of, or null.
	Parent *string `json:"parent"`
}

type apiAlbum struct {
	// ID is the album's public identifier, used as the "album" field of
	// createImages. The internal id is never exposed.
	ID    string `json:"id"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

func apiAlbumFor(r *http.Request, conf *HttpServerConfigDef, album *domainmodels.Album) apiAlbum {
	return apiAlbum{
		ID:    album.Identifier,
		URL:   albumPageURL(r, conf.WebUIHost, album.Identifier),
		Title: album.Title,
	}
}

type apiCreateAlbumResponse struct {
	Album apiAlbum `json:"album"`
}

type apiCreateImagesResult struct {
	Filename string    `json:"filename"`
	Image    *apiImage `json:"image,omitempty"`
	Error    *apiError `json:"error,omitempty"`
}

type apiCreateImagesResponse struct {
	Results []apiCreateImagesResult `json:"results"`
}

func writeAPIJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, code string, message string) {
	writeAPIJSON(w, status, apiErrorResponse{Error: apiError{Code: code, Message: message}})
}

// absoluteImageURL makes a relative image URL (used when no image domain is
// configured) absolute, since API clients have no page to resolve it against.
func absoluteImageURL(r *http.Request, imageURL string) string {
	parsed, err := url.Parse(imageURL)
	if err != nil || parsed.IsAbs() {
		return imageURL
	}
	return baseURLFromRequest(r).ResolveReference(parsed).String()
}

// webUIBaseURL is the base URL of the web UI: the configured web UI host
// when there is one (the API may be served from another host), otherwise the
// host of the request.
func webUIBaseURL(r *http.Request, webUIHost string) *url.URL {
	base := baseURLFromRequest(r)
	if webUIHost != "" {
		base.Host = webUIHost
	}
	return base
}

// imagePageURL is the absolute URL of an image's page in the web UI.
func imagePageURL(r *http.Request, webUIHost string, imageId string) string {
	return absoluteImageURL(r, getImageDetailURL(webUIHost, imageId, IsSecure(r)))
}

// albumPageURL is the absolute URL of an album's page in the web UI.
func albumPageURL(r *http.Request, webUIHost string, albumIdentifier string) string {
	return webUIBaseURL(r, webUIHost).JoinPath(albumPathPrefix, albumIdentifier).String()
}

// resolveUploadAlbum reads the optional album form field. It returns the
// album the images should be added to, nil when the field is absent, or an
// error. Only the album's owner may add to it, and with an upload-only key
// only if the album was created with that key (see
// domainmodels.Album.CanBeUploadedToWith); to everyone else, including
// anonymous callers, the album does not exist.
func resolveUploadAlbum(values []string, orgUser *domainmodels.OrganizationUser, key *domainmodels.APIKey, imageRepo image.ImageRepo) (*domainmodels.Album, *uploadError) {
	if len(values) == 0 {
		return nil, nil
	}
	if len(values) > 1 {
		return nil, newUploadError(http.StatusBadRequest, "invalid_album", "Give at most one album")
	}
	if strings.TrimSpace(values[0]) == "" {
		// Most likely an unset variable in the caller's script, not someone
		// else's album; say so, as the album calls do.
		return nil, newUploadError(http.StatusBadRequest, "invalid_album", "album is empty; give the id returned by createAlbum")
	}
	album, err := getOwnedAlbum(values[0], orgUser, imageRepo)
	if err != nil {
		httpLogger.Error().Err(err).Msg("Unable to get album")
		return nil, internalUploadError()
	}
	if album == nil || !album.CanBeUploadedToWith(orgUser, key) {
		return nil, newUploadError(http.StatusNotFound, "album_not_found", "Album not found")
	}
	return album, nil
}

// getOwnedAlbum returns the album with the given identifier if orgUser (nil
// for guests) owns it, or nil: to anyone but the owner, including the site
// owner and organization admins, the album does not exist.
func getOwnedAlbum(identifier string, orgUser *domainmodels.OrganizationUser, imageRepo image.ImageRepo) (*domainmodels.Album, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || orgUser == nil {
		return nil, nil
	}
	album, err := imageRepo.GetAlbumByIdentifier(identifier)
	if err != nil || album == nil || album.CreatedById != orgUser.Id {
		return nil, err
	}
	return album, nil
}

// parseCaptions reads the optional caption form field for fileCount files: no
// value, one value for every file, or exactly one value per file in request
// order. It returns one caption per file ("" for none).
func parseCaptions(values []string, fileCount int) ([]string, bool) {
	captions := make([]string, fileCount)
	switch len(values) {
	case 0:
		return captions, true
	case 1:
		for i := range captions {
			captions[i] = values[0]
		}
	case fileCount:
		copy(captions, values)
	default:
		return nil, false
	}
	for i, caption := range captions {
		caption = strings.TrimSpace(caption)
		if utf8.RuneCountInString(caption) > domainmodels.ImageMaxCaptionLength || !domainmodels.ValidText(caption) {
			return nil, false
		}
		captions[i] = caption
	}
	return captions, true
}

// resolveUploadParents reads the optional parent form field for fileCount
// files: no value, one value for every file, or exactly one per file in
// request order. Each is the id of the image the new one is the "after" of,
// which must be a live image in album, so the link only ever pairs images
// the album page shows. It returns one id per file ("" for none), or an
// error.
func resolveUploadParents(values []string, fileCount int, album *domainmodels.Album, imageRepo image.ImageRepo) ([]string, *uploadError) {
	parents := make([]string, fileCount)
	switch len(values) {
	case 0:
		return parents, nil
	case 1:
		for i := range parents {
			parents[i] = values[0]
		}
	case fileCount:
		copy(parents, values)
	default:
		return nil, newUploadError(http.StatusBadRequest, "invalid_parent", "Give one parent for all images or one per image")
	}
	if album == nil {
		return nil, newUploadError(http.StatusBadRequest, "invalid_parent",
			"parent links images in an album; give album too")
	}
	for i, parent := range parents {
		parent = strings.TrimSpace(parent)
		if parent == "" {
			// Most likely an unset variable in the caller's script.
			return nil, newUploadError(http.StatusBadRequest, "invalid_parent", "parent is empty; give the id of an image in the album")
		}
		// Image ids are UUIDs; compare them in canonical form.
		if parsed, err := uuid.Parse(parent); err == nil {
			parent = parsed.String()
		}
		parents[i] = parent
	}
	live, err := imageRepo.LiveAlbumImageIds(album.Id, parents)
	if err != nil {
		httpLogger.Error().Err(err).Msg("Unable to check parent images")
		return nil, internalUploadError()
	}
	for _, parent := range parents {
		if !live[parent] {
			return nil, newUploadError(http.StatusNotFound, "parent_not_found", fmt.Sprintf(
				"Image %s is not in the album: parent must be an image in the album, not deleted or expired", parent,
			))
		}
	}
	return parents, nil
}

// parseExpiresIn reads the optional expires_in form field (seconds from now)
// and returns when the images should expire, or nil if the field is absent.
func parseExpiresIn(values []string, now time.Time) (*time.Time, bool) {
	if len(values) == 0 {
		return nil, true
	}
	if len(values) > 1 {
		return nil, false
	}
	seconds, err := strconv.ParseInt(strings.TrimSpace(values[0]), 10, 64)
	if err != nil || seconds < apiMinExpiresInSeconds || seconds > apiMaxExpiresInSeconds {
		return nil, false
	}
	expiresAt := now.Add(time.Duration(seconds) * time.Second).UTC()
	return &expiresAt, true
}

var errInvalidAuthorizationHeader = errors.New("invalid authorization header")

// invalidAPIKeyMessage is the message of invalid_api_key errors for a key
// that was sent.
const invalidAPIKeyMessage = "The API key is malformed, unknown, revoked or expired"

// authenticateAPIRequest resolves the caller and their key from an
// "Authorization: Bearer <api key>" header. It returns nils for anonymous
// requests, which carry no Authorization header at all. Browser sessions are
// deliberately not accepted by the API.
func authenticateAPIRequest(r *http.Request, identityRepo identity.IdentityRepo) (*domainmodels.OrganizationUser, *domainmodels.APIKey, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return nil, nil, nil
	}
	scheme, secret, ok := strings.Cut(header, " ")
	secret = strings.TrimSpace(secret)
	if !ok || !strings.EqualFold(scheme, "Bearer") || secret == "" {
		return nil, nil, errInvalidAuthorizationHeader
	}
	orgUser, key := identityRepo.AuthenticateAPIKey(secret)
	if orgUser == nil || key == nil {
		return nil, nil, errInvalidAuthorizationHeader
	}
	return orgUser, key, nil
}

// writeInsufficientScope answers a call the API key's scope does not allow.
func writeInsufficientScope(w http.ResponseWriter, intention string) {
	writeAPIError(w, http.StatusForbidden, "insufficient_scope", fmt.Sprintf(
		"This API key is upload-only: it can call %s, not %s",
		strings.Join(domainmodels.UploadIntentions(), " and "), intention,
	))
}

// makeAPICreateImagesHandler serves POST /api/v1/createImages.
//
// Request: multipart/form-data with one or more files in the "image" field,
// or one image as the raw body (see readRawImageRequest), and optionally:
//   - "expires_in": the number of seconds after which all of the created
//     images expire and are deleted.
//   - "album": the id of an album, owned by the caller, to add the images to.
//   - "caption": one caption for every image, or one per image in order.
//   - "parent": the id of an image in the album that the new one is the
//     "after" of, for every image or one per image in order.
//
// Authentication is optional; without an API key the upload is anonymous and
// subject to guest limits and rate limiting per IP (limiter). Uploads with a
// key are rate limited per user (keyLimiter), so a leaked key cannot upload
// without limit.
//
// Response: {"results": [...]} with one entry per file, in request order, each
// holding either "image" or "error". The status is 200 when at least one image
// was created; otherwise it is the status of the first failure.
func makeAPICreateImagesHandler(
	conf *HttpServerConfigDef,
	identityRepo identity.IdentityRepo,
	storageDefRepo storage.StorageDefRepo,
	imageRepo image.ImageRepo,
	limiter *ratelimit.RateLimiter,
	keyLimiter *ratelimit.RateLimiter,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeAPIError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Use POST")
			return
		}
		orgUser, key, err := authenticateAPIRequest(r, identityRepo)
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer realm="imgdd"`)
			writeAPIError(w, http.StatusUnauthorized, "invalid_api_key", invalidAPIKeyMessage)
			return
		}
		if key != nil && !key.Scope.Allows(apiCreateImagesIntention) {
			writeInsufficientScope(w, apiCreateImagesIntention)
			return
		}
		if !conf.AllowUpload {
			writeAPIError(w, http.StatusForbidden, "upload_disabled", "Image upload is disabled")
			return
		}

		files, fields, cleanup, ok := readCreateImagesRequest(w, r, conf)
		if !ok {
			return
		}
		defer cleanup()

		now := time.Now()
		expiresAt, ok := parseExpiresIn(fields["expires_in"], now)
		if !ok {
			writeAPIError(w, http.StatusBadRequest, "invalid_expires_in", fmt.Sprintf(
				"expires_in must be a whole number of seconds between %d and %d",
				apiMinExpiresInSeconds, apiMaxExpiresInSeconds,
			))
			return
		}
		// A key's image expiry is both the default and the limit, so images
		// uploaded with a key meant for throwaway screenshots clean
		// themselves up even if the key leaks.
		if key != nil && key.ImageExpiresInSeconds != nil {
			keyExpiresAt := now.Add(time.Duration(*key.ImageExpiresInSeconds) * time.Second).UTC()
			if expiresAt == nil {
				expiresAt = &keyExpiresAt
			} else if expiresAt.After(keyExpiresAt) {
				writeAPIError(w, http.StatusBadRequest, "invalid_expires_in", fmt.Sprintf(
					"This API key's images expire within %d seconds; expires_in cannot be longer",
					*key.ImageExpiresInSeconds,
				))
				return
			}
		}

		album, albumErr := resolveUploadAlbum(fields["album"], orgUser, key, imageRepo)
		if albumErr != nil {
			writeAPIError(w, albumErr.Status, albumErr.Code, albumErr.Message)
			return
		}
		captions, ok := parseCaptions(fields["caption"], len(files))
		if !ok {
			writeAPIError(w, http.StatusBadRequest, "invalid_caption", fmt.Sprintf(
				"Give one caption for all images or one per image, each at most %d characters of text without control characters",
				domainmodels.ImageMaxCaptionLength,
			))
			return
		}
		if album == nil {
			for _, caption := range captions {
				if caption != "" {
					writeAPIError(w, http.StatusBadRequest, "invalid_caption",
						"A caption describes an image in an album; give album too")
					return
				}
			}
		}
		parents, parentErr := resolveUploadParents(fields["parent"], len(files), album, imageRepo)
		if parentErr != nil {
			writeAPIError(w, parentErr.Status, parentErr.Code, parentErr.Message)
			return
		}
		opts := uploadOptions{ExpiresAt: expiresAt}
		var albumURL *string
		if album != nil {
			opts.AlbumId = album.Id
			u := albumPageURL(r, conf.WebUIHost, album.Identifier)
			albumURL = &u
		}

		results := make([]apiCreateImagesResult, len(files))
		status := 0
		for i, file := range files {
			results[i].Filename = file.Filename
			opts.Caption = captions[i]
			opts.BeforeImageId = parents[i]
			var uploaded *uploadedImage
			var uploadErr *uploadError
			if orgUser != nil && keyLimiter.IsRateLimited(orgUser.Id) {
				uploadErr = newUploadError(http.StatusTooManyRequests, "rate_limited", "Rate limited")
			} else {
				uploaded, uploadErr = createUploadedImage(r, conf, orgUser, file, storageDefRepo, imageRepo, limiter, opts)
			}
			if uploadErr != nil {
				results[i].Error = &apiError{Code: uploadErr.Code, Message: uploadErr.Message}
				if status == 0 {
					status = uploadErr.Status
				}
				continue
			}
			status = http.StatusOK
			results[i].Image = &apiImage{
				ID:        uploaded.ID,
				Filename:  uploaded.Filename,
				URL:       absoluteImageURL(r, uploaded.URL),
				MIMEType:  uploaded.MIMEType,
				Width:     uploaded.Width,
				Height:    uploaded.Height,
				ByteSize:  uploaded.ByteSize,
				ExpiresAt: uploaded.ExpiresAt,
				PageURL:   imagePageURL(r, conf.WebUIHost, uploaded.ID),
				AlbumURL:  albumURL,
			}
			if uploaded.Caption != "" {
				results[i].Image.Caption = &uploaded.Caption
			}
			if parents[i] != "" {
				parent := parents[i]
				results[i].Image.Parent = &parent
			}
		}
		writeAPIJSON(w, status, apiCreateImagesResponse{Results: results})
	}
}

// errInvalidCreateAlbumBody means a createAlbum body is not in a shape the
// call accepts.
var errInvalidCreateAlbumBody = errors.New("invalid createAlbum body")

// readCreateAlbumTitle reads the title from a JSON ({"title": "..."}) or form
// encoded createAlbum body. A missing title means an untitled album. Unknown
// fields are rejected in both, so a misspelled field, or JSON sent with a
// form Content-Type (curl -d's default), is an error rather than an untitled
// album.
func readCreateAlbumTitle(r *http.Request) (string, error) {
	// The title belongs in the body; one in the query string would otherwise
	// be dropped without a word. Other query parameters, such as a cache
	// buster, are ignored.
	if r.URL.Query().Has("title") {
		return "", errInvalidCreateAlbumBody
	}
	switch requestMediaType(r) {
	case "application/json":
		var body struct {
			Title string `json:"title"`
		}
		// An empty body is an untitled album.
		if err := decodeStrictJSON(r.Body, &body); err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return body.Title, nil
	case "multipart/form-data":
		err := r.ParseMultipartForm(apiMaxCreateAlbumBodyBytes)
		if r.MultipartForm != nil {
			defer r.MultipartForm.RemoveAll()
		}
		if err != nil {
			return "", err
		}
		if len(r.MultipartForm.File) > 0 {
			return "", errInvalidCreateAlbumBody
		}
	case "":
		// No Content-Type is only accepted for an empty body: any content is
		// ambiguous (Python's requests sends a JSON string like this) and
		// would otherwise be ignored.
		// ReadFull, not Read: a single Read may return no bytes and no error
		// even though the body has content.
		n, err := io.ReadFull(r.Body, make([]byte, 1))
		if n > 0 {
			return "", errInvalidCreateAlbumBody
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return "", nil
	case "application/x-www-form-urlencoded":
		if err := r.ParseForm(); err != nil {
			return "", err
		}
	default:
		return "", errInvalidCreateAlbumBody
	}
	for key := range r.PostForm {
		if key != "title" {
			return "", errInvalidCreateAlbumBody
		}
	}
	values := r.PostForm["title"]
	if len(values) > 1 {
		return "", errInvalidCreateAlbumBody
	}
	if len(values) == 0 {
		return "", nil
	}
	return values[0], nil
}

// makeAPICreateAlbumHandler serves POST /api/v1/createAlbum.
//
// Request: an optional "title", as JSON or form encoded. An API key is
// required, since only the album's owner can add images to it.
//
// Response: {"album": {"id", "url", "title"}}. Pass the id as the "album"
// field of createImages; share the url with whoever should see the album.
func makeAPICreateAlbumHandler(
	conf *HttpServerConfigDef,
	identityRepo identity.IdentityRepo,
	imageRepo image.ImageRepo,
	limiter *ratelimit.RateLimiter,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgUser, key := apiKeyRequest(w, r, identityRepo, limiter, apiCreateAlbumIntention, "to create albums")
		if orgUser == nil {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, apiMaxCreateAlbumBodyBytes)
		title, err := readCreateAlbumTitle(r)
		if err != nil {
			writeBodyError(w, err, `Expected an optional "title", as JSON (with Content-Type: application/json) or as form data`)
			return
		}
		title = strings.TrimSpace(title)
		if utf8.RuneCountInString(title) > domainmodels.AlbumMaxTitleLength || !domainmodels.ValidText(title) {
			writeAPIError(w, http.StatusBadRequest, "invalid_title", fmt.Sprintf(
				"title must be at most %d characters of text without control characters", domainmodels.AlbumMaxTitleLength,
			))
			return
		}
		// Recording the key lets an upload-only key upload into the album.
		album, err := imageRepo.CreateAlbumWithAPIKey(title, orgUser.Id, key.Id)
		if err != nil {
			httpLogger.Error().Err(err).Msg("Unable to create album")
			writeAPIError(w, http.StatusInternalServerError, "internal_error", "Internal error")
			return
		}
		writeAPIJSON(w, http.StatusOK, apiCreateAlbumResponse{Album: apiAlbumFor(r, conf, album)})
	}
}

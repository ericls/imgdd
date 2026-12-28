package httpserver

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/utils"
)

// apiCreateImagesFields are the optional createImages fields shared by both
// request shapes: multipart form fields, or query parameters with a raw body.
var apiCreateImagesFields = []string{"album", "caption", "expires_in", "parent"}

// apiRawUploadFilenameField names the image of a raw-body upload.
const apiRawUploadFilenameField = "filename"

// readCreateImagesRequest reads the files and fields of a createImages
// request, either multipart/form-data or one raw image. It returns them with
// a cleanup function to call when done, or ok false after writing an error
// response.
func readCreateImagesRequest(w http.ResponseWriter, r *http.Request, conf *HttpServerConfigDef) (files []uploadFile, fields url.Values, cleanup func(), ok bool) {
	mediaType := requestMediaType(r)
	if mediaType == "image/jpg" {
		// A common misspelling of image/jpeg.
		mediaType = "image/jpeg"
	}
	if strings.HasPrefix(mediaType, "image/") {
		files, fields, ok = readRawImageRequest(w, r, conf, mediaType)
		return files, fields, func() {}, ok
	}
	return readMultipartImagesRequest(w, r, conf)
}

// readMultipartImagesRequest reads a multipart/form-data createImages
// request: files in the "image" field, and the other fields from the body.
func readMultipartImagesRequest(w http.ResponseWriter, r *http.Request, conf *HttpServerConfigDef) ([]uploadFile, url.Values, func(), bool) {
	// These fields are read from the multipart body only; in the query
	// string they would be dropped without a word, and an image meant for an
	// album would silently land outside it.
	for _, key := range slices.Concat(apiCreateImagesFields, []string{apiRawUploadFilenameField}) {
		if r.URL.Query().Has(key) {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf(
				"Send %s as a field of the multipart body, not in the query string. "+
					"Query parameters are only for an image sent as the raw body, with its Content-Type", key,
			))
			return nil, nil, nil, false
		}
	}

	maxBodyBytes := apiMaxImagesPerRequest*conf.ImageMaxUploadBytes + apiMultipartOverheadBytes
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	err := r.ParseMultipartForm(conf.ImageMaxUploadBytes)
	cleanup := func() {}
	// The form can be populated even when an error is returned, for example
	// when only the query string is malformed.
	if r.MultipartForm != nil {
		form := r.MultipartForm
		cleanup = func() { form.RemoveAll() }
	}
	if err != nil {
		cleanup()
		writeBodyError(w, err, "Expected a multipart/form-data body, or one image as the raw body with its Content-Type, such as image/png")
		return nil, nil, nil, false
	}

	fileHeaders := r.MultipartForm.File["image"]
	if len(fileHeaders) == 0 {
		cleanup()
		writeAPIError(w, http.StatusBadRequest, "no_images", `Attach at least one file in the "image" field`)
		return nil, nil, nil, false
	}
	if len(fileHeaders) > apiMaxImagesPerRequest {
		cleanup()
		writeAPIError(w, http.StatusBadRequest, "too_many_images", "Too many images in one request")
		return nil, nil, nil, false
	}
	files := make([]uploadFile, len(fileHeaders))
	for i, fh := range fileHeaders {
		files[i] = multipartUploadFile(fh)
	}
	return files, url.Values(r.MultipartForm.Value), cleanup, true
}

// readRawImageRequest reads a createImages request whose body is one image,
// with its type as the Content-Type (mediaType), so an image can be piped
// from stdin. The fields, and an optional "filename", come from the query
// string; unknown parameters are rejected, since a misspelled album would
// otherwise put the image outside it without a word.
//
// Without a filename the image is named "image" with the extension of its
// type. A filename without a known extension gets that extension added; one
// whose extension names another type is a mime_type_mismatch.
func readRawImageRequest(w http.ResponseWriter, r *http.Request, conf *HttpServerConfigDef, mediaType string) ([]uploadFile, url.Values, bool) {
	// Not r.URL.Query(), which drops pairs it cannot parse: a malformed
	// album parameter would put the image outside the album without a word.
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_request",
			"The query string is malformed; percent-encode each value, for example with curl's --url-query")
		return nil, nil, false
	}
	allowed := slices.Concat(apiCreateImagesFields, []string{apiRawUploadFilenameField})
	for key := range query {
		if !slices.Contains(allowed, key) {
			writeAPIError(w, http.StatusBadRequest, "invalid_request", fmt.Sprintf(
				"Unknown query parameter %q; an image sent as the raw body takes %s", key, strings.Join(allowed, ", "),
			))
			return nil, nil, false
		}
	}
	filename, errCode, errMessage := rawUploadFilename(query[apiRawUploadFilenameField], mediaType)
	if errCode != "" {
		writeAPIError(w, http.StatusBadRequest, errCode, errMessage)
		return nil, nil, false
	}

	// One image: the body is the file, so it gets the file size limit.
	r.Body = http.MaxBytesReader(w, r.Body, conf.ImageMaxUploadBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeBodyError(w, err, "Unable to read the request body")
		return nil, nil, false
	}
	if len(body) == 0 {
		writeAPIError(w, http.StatusBadRequest, "no_images", "Send the image as the request body")
		return nil, nil, false
	}
	file := uploadFile{
		Filename:         filename,
		DeclaredMIMEType: mediaType,
		Read: func() ([]byte, error) {
			return body, nil
		},
	}
	return []uploadFile{file}, query, true
}

// rawUploadFilename returns the name of an image sent as the raw body with
// type mediaType, from the filename query parameter (values), or an error
// code and message.
func rawUploadFilename(values []string, mediaType string) (string, string, string) {
	if len(values) > 1 {
		return "", "invalid_request", "Give at most one filename"
	}
	name := ""
	if len(values) == 1 {
		// Like multipart file names, keep only the last path element.
		name = filepath.Base(strings.TrimSpace(values[0]))
		if name == "." || name == string(filepath.Separator) {
			name = ""
		}
	}
	ext := utils.GetExtFromMIMEType(mediaType)
	if name == "" {
		return "image" + ext, "", ""
	}
	// A name without a dot has no extension, even if it is one ("png").
	nameType := ""
	if filepath.Ext(name) != "" {
		nameType = utils.GetMimeTypeFromFilename(name)
	}
	if nameType == "" {
		name += ext
	} else if nameType != mediaType {
		return "", "mime_type_mismatch", fmt.Sprintf(
			"The filename's extension is for %s, but the Content-Type is %s", nameType, mediaType,
		)
	}
	if !domainmodels.ValidFilename(name) {
		uploadErr := invalidFilenameError()
		return "", uploadErr.Code, uploadErr.Message
	}
	return name, "", ""
}

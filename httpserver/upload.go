package httpserver

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/httpserver/imagechecks"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/ratelimit"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/utils"

	"github.com/google/uuid"
)

// uploadError describes why an uploaded file was rejected. Message is safe to
// show to clients; Code is a stable, machine-readable identifier.
type uploadError struct {
	Status  int
	Code    string
	Message string
}

func newUploadError(status int, code string, message string) *uploadError {
	return &uploadError{Status: status, Code: code, Message: message}
}

// invalidFilenameError is the error for a file name that ValidFilename
// rejects.
func invalidFilenameError() *uploadError {
	return newUploadError(http.StatusBadRequest, "invalid_filename", fmt.Sprintf(
		"The file name must be 1 to %d characters, without control or bidirectional formatting characters",
		domainmodels.ImageMaxFilenameLength,
	))
}

func internalUploadError() *uploadError {
	return newUploadError(http.StatusInternalServerError, "internal_error", "Internal error")
}

type uploadedImage struct {
	ID         string
	Identifier string
	Filename   string
	URL        string
	MIMEType   string
	Width      int32
	Height     int32
	ByteSize   int32
	ExpiresAt  *time.Time
	Caption    string
}

// uploadOptions are the optional properties given to every image created by
// one upload request. The zero value means none.
type uploadOptions struct {
	// ExpiresAt is nil for images that never expire.
	ExpiresAt *time.Time
	// AlbumId is the internal id of an album the uploader owns, or "". The
	// image is added to it in the same transaction that stores it.
	AlbumId string
	// Caption describes the image in the album; only used with AlbumId.
	Caption string
	// BeforeImageId is a live image in the album that this one is the
	// "after" of, or ""; only used with AlbumId.
	BeforeImageId string
}

// uploadFile is one file to upload, from a multipart field or a raw request
// body.
type uploadFile struct {
	Filename string
	// DeclaredMIMEType is the type the client says the file has; it must
	// match the type detected from the content.
	DeclaredMIMEType string
	// Read returns the file's content.
	Read func() ([]byte, error)
}

// multipartUploadFile is a file from a multipart form, whose type is
// declared by its file name's extension.
func multipartUploadFile(fileHeader *multipart.FileHeader) uploadFile {
	return uploadFile{
		Filename:         fileHeader.Filename,
		DeclaredMIMEType: utils.GetMimeTypeFromFilename(fileHeader.Filename),
		Read: func() ([]byte, error) {
			src, err := fileHeader.Open()
			if err != nil {
				return nil, err
			}
			defer src.Close()
			return io.ReadAll(src)
		},
	}
}

// effectiveUploadLimit returns the maximum image size for orgUser (nil for
// guests): the guest limit (or global max if unset), overridden by a per-user
// limit that is capped at the global max.
func effectiveUploadLimit(conf *HttpServerConfigDef, orgUser *domainmodels.OrganizationUser) int64 {
	limit := conf.ImageMaxUploadBytes
	if conf.GuestImageMaxUploadBytes > 0 {
		limit = conf.GuestImageMaxUploadBytes
	}
	if orgUser != nil && orgUser.UploadLimitBytes != nil {
		limit = *orgUser.UploadLimitBytes
		if limit > conf.ImageMaxUploadBytes {
			limit = conf.ImageMaxUploadBytes
		}
	}
	return limit
}

// createUploadedImage validates and stores one uploaded file on behalf of
// orgUser (nil for guests). It is shared by every upload entry point so they
// apply the same checks. Callers must have checked that orgUser owns
// opts.AlbumId.
func createUploadedImage(
	r *http.Request,
	conf *HttpServerConfigDef,
	orgUser *domainmodels.OrganizationUser,
	file uploadFile,
	storageDefRepo storage.StorageDefRepo,
	imageRepo image.ImageRepo,
	limiter *ratelimit.RateLimiter,
	opts uploadOptions,
) (*uploadedImage, *uploadError) {
	if !domainmodels.ValidFilename(file.Filename) {
		return nil, invalidFilenameError()
	}
	imgBytes, err := file.Read()
	if err != nil {
		httpLogger.Error().Err(err).Msg("Unable to read file")
		return nil, newUploadError(http.StatusBadRequest, "unreadable_file", "Unable to read file")
	}
	exifRemovedBytes, err := utils.MaybeRemoveExif(imgBytes)
	if err != nil || len(exifRemovedBytes) == 0 {
		exifRemovedBytes = imgBytes
	}

	bytesLength := len(exifRemovedBytes)
	if bytesLength == 0 {
		return nil, newUploadError(http.StatusBadRequest, "empty_file", "Empty file")
	}

	if int64(bytesLength) > effectiveUploadLimit(conf, orgUser) {
		return nil, newUploadError(http.StatusBadRequest, "file_too_large", "File too large")
	}

	declaredMimeType := file.DeclaredMIMEType
	detectedMimeType := utils.DetectMIMEType(&exifRemovedBytes)
	if declaredMimeType != detectedMimeType {
		httpLogger.Warn().Msgf("Declared MIME type: %s, Detected MIME type: %s", declaredMimeType, detectedMimeType)
		return nil, newUploadError(http.StatusBadRequest, "mime_type_mismatch", "Declared MIME type does not match detected MIME type")
	}

	checkers := make([]imagechecks.Checker, 0)
	if conf.EnableSafeImageCheck && conf.SafeImageCheckEndpoint != "" {
		checkers = append(checkers, imagechecks.MakeImageChecker(conf.SafeImageCheckEndpoint))
	}
	if len(checkers) > 0 {
		imageReader := bytes.NewReader(exifRemovedBytes)
		ok := imagechecks.CheckAll(checkers, imageReader)
		if !ok {
			return nil, newUploadError(http.StatusBadRequest, "bad_image", "Bad image")
		}
	}

	uploaderIp := ExtractIP(r)

	// Find the best storage definition for storing the image
	storageDefs, err := storageDefRepo.ListStorageDefinitions()
	if err != nil {
		httpLogger.Error().Err(err).Msg("Unable to list storage definitions")
		return nil, internalUploadError()
	}
	var storageDef *domainmodels.StorageDefinition
	for _, def := range storageDefs {
		if def.IsEnabled {
			storageDef = def
			break
		}
	}
	if storageDef == nil {
		httpLogger.Error().Msg("No enabled storage definitions found")
		return nil, internalUploadError()
	}

	storageInstance, err := storage.GetStorage(storageDef)
	if err != nil {
		httpLogger.Error().Err(err).Msg("Unable to get storage")
		return nil, internalUploadError()
	}

	var createdById string
	if orgUser != nil {
		createdById = orgUser.Id
	}

	if orgUser == nil && limiter.IsRateLimited(uploaderIp) {
		return nil, newUploadError(http.StatusTooManyRequests, "rate_limited", "Rate limited")
	}

	imageIdentifier := uuid.New().String()
	width, height, err := utils.GetImageDimensions(exifRemovedBytes)
	if err != nil {
		httpLogger.Warn().Err(err).Msg("Unable to get image dimensions")
		return nil, newUploadError(http.StatusBadRequest, "invalid_image", "The file is not a valid image")
	}
	img := domainmodels.Image{
		UploaderIP:      uploaderIp,
		CreatedById:     createdById,
		MIMEType:        detectedMimeType,
		Name:            file.Filename,
		Identifier:      imageIdentifier,
		NominalByteSize: int32(len(exifRemovedBytes)),
		NominalWidth:    width,
		NominalHeight:   height,
		ExpiresAt:       opts.ExpiresAt,
	}
	var storedImage *domainmodels.StoredImage
	// The file is stored before the transaction commits; if it rolls back,
	// nothing else would ever delete the file.
	saves := image.NewSaveTracker(storageInstance.Save, storageInstance.Delete)
	if opts.AlbumId != "" {
		storedImage, err = imageRepo.CreateAndSaveUploadedImageInAlbum(&img, detectedMimeType, exifRemovedBytes, storageDef.Id, saves.Save, opts.AlbumId, opts.Caption, opts.BeforeImageId)
	} else {
		storedImage, err = imageRepo.CreateAndSaveUploadedImage(&img, detectedMimeType, exifRemovedBytes, storageDef.Id, saves.Save)
	}
	if err != nil {
		deleteSavedAfterFailedUpload(saves, err)
	}
	if errors.Is(err, image.ErrAlbumNotFound) {
		// Deleted after the request looked it up.
		return nil, newUploadError(http.StatusNotFound, "album_not_found", "Album not found")
	}
	if err != nil {
		httpLogger.Error().Stack().Err(err).Msg("Unable to save image")
		return nil, internalUploadError()
	}
	externalImageIdentifiers := []*domainmodels.ExternalImageIdentifier{
		{
			StorageDefinitionIdentifier: storageDef.Identifier,
			FileIdentifier:              storedImage.FileIdentifier,
		},
	}
	return &uploadedImage{
		ID:         storedImage.Image.Id,
		Identifier: storedImage.Image.Identifier,
		Filename:   storedImage.Image.Name,
		URL:        img.GetURL(conf.ImageDomain, IsSecure(r), externalImageIdentifiers, conf.DefaultURLFormat),
		MIMEType:   detectedMimeType,
		Width:      width,
		Height:     height,
		ByteSize:   int32(len(exifRemovedBytes)),
		ExpiresAt:  storedImage.Image.ExpiresAt,
		Caption:    opts.Caption,
	}, nil
}

// deleteSavedAfterFailedUpload deletes the files an upload stored before its
// transaction failed, and logs what it could not delete.
func deleteSavedAfterFailedUpload(saves *image.SaveTracker, txErr error) {
	saved := saves.Saved()
	deleted, err := saves.DeleteSavedAfter(txErr)
	if err != nil {
		httpLogger.Error().Err(err).Strs("files", saved).Msg("Unable to delete files stored by a failed upload")
	} else if !deleted && len(saved) > 0 {
		httpLogger.Warn().Strs("files", saved).Msg("Commit failed after storing an upload; keeping its files, since it may have committed")
	}
}

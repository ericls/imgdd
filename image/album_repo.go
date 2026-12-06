//lint:file-ignore ST1001 Allow using dot imports following Jet's convention
package image

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"slices"
	"unicode/utf8"

	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/db/.gen/imgdd/public/model"
	. "github.com/ericls/imgdd/db/.gen/imgdd/public/table"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/utils"

	. "github.com/go-jet/jet/v2/postgres"
	"github.com/go-jet/jet/v2/qrm"
	"github.com/google/uuid"
)

var ErrAlbumTitleTooLong = errors.New("album title is too long")
var ErrAlbumOwnerRequired = errors.New("album must have an owner")
var ErrCaptionTooLong = errors.New("caption is too long")

// newAlbumIdentifier returns a random, URL-safe album identifier carrying 128
// bits of randomness, so album links cannot be guessed.
func newAlbumIdentifier() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func albumFromRow(row *model.AlbumTable) *dm.Album {
	return &dm.Album{
		Id:          row.ID.String(),
		Identifier:  row.Identifier,
		Title:       row.Title,
		CreatedById: utils.SafeDerefWithDefault(row.CreatedByID, ZeroUUID).String(),
		CreatedAt:   row.CreatedAt,
	}
}

// CreateAlbum creates an album owned by createdById. Albums always have an
// owner, since only the owner may add images to them.
func (repo *DBImageRepo) CreateAlbum(title string, createdById string) (*dm.Album, error) {
	if utf8.RuneCountInString(title) > dm.AlbumMaxTitleLength {
		return nil, ErrAlbumTitleTooLong
	}
	ownerId, err := uuid.Parse(createdById)
	if err != nil {
		return nil, ErrAlbumOwnerRequired
	}
	identifier, err := newAlbumIdentifier()
	if err != nil {
		return nil, err
	}
	stmt := AlbumTable.INSERT(
		AlbumTable.Identifier,
		AlbumTable.Title,
		AlbumTable.CreatedByID,
	).VALUES(
		identifier,
		title,
		UUID(ownerId),
	).RETURNING(AlbumTable.AllColumns)
	dest := model.AlbumTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil {
		return nil, err
	}
	return albumFromRow(&dest), nil
}

// GetAlbumByIdentifier returns the live album with the given public
// identifier, or nil if there is none.
func (repo *DBImageRepo) GetAlbumByIdentifier(identifier string) (*dm.Album, error) {
	if identifier == "" {
		return nil, nil
	}
	stmt := AlbumTable.
		SELECT(AlbumTable.AllColumns).
		FROM(AlbumTable).
		WHERE(AlbumTable.Identifier.EQ(String(identifier)).AND(AlbumTable.DeletedAt.IS_NULL())).
		LIMIT(1)
	dest := []model.AlbumTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil {
		return nil, err
	}
	if len(dest) == 0 {
		return nil, nil
	}
	return albumFromRow(&dest[0]), nil
}

// ErrAlbumNotFound means the album to add images to does not exist or has
// been deleted.
var ErrAlbumNotFound = errors.New("album not found")

// AddImagesToAlbum adds images to an album with their captions there, as
// addedById. Images already in the album, or repeated in entries, are left as
// they are, so adding is idempotent. New images get the album's next numbers
// in the order given, which puts them at its end. It returns how many images
// were newly added. Permission checks are the caller's job; see dm.Album.
func (repo *DBImageRepo) AddImagesToAlbum(albumId string, entries []dm.AlbumImageEntry, addedById string) (int, error) {
	if len(entries) == 0 {
		return 0, nil
	}
	parsedAlbumId, err := uuid.Parse(albumId)
	if err != nil {
		return 0, err
	}
	var addedBy *uuid.UUID
	if parsed, err := uuid.Parse(addedById); err == nil {
		addedBy = &parsed
	}
	rows := make([]model.AlbumImageTable, 0, len(entries))
	given := make(map[uuid.UUID]bool, len(entries))
	for _, entry := range entries {
		if utf8.RuneCountInString(entry.Caption) > dm.ImageMaxCaptionLength {
			return 0, ErrCaptionTooLong
		}
		imageId, err := uuid.Parse(entry.ImageId)
		if err != nil {
			return 0, err
		}
		if given[imageId] {
			continue
		}
		given[imageId] = true
		row := model.AlbumImageTable{AlbumID: parsedAlbumId, ImageID: imageId, AddedByID: addedBy}
		if entry.Caption != "" {
			caption := entry.Caption
			row.Caption = &caption
		}
		rows = append(rows, row)
	}
	return db.RunInTransaction(repo, func(txRepo *DBImageRepo) (int, error) {
		// Lock the album row until commit. Concurrent additions to the album
		// wait here, so they take numbers in the order they commit, and an
		// album page never sees a number appear below ones it already shows.
		var album model.AlbumTable
		err := SELECT(AlbumTable.NextImageNumber).
			FROM(AlbumTable).
			// A deleted album is checked under the lock: one deleted after
			// the caller looked it up must not take new images.
			WHERE(AlbumTable.ID.EQ(UUID(parsedAlbumId)).AND(AlbumTable.DeletedAt.IS_NULL())).
			FOR(UPDATE()).
			Query(txRepo.DB, &album)
		if errors.Is(err, qrm.ErrNoRows) {
			return 0, ErrAlbumNotFound
		}
		if err != nil {
			return 0, err
		}
		// With the lock held, nobody else can add these images meanwhile.
		ids := make([]Expression, len(rows))
		for i, row := range rows {
			ids[i] = UUID(row.ImageID)
		}
		var present []model.AlbumImageTable
		err = SELECT(AlbumImageTable.ImageID).
			FROM(AlbumImageTable).
			WHERE(AlbumImageTable.AlbumID.EQ(UUID(parsedAlbumId)).AND(AlbumImageTable.ImageID.IN(ids...))).
			Query(txRepo.DB, &present)
		if err != nil && !errors.Is(err, qrm.ErrNoRows) {
			return 0, err
		}
		inAlbum := make(map[uuid.UUID]bool, len(present))
		for _, row := range present {
			inAlbum[row.ImageID] = true
		}
		next := album.NextImageNumber
		newRows := make([]model.AlbumImageTable, 0, len(rows))
		for _, row := range rows {
			if inAlbum[row.ImageID] {
				continue
			}
			row.Number = next
			next++
			newRows = append(newRows, row)
		}
		if len(newRows) == 0 {
			return 0, nil
		}
		_, err = AlbumImageTable.INSERT(
			AlbumImageTable.AlbumID,
			AlbumImageTable.ImageID,
			AlbumImageTable.Caption,
			AlbumImageTable.AddedByID,
			AlbumImageTable.Number,
		).MODELS(newRows).Exec(txRepo.DB)
		if err != nil {
			return 0, err
		}
		_, err = AlbumTable.UPDATE(AlbumTable.NextImageNumber).
			SET(Int64(next)).
			WHERE(AlbumTable.ID.EQ(UUID(parsedAlbumId))).
			Exec(txRepo.DB)
		if err != nil {
			return 0, err
		}
		return len(newRows), nil
	})
}

// RemoveImagesFromAlbum removes images from an album. The images themselves
// are not touched. It returns how many images were in the album and removed.
func (repo *DBImageRepo) RemoveImagesFromAlbum(albumId string, imageIds []string) (int, error) {
	if len(imageIds) == 0 {
		return 0, nil
	}
	parsedAlbumId, err := uuid.Parse(albumId)
	if err != nil {
		return 0, err
	}
	ids := make([]Expression, len(imageIds))
	for i, id := range imageIds {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return 0, err
		}
		ids[i] = UUID(parsed)
	}
	stmt := AlbumImageTable.DELETE().WHERE(
		AlbumImageTable.AlbumID.EQ(UUID(parsedAlbumId)).AND(AlbumImageTable.ImageID.IN(ids...)),
	)
	result, err := stmt.Exec(repo.DB)
	if err != nil {
		return 0, err
	}
	removed, err := result.RowsAffected()
	return int(removed), err
}

// CreateAndSaveUploadedImageInAlbum stores a new upload and adds it to an
// album in one transaction, so an upload never ends up outside the album it
// was meant for.
func (repo *DBImageRepo) CreateAndSaveUploadedImageInAlbum(image *dm.Image, mimeType string, fileBytes []byte, storageDefinitionId string, saveFn SaveFunc, albumId string, caption string) (*dm.StoredImage, error) {
	return db.RunInTransaction(repo, func(txRepo *DBImageRepo) (*dm.StoredImage, error) {
		storedImage, err := txRepo.CreateAndSaveUploadedImage(image, mimeType, fileBytes, storageDefinitionId, saveFn)
		if err != nil {
			return nil, err
		}
		entry := dm.AlbumImageEntry{ImageId: storedImage.Image.Id, Caption: caption}
		if _, err := txRepo.AddImagesToAlbum(albumId, []dm.AlbumImageEntry{entry}, image.CreatedById); err != nil {
			return nil, err
		}
		return storedImage, nil
	})
}

type albumImageRow struct {
	model.AlbumImageTable
	Image model.ImageTable
	Total int64
}

// ListAlbumImages returns the album's live images in album order (by
// number, oldest first) and how many live images the album has. Deleted and
// expired images are left out, including expired ones the cleanup task has
// not deleted yet. A positive limit keeps the most recently added limit
// images (still returned oldest first), so a live view keeps showing new
// additions; 0 or less means no limit. The total counts every live image
// either way.
func (repo *DBImageRepo) ListAlbumImages(albumId string, limit int) ([]*dm.AlbumImage, int, error) {
	parsed, err := uuid.Parse(albumId)
	if err != nil {
		return nil, 0, err
	}
	// The window runs after WHERE and before LIMIT, so it counts every live
	// image even when only the newest are returned.
	total := COUNT(STAR).OVER().AS("albumImageRow.Total")
	stmt := SELECT(AlbumImageTable.AllColumns, ImageTable.AllColumns, total).
		FROM(AlbumImageTable.INNER_JOIN(ImageTable, ImageTable.ID.EQ(AlbumImageTable.ImageID))).
		WHERE(
			AlbumImageTable.AlbumID.EQ(UUID(parsed)).
				AND(ImageTable.DeletedAt.IS_NULL()).
				AND(ImageTable.ExpiresAt.IS_NULL().OR(ImageTable.ExpiresAt.GT(NOW()))),
		)
	if limit > 0 {
		stmt = stmt.ORDER_BY(AlbumImageTable.Number.DESC()).LIMIT(int64(limit))
	} else {
		stmt = stmt.ORDER_BY(AlbumImageTable.Number.ASC())
	}
	dest := []albumImageRow{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, 0, err
	}
	images := albumImagesFromRows(dest)
	if limit > 0 {
		slices.Reverse(images)
	}
	count := 0
	if len(dest) > 0 {
		count = int(dest[0].Total)
	}
	return images, count, nil
}

// ListAlbumImagesAfter returns the album's live images numbered above
// afterNumber, oldest first, and whether there are more than limit of them,
// in which case only the first limit are returned. It is what a live view
// polls: with nothing new it reads no image rows. Numbers are taken in
// commit order (see AddImagesToAlbum), so an image committed after a poll
// always gets a number above everything that poll could see.
func (repo *DBImageRepo) ListAlbumImagesAfter(albumId string, afterNumber int, limit int) ([]*dm.AlbumImage, bool, error) {
	parsed, err := uuid.Parse(albumId)
	if err != nil {
		return nil, false, err
	}
	stmt := SELECT(AlbumImageTable.AllColumns, ImageTable.AllColumns).
		FROM(AlbumImageTable.INNER_JOIN(ImageTable, ImageTable.ID.EQ(AlbumImageTable.ImageID))).
		WHERE(
			AlbumImageTable.AlbumID.EQ(UUID(parsed)).
				AND(AlbumImageTable.Number.GT(Int(int64(afterNumber)))).
				AND(ImageTable.DeletedAt.IS_NULL()).
				AND(ImageTable.ExpiresAt.IS_NULL().OR(ImageTable.ExpiresAt.GT(NOW()))),
		).
		ORDER_BY(AlbumImageTable.Number.ASC())
	if limit > 0 {
		// One more than asked, to tell whether there are more.
		stmt = stmt.LIMIT(int64(limit) + 1)
	}
	dest := []albumImageRow{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, false, err
	}
	more := limit > 0 && len(dest) > limit
	if more {
		dest = dest[:limit]
	}
	return albumImagesFromRows(dest), more, nil
}

func albumImagesFromRows(rows []albumImageRow) []*dm.AlbumImage {
	images := make([]*dm.AlbumImage, len(rows))
	for i := range rows {
		images[i] = &dm.AlbumImage{
			Image:   imageFromRow(&rows[i].Image),
			Caption: utils.SafeDeref(rows[i].Caption),
			AddedAt: rows[i].AddedAt,
			Number:  int(rows[i].Number),
		}
	}
	return images
}

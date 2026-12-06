//lint:file-ignore ST1001 Allow using dot imports following Jet's convention
package image

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"slices"
	"time"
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
	// The creator is gone when their organization user was deleted.
	createdById := ""
	if row.CreatedByID != nil {
		createdById = row.CreatedByID.String()
	}
	createdByAPIKeyId := ""
	if row.CreatedByAPIKeyID != nil {
		createdByAPIKeyId = row.CreatedByAPIKeyID.String()
	}
	return &dm.Album{
		Id:                row.ID.String(),
		Identifier:        row.Identifier,
		Title:             row.Title,
		CreatedById:       createdById,
		CreatedByAPIKeyId: createdByAPIKeyId,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}
}

// CreateAlbum creates an album owned by createdById. Albums always have an
// owner, since only the owner may add images to them.
func (repo *DBImageRepo) CreateAlbum(title string, createdById string) (*dm.Album, error) {
	return repo.CreateAlbumWithAPIKey(title, createdById, "")
}

// CreateAlbumWithAPIKey creates an album owned by createdById, recording
// apiKeyId (or "" for none) as the key it was created with, which decides
// whether an upload-only key may upload into it.
func (repo *DBImageRepo) CreateAlbumWithAPIKey(title string, createdById string, apiKeyId string) (*dm.Album, error) {
	if utf8.RuneCountInString(title) > dm.AlbumMaxTitleLength {
		return nil, ErrAlbumTitleTooLong
	}
	ownerId, err := uuid.Parse(createdById)
	if err != nil {
		return nil, ErrAlbumOwnerRequired
	}
	var keyId *uuid.UUID
	if apiKeyId != "" {
		parsed, err := uuid.Parse(apiKeyId)
		if err != nil {
			return nil, err
		}
		keyId = &parsed
	}
	identifier, err := newAlbumIdentifier()
	if err != nil {
		return nil, err
	}
	stmt := AlbumTable.INSERT(
		AlbumTable.Identifier,
		AlbumTable.Title,
		AlbumTable.CreatedByID,
		AlbumTable.CreatedByAPIKeyID,
	).MODEL(model.AlbumTable{
		Identifier:        identifier,
		Title:             title,
		CreatedByID:       &ownerId,
		CreatedByAPIKeyID: keyId,
	}).RETURNING(AlbumTable.AllColumns)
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
// beforeImageId, when not "", links the new image as the "after" of that
// image (RelationshipTypeBefore); the caller checks it is a live image in
// the album (see LiveAlbumImageIds).
func (repo *DBImageRepo) CreateAndSaveUploadedImageInAlbum(image *dm.Image, mimeType string, fileBytes []byte, storageDefinitionId string, saveFn SaveFunc, albumId string, caption string, beforeImageId string) (*dm.StoredImage, error) {
	var beforeId uuid.UUID
	if beforeImageId != "" {
		parsed, err := uuid.Parse(beforeImageId)
		if err != nil {
			return nil, err
		}
		beforeId = parsed
	}
	return db.RunInTransaction(repo, func(txRepo *DBImageRepo) (*dm.StoredImage, error) {
		storedImage, err := txRepo.CreateAndSaveUploadedImage(image, mimeType, fileBytes, storageDefinitionId, saveFn)
		if err != nil {
			return nil, err
		}
		entry := dm.AlbumImageEntry{ImageId: storedImage.Image.Id, Caption: caption}
		if _, err := txRepo.AddImagesToAlbum(albumId, []dm.AlbumImageEntry{entry}, image.CreatedById); err != nil {
			return nil, err
		}
		if beforeImageId != "" {
			// A new image has no children, so this cannot form a cycle.
			stmt := ImageParentTable.INSERT(
				ImageParentTable.ImageID,
				ImageParentTable.ParentImageID,
				ImageParentTable.RelationshipType,
			).VALUES(
				UUID(uuid.MustParse(storedImage.Image.Id)),
				UUID(beforeId),
				RelationshipTypeBefore,
			)
			if _, err := stmt.Exec(txRepo.DB); err != nil {
				return nil, err
			}
		}
		return storedImage, nil
	})
}

// LiveAlbumImageIds returns which of imageIds are live (not deleted or
// expired) images in the album. Ids that are not UUIDs are not.
func (repo *DBImageRepo) LiveAlbumImageIds(albumId string, imageIds []string) (map[string]bool, error) {
	result := make(map[string]bool, len(imageIds))
	parsedAlbumId, err := uuid.Parse(albumId)
	if err != nil {
		return result, nil
	}
	ids := make([]Expression, 0, len(imageIds))
	for _, id := range imageIds {
		if parsed, err := uuid.Parse(id); err == nil {
			ids = append(ids, UUID(parsed))
		}
	}
	if len(ids) == 0 {
		return result, nil
	}
	stmt := SELECT(AlbumImageTable.AlbumID, AlbumImageTable.ImageID).
		FROM(AlbumImageTable.INNER_JOIN(ImageTable, ImageTable.ID.EQ(AlbumImageTable.ImageID))).
		WHERE(
			AlbumImageTable.AlbumID.EQ(UUID(parsedAlbumId)).
				AND(AlbumImageTable.ImageID.IN(ids...)).
				AND(ImageTable.DeletedAt.IS_NULL()).
				AND(ImageTable.ExpiresAt.IS_NULL().OR(ImageTable.ExpiresAt.GT(NOW()))),
		)
	dest := []model.AlbumImageTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, err
	}
	for _, row := range dest {
		// Keyed by the canonical form, as image ids are everywhere else.
		result[row.ImageID.String()] = true
	}
	return result, nil
}

// attachBeforeNumbers sets BeforeNumber on the album's images: the number
// in the album of the live image each is the "after" of. A link to an image
// outside the album, or no longer live, is left out, so an album page never
// shows anything but its own images.
func (repo *DBImageRepo) attachBeforeNumbers(albumId uuid.UUID, images []*dm.AlbumImage) error {
	if len(images) == 0 {
		return nil
	}
	ids := make([]Expression, len(images))
	for i, img := range images {
		ids[i] = UUID(uuid.MustParse(img.Image.Id))
	}
	beforeImage := ImageTable.AS("before_image")
	stmt := SELECT(ImageParentTable.ID, ImageParentTable.ImageID, AlbumImageTable.AlbumID, AlbumImageTable.ImageID, AlbumImageTable.Number).
		FROM(ImageParentTable.
			INNER_JOIN(AlbumImageTable, AlbumImageTable.ImageID.EQ(ImageParentTable.ParentImageID).
				AND(AlbumImageTable.AlbumID.EQ(UUID(albumId)))).
			INNER_JOIN(beforeImage, beforeImage.ID.EQ(ImageParentTable.ParentImageID))).
		WHERE(
			ImageParentTable.ImageID.IN(ids...).
				AND(ImageParentTable.RelationshipType.EQ(String(RelationshipTypeBefore))).
				AND(beforeImage.DeletedAt.IS_NULL()).
				AND(beforeImage.ExpiresAt.IS_NULL().OR(beforeImage.ExpiresAt.GT(NOW()))),
		).
		ORDER_BY(AlbumImageTable.Number.ASC())
	dest := []struct {
		ImageParentTable model.ImageParentTable
		AlbumImageTable  model.AlbumImageTable
	}{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return err
	}
	before := make(map[string]int, len(dest))
	for _, row := range dest {
		id := row.ImageParentTable.ImageID.String()
		if _, seen := before[id]; !seen {
			before[id] = int(row.AlbumImageTable.Number)
		}
	}
	for _, img := range images {
		img.BeforeNumber = before[img.Image.Id]
	}
	return nil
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
	if err := repo.attachBeforeNumbers(parsed, images); err != nil {
		return nil, 0, err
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
	images := albumImagesFromRows(dest)
	if err := repo.attachBeforeNumbers(parsed, images); err != nil {
		return nil, false, err
	}
	return images, more, nil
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

// GetAlbumById returns the live album with the given internal id, or nil if
// there is none.
func (repo *DBImageRepo) GetAlbumById(id string) (*dm.Album, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return nil, nil
	}
	stmt := AlbumTable.
		SELECT(AlbumTable.AllColumns).
		FROM(AlbumTable).
		WHERE(AlbumTable.ID.EQ(UUID(parsed)).AND(AlbumTable.DeletedAt.IS_NULL())).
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

// AlbumCursor marks a place in ListAlbums' order, newest first: the
// creation time and id of the last album of the previous page.
type AlbumCursor struct {
	CreatedAt time.Time
	Id        string
}

// ListAlbumsFilters selects albums for ListAlbums and CountAlbums.
type ListAlbumsFilters struct {
	// CreatedById limits the list to one owner's albums; empty for all.
	CreatedById string
}

func (f ListAlbumsFilters) condition() (BoolExpression, error) {
	condition := AlbumTable.DeletedAt.IS_NULL()
	if f.CreatedById != "" {
		owner, err := uuid.Parse(f.CreatedById)
		if err != nil {
			return nil, err
		}
		condition = condition.AND(AlbumTable.CreatedByID.EQ(UUID(owner)))
	}
	return condition, nil
}

// ListAlbums returns live albums, newest first, after the cursor if one is
// given, and whether there are more than limit of them.
func (repo *DBImageRepo) ListAlbums(filters ListAlbumsFilters, after *AlbumCursor, limit int) ([]*dm.Album, bool, error) {
	condition, err := filters.condition()
	if err != nil {
		return nil, false, err
	}
	if after != nil {
		afterId, err := uuid.Parse(after.Id)
		if err != nil {
			return nil, false, err
		}
		at := TimestampzT(after.CreatedAt)
		condition = condition.AND(
			AlbumTable.CreatedAt.LT(at).OR(AlbumTable.CreatedAt.EQ(at).AND(AlbumTable.ID.LT(UUID(afterId)))),
		)
	}
	stmt := AlbumTable.
		SELECT(AlbumTable.AllColumns).
		FROM(AlbumTable).
		WHERE(condition).
		ORDER_BY(AlbumTable.CreatedAt.DESC(), AlbumTable.ID.DESC()).
		LIMIT(int64(limit) + 1)
	dest := []model.AlbumTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, false, err
	}
	more := len(dest) > limit
	if more {
		dest = dest[:limit]
	}
	albums := make([]*dm.Album, len(dest))
	for i := range dest {
		albums[i] = albumFromRow(&dest[i])
	}
	return albums, more, nil
}

// CountAlbums counts the live albums ListAlbums lists with these filters.
func (repo *DBImageRepo) CountAlbums(filters ListAlbumsFilters) (int, error) {
	condition, err := filters.condition()
	if err != nil {
		return 0, err
	}
	var dest struct {
		Count int64 `alias:"count"`
	}
	if err := SELECT(COUNT(STAR).AS("count")).FROM(AlbumTable).WHERE(condition).Query(repo.DB, &dest); err != nil {
		return 0, err
	}
	return int(dest.Count), nil
}

// CountAlbumImages counts the live images in each of the given albums, by
// album id. Albums without live images are left out of the map.
func (repo *DBImageRepo) CountAlbumImages(albumIds []string) (map[string]int, error) {
	counts := make(map[string]int, len(albumIds))
	if len(albumIds) == 0 {
		return counts, nil
	}
	ids := make([]Expression, len(albumIds))
	for i, id := range albumIds {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return nil, err
		}
		ids[i] = UUID(parsed)
	}
	stmt := SELECT(AlbumImageTable.AlbumID.AS("album_count.album_id"), COUNT(STAR).AS("album_count.count")).
		FROM(AlbumImageTable.INNER_JOIN(ImageTable, ImageTable.ID.EQ(AlbumImageTable.ImageID))).
		WHERE(
			AlbumImageTable.AlbumID.IN(ids...).
				AND(ImageTable.DeletedAt.IS_NULL()).
				AND(ImageTable.ExpiresAt.IS_NULL().OR(ImageTable.ExpiresAt.GT(NOW()))),
		).
		GROUP_BY(AlbumImageTable.AlbumID)
	var dest []struct {
		AlbumID uuid.UUID `alias:"album_count.album_id"`
		Count   int64     `alias:"album_count.count"`
	}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, err
	}
	for _, row := range dest {
		counts[row.AlbumID.String()] = int(row.Count)
	}
	return counts, nil
}

// UpdateAlbumTitle renames a live album and returns it, or nil if there is
// no such album. Permission checks are the caller's job; see dm.Album.
func (repo *DBImageRepo) UpdateAlbumTitle(albumId string, title string) (*dm.Album, error) {
	if utf8.RuneCountInString(title) > dm.AlbumMaxTitleLength {
		return nil, ErrAlbumTitleTooLong
	}
	parsed, err := uuid.Parse(albumId)
	if err != nil {
		return nil, nil
	}
	stmt := AlbumTable.
		UPDATE(AlbumTable.Title, AlbumTable.UpdatedAt).
		SET(String(title), NOW()).
		WHERE(AlbumTable.ID.EQ(UUID(parsed)).AND(AlbumTable.DeletedAt.IS_NULL())).
		RETURNING(AlbumTable.AllColumns)
	dest := []model.AlbumTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, err
	}
	if len(dest) == 0 {
		return nil, nil
	}
	return albumFromRow(&dest[0]), nil
}

// DeleteAlbum soft-deletes a live album: its page and API calls stop
// working, and its images are kept. It reports whether there was such an
// album. Permission checks are the caller's job; see dm.Album.
func (repo *DBImageRepo) DeleteAlbum(albumId string) (bool, error) {
	parsed, err := uuid.Parse(albumId)
	if err != nil {
		return false, nil
	}
	result, err := AlbumTable.
		UPDATE(AlbumTable.DeletedAt, AlbumTable.UpdatedAt).
		SET(NOW(), NOW()).
		WHERE(AlbumTable.ID.EQ(UUID(parsed)).AND(AlbumTable.DeletedAt.IS_NULL())).
		Exec(repo.DB)
	if err != nil {
		return false, err
	}
	deleted, err := result.RowsAffected()
	return deleted > 0, err
}

// UpdateAlbumImageCaption sets an image's caption in an album ("" for none)
// and returns the image's updated place there, or nil when the album is
// deleted, the image is deleted, or the image is not in the album; nothing
// is changed then. Permission checks are the caller's job; see dm.Album.
func (repo *DBImageRepo) UpdateAlbumImageCaption(albumId string, imageId string, caption string) (*dm.AlbumImage, error) {
	if utf8.RuneCountInString(caption) > dm.ImageMaxCaptionLength {
		return nil, ErrCaptionTooLong
	}
	parsedAlbum, err := uuid.Parse(albumId)
	if err != nil {
		return nil, nil
	}
	parsedImage, err := uuid.Parse(imageId)
	if err != nil {
		return nil, nil
	}
	img, err := repo.GetImageById(imageId)
	if errors.Is(err, qrm.ErrNoRows) || (err == nil && img == nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var value Expression = NULL
	if caption != "" {
		value = String(caption)
	}
	// The album and image are checked again here, so a delete that commits
	// after the checks above still prevents the change.
	stmt := AlbumImageTable.
		UPDATE(AlbumImageTable.Caption).
		SET(value).
		WHERE(
			AlbumImageTable.AlbumID.EQ(UUID(parsedAlbum)).
				AND(AlbumImageTable.ImageID.EQ(UUID(parsedImage))).
				AND(EXISTS(
					SELECT(AlbumTable.ID).FROM(AlbumTable).
						WHERE(AlbumTable.ID.EQ(UUID(parsedAlbum)).AND(AlbumTable.DeletedAt.IS_NULL())),
				)).
				AND(EXISTS(
					SELECT(ImageTable.ID).FROM(ImageTable).
						WHERE(ImageTable.ID.EQ(UUID(parsedImage)).AND(ImageTable.DeletedAt.IS_NULL())),
				)),
		).
		RETURNING(AlbumImageTable.AllColumns)
	dest := []model.AlbumImageTable{}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, err
	}
	if len(dest) == 0 {
		return nil, nil
	}
	return &dm.AlbumImage{
		Image:   img,
		Caption: utils.SafeDeref(dest[0].Caption),
		AddedAt: dest[0].AddedAt,
		Number:  int(dest[0].Number),
	}, nil
}

// ListImageAlbums returns the live albums an image is in, in the order it
// was added to them, with its caption and number in each.
func (repo *DBImageRepo) ListImageAlbums(imageId string) ([]*dm.AlbumMembership, error) {
	parsed, err := uuid.Parse(imageId)
	if err != nil {
		return nil, nil
	}
	stmt := SELECT(AlbumImageTable.AllColumns, AlbumTable.AllColumns).
		FROM(AlbumImageTable.INNER_JOIN(AlbumTable, AlbumTable.ID.EQ(AlbumImageTable.AlbumID))).
		WHERE(AlbumImageTable.ImageID.EQ(UUID(parsed)).AND(AlbumTable.DeletedAt.IS_NULL())).
		ORDER_BY(AlbumImageTable.AddedAt.ASC())
	var dest []struct {
		model.AlbumImageTable
		Album model.AlbumTable
	}
	if err := stmt.Query(repo.DB, &dest); err != nil && !errors.Is(err, qrm.ErrNoRows) {
		return nil, err
	}
	memberships := make([]*dm.AlbumMembership, len(dest))
	for i := range dest {
		memberships[i] = &dm.AlbumMembership{
			Album:   albumFromRow(&dest[i].Album),
			Caption: utils.SafeDeref(dest[i].Caption),
			AddedAt: dest[i].AddedAt,
			Number:  int(dest[i].Number),
		}
	}
	return memberships, nil
}

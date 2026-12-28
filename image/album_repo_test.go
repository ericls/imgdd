package image_test

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ericls/imgdd/db"
	dm "github.com/ericls/imgdd/domainmodels"
	"github.com/ericls/imgdd/identity"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/storage"
	"github.com/ericls/imgdd/test_support"
	"github.com/ericls/imgdd/utils"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAlbumRepo(t *testing.T) {
	dbConf := TestServiceMan.GetDBConfig()
	test_support.ResetDatabase(dbConf)
	conn := db.GetConnection(dbConf)
	imageRepo := image.NewDBImageRepo(conn)
	identityRepo := identity.NewDBIdentityRepo(conn)

	owner, err := identityRepo.CreateUserWithOrganization("album-owner@home.arpa", "album-org", "password")
	if err != nil {
		t.Fatal(err)
	}

	createImage := func() *dm.Image {
		t.Helper()
		id := uuid.New().String()
		img, err := imageRepo.CreateImage(&dm.Image{
			Identifier:  id,
			Name:        id + ".png",
			MIMEType:    "image/png",
			CreatedById: owner.Id,
		})
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	addToAlbum := func(album *dm.Album, img *dm.Image, caption string) {
		t.Helper()
		added, err := imageRepo.AddImagesToAlbum(album.Id, []dm.AlbumImageEntry{{ImageId: img.Id, Caption: caption}}, owner.Id)
		if err != nil {
			t.Fatal(err)
		}
		if added != 1 {
			t.Fatalf("expected 1 image added, got %d", added)
		}
	}
	listIds := func(album *dm.Album, limit int) ([]string, []string) {
		t.Helper()
		images, _, err := imageRepo.ListAlbumImages(album.Id, limit)
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]string, len(images))
		captions := make([]string, len(images))
		for i, img := range images {
			ids[i] = img.Image.Id
			captions[i] = img.Caption
		}
		return ids, captions
	}
	newAlbum := func(title string) *dm.Album {
		t.Helper()
		album, err := imageRepo.CreateAlbum(title, owner.Id)
		if err != nil {
			t.Fatal(err)
		}
		return album
	}

	t.Run("create and get", func(t *testing.T) {
		album, err := imageRepo.CreateAlbum("Fix login layout", owner.Id)
		if err != nil {
			t.Fatal(err)
		}
		if len(album.Identifier) != 22 || strings.ContainsAny(album.Identifier, "+/=") {
			t.Errorf("identifier should be 22 URL-safe chars, got %q", album.Identifier)
		}
		if album.Title != "Fix login layout" || album.CreatedById != owner.Id {
			t.Errorf("unexpected album %+v", album)
		}
		got, err := imageRepo.GetAlbumByIdentifier(album.Identifier)
		if err != nil || got == nil || got.Id != album.Id {
			t.Fatalf("GetAlbumByIdentifier = %+v, %v", got, err)
		}

		other, err := imageRepo.CreateAlbum("", owner.Id)
		if err != nil {
			t.Fatal(err)
		}
		if other.Identifier == album.Identifier {
			t.Error("identifiers should be unique")
		}
	})

	t.Run("unknown or deleted album is nil", func(t *testing.T) {
		for _, identifier := range []string{"", "does-not-exist"} {
			got, err := imageRepo.GetAlbumByIdentifier(identifier)
			if err != nil || got != nil {
				t.Errorf("GetAlbumByIdentifier(%q) = %+v, %v; want nil, nil", identifier, got, err)
			}
		}
		album, err := imageRepo.CreateAlbum("deleted", owner.Id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Exec(`UPDATE album_table SET deleted_at = now() WHERE id = $1`, album.Id); err != nil {
			t.Fatal(err)
		}
		got, err := imageRepo.GetAlbumByIdentifier(album.Identifier)
		if err != nil || got != nil {
			t.Errorf("deleted album should not be returned, got %+v, %v", got, err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		if _, err := imageRepo.CreateAlbum("no owner", ""); err != image.ErrAlbumOwnerRequired {
			t.Errorf("expected ErrAlbumOwnerRequired, got %v", err)
		}
		if _, err := imageRepo.CreateAlbum(strings.Repeat("a", dm.AlbumMaxTitleLength+1), owner.Id); err != image.ErrAlbumTitleTooLong {
			t.Errorf("expected ErrAlbumTitleTooLong, got %v", err)
		}
		// The limit is in characters, not bytes.
		if _, err := imageRepo.CreateAlbum(strings.Repeat("界", dm.AlbumMaxTitleLength), owner.Id); err != nil {
			t.Errorf("max-length multi-byte title should be accepted, got %v", err)
		}
	})

	t.Run("an image can be in several albums with a caption in each", func(t *testing.T) {
		run := newAlbum("run")
		showcase := newAlbum("showcase")
		shot := createImage()
		addToAlbum(run, shot, "step 3: button still wraps")
		addToAlbum(showcase, shot, "")

		ids, captions := listIds(run, 0)
		require.Equal(t, []string{shot.Id}, ids)
		require.Equal(t, []string{"step 3: button still wraps"}, captions)
		ids, captions = listIds(showcase, 0)
		require.Equal(t, []string{shot.Id}, ids)
		require.Equal(t, []string{""}, captions)
	})

	t.Run("adding is idempotent and keeps the first caption", func(t *testing.T) {
		album := newAlbum("idempotent")
		shot := createImage()
		addToAlbum(album, shot, "first")
		added, err := imageRepo.AddImagesToAlbum(album.Id, []dm.AlbumImageEntry{{ImageId: shot.Id, Caption: "second"}}, owner.Id)
		require.NoError(t, err)
		require.Equal(t, 0, added)
		_, captions := listIds(album, 0)
		require.Equal(t, []string{"first"}, captions)

		_, err = imageRepo.AddImagesToAlbum(album.Id, []dm.AlbumImageEntry{{ImageId: shot.Id, Caption: strings.Repeat("a", dm.ImageMaxCaptionLength+1)}}, owner.Id)
		require.ErrorIs(t, err, image.ErrCaptionTooLong)
	})

	t.Run("albums list images in the order they were added", func(t *testing.T) {
		album := newAlbum("order")
		older := createImage()
		newer := createImage()
		addToAlbum(album, newer, "")
		addToAlbum(album, older, "")
		ids, _ := listIds(album, 0)
		require.Equal(t, []string{newer.Id, older.Id}, ids)
	})

	t.Run("images added in one call keep the order they were given in", func(t *testing.T) {
		album := newAlbum("one call")
		entries := make([]dm.AlbumImageEntry, 20)
		want := make([]string, len(entries))
		for i := range entries {
			img := createImage()
			entries[i] = dm.AlbumImageEntry{ImageId: img.Id}
			want[i] = img.Id
		}
		added, err := imageRepo.AddImagesToAlbum(album.Id, entries, owner.Id)
		require.NoError(t, err)
		require.Equal(t, len(entries), added)
		ids, _ := listIds(album, 0)
		require.Equal(t, want, ids)
		newest, _ := listIds(album, 5)
		require.Equal(t, want[15:], newest)
	})

	t.Run("removing leaves the image and its other albums alone", func(t *testing.T) {
		album := newAlbum("remove")
		other := newAlbum("keep")
		shot := createImage()
		kept := createImage()
		addToAlbum(album, shot, "")
		addToAlbum(album, kept, "")
		addToAlbum(other, shot, "")

		removed, err := imageRepo.RemoveImagesFromAlbum(album.Id, []string{shot.Id, uuid.New().String()})
		require.NoError(t, err)
		require.Equal(t, 1, removed)
		ids, _ := listIds(album, 0)
		require.Equal(t, []string{kept.Id}, ids)
		ids, _ = listIds(other, 0)
		require.Equal(t, []string{shot.Id}, ids)
		stillThere, err := imageRepo.GetImageById(shot.Id)
		require.NoError(t, err)
		require.NotNil(t, stillThere)
	})

	t.Run("uploading into an album is atomic", func(t *testing.T) {
		album := newAlbum("upload")
		storageDef, err := storage.NewDBStorageDefRepo(conn).CreateStorageDefinition("fs", `{"mediaRoot":"/nonexistent"}`, "album-upload", true, 1)
		require.NoError(t, err)
		storageDefId := storageDef.Id
		newUpload := func() *dm.Image {
			id := uuid.New().String()
			return &dm.Image{Identifier: id, Name: id + ".png", MIMEType: "image/png", CreatedById: owner.Id}
		}
		ok := func(utils.SeekerReader, string, string) error { return nil }
		stored, err := imageRepo.CreateAndSaveUploadedImageInAlbum(newUpload(), "image/png", []byte("png"), storageDefId, ok, album.Id, "uploaded", "")
		require.NoError(t, err)
		ids, captions := listIds(album, 0)
		require.Equal(t, []string{stored.Image.Id}, ids)
		require.Equal(t, []string{"uploaded"}, captions)

		failing := func(utils.SeekerReader, string, string) error { return errors.New("storage is down") }
		failed := newUpload()
		_, err = imageRepo.CreateAndSaveUploadedImageInAlbum(failed, "image/png", []byte("png"), storageDefId, failing, album.Id, "", "")
		require.Error(t, err)
		ids, _ = listIds(album, 0)
		require.Equal(t, []string{stored.Image.Id}, ids)

		// A failure adding to the album rolls back the image too.
		before, err := imageRepo.CountImages(&image.ListImagesFilters{})
		require.NoError(t, err)
		_, err = imageRepo.CreateAndSaveUploadedImageInAlbum(newUpload(), "image/png", []byte("png"), storageDefId, ok, uuid.New().String(), "", "")
		require.Error(t, err)
		after, err := imageRepo.CountImages(&image.ListImagesFilters{})
		require.NoError(t, err)
		require.Equal(t, before, after)
	})

	t.Run("before and after links", func(t *testing.T) {
		album := newAlbum("before and after")
		otherAlbum := newAlbum("elsewhere")
		storageDef, err := storage.NewDBStorageDefRepo(conn).CreateStorageDefinition("fs", `{"mediaRoot":"/nonexistent"}`, "album-before", true, 1)
		require.NoError(t, err)
		ok := func(utils.SeekerReader, string, string) error { return nil }
		upload := func(album *dm.Album, beforeId string) *dm.Image {
			t.Helper()
			id := uuid.New().String()
			stored, err := imageRepo.CreateAndSaveUploadedImageInAlbum(
				&dm.Image{Identifier: id, Name: id + ".png", MIMEType: "image/png", CreatedById: owner.Id},
				"image/png", []byte("png"), storageDef.Id, ok, album.Id, "", beforeId,
			)
			require.NoError(t, err)
			return stored.Image
		}
		beforeNumbers := func(album *dm.Album) map[int]int {
			t.Helper()
			images, _, err := imageRepo.ListAlbumImages(album.Id, 0)
			require.NoError(t, err)
			result := map[int]int{}
			for _, img := range images {
				result[img.Number] = img.BeforeNumber
			}
			after, _, err := imageRepo.ListAlbumImagesAfter(album.Id, 0, 0)
			require.NoError(t, err)
			require.Len(t, after, len(images))
			for _, img := range after {
				require.Equal(t, result[img.Number], img.BeforeNumber)
			}
			return result
		}

		before := upload(album, "")
		after := upload(album, before.Id)
		again := upload(album, before.Id)
		require.Equal(t, map[int]int{1: 0, 2: 1, 3: 1}, beforeNumbers(album))

		live, err := imageRepo.LiveAlbumImageIds(album.Id, []string{before.Id, after.Id, uuid.New().String(), "nope"})
		require.NoError(t, err)
		require.Equal(t, map[string]bool{before.Id: true, after.Id: true}, live)

		// The link shows only in albums that hold the before image too.
		addToAlbum(otherAlbum, after, "")
		require.Equal(t, map[int]int{1: 0}, beforeNumbers(otherAlbum))
		addToAlbum(otherAlbum, before, "")
		require.Equal(t, map[int]int{1: 2, 2: 0}, beforeNumbers(otherAlbum))

		// A link is not an edit: it does not keep either image from being
		// deleted.
		relRepo := image.NewDBImageRelationshipRepo(conn)
		for _, img := range []*dm.Image{before, after} {
			has, err := relRepo.HasRelationships(img.Id)
			require.NoError(t, err)
			require.False(t, has)
		}

		// Once the before image is gone, so is the link.
		_, err = imageRepo.RemoveImagesFromAlbum(otherAlbum.Id, []string{before.Id})
		require.NoError(t, err)
		require.Equal(t, map[int]int{1: 0}, beforeNumbers(otherAlbum))
		past := time.Now().Add(-time.Minute)
		_, err = imageRepo.SetImagesExpiration([]string{before.Id}, &past)
		require.NoError(t, err)
		require.Equal(t, map[int]int{2: 0, 3: 0}, beforeNumbers(album))
		require.NoError(t, imageRepo.DeleteImageById(again.Id))
		require.Equal(t, map[int]int{2: 0}, beforeNumbers(album))
	})

	t.Run("a rolled back upload's file can be deleted", func(t *testing.T) {
		album := newAlbum("rollback")
		storageDef, err := storage.NewDBStorageDefRepo(conn).CreateStorageDefinition("fs", `{"mediaRoot":"/nonexistent"}`, "album-rollback", true, 1)
		require.NoError(t, err)
		newUpload := func() *dm.Image {
			id := uuid.New().String()
			return &dm.Image{Identifier: id, Name: id + ".png", MIMEType: "image/png", CreatedById: owner.Id}
		}
		stored := map[string]bool{}
		save := func(_ utils.SeekerReader, filename string, _ string) error {
			stored[filename] = true
			return nil
		}
		remove := func(filename string) error {
			delete(stored, filename)
			return nil
		}

		// The album step fails after the file was stored: the transaction
		// rolls back, and the file is deleted.
		saves := image.NewSaveTracker(save, remove)
		_, err = imageRepo.CreateAndSaveUploadedImageInAlbum(newUpload(), "image/png", []byte("png"), storageDef.Id, saves.Save, uuid.New().String(), "", "")
		require.ErrorIs(t, err, image.ErrAlbumNotFound)
		require.Len(t, stored, 1)
		deleted, err := saves.DeleteSavedAfter(err)
		require.NoError(t, err)
		require.True(t, deleted)
		require.Empty(t, stored)

		// A successful upload keeps its file.
		saves = image.NewSaveTracker(save, remove)
		result, err := imageRepo.CreateAndSaveUploadedImageInAlbum(newUpload(), "image/png", []byte("png"), storageDef.Id, saves.Save, album.Id, "", "")
		require.NoError(t, err)
		deleted, err = saves.DeleteSavedAfter(err)
		require.NoError(t, err)
		require.False(t, deleted)
		require.Equal(t, map[string]bool{result.FileIdentifier: true}, stored)
	})

	t.Run("list album images", func(t *testing.T) {
		album := newAlbum("listing")
		otherAlbum := newAlbum("other")
		first := createImage()
		deleted := createImage()
		expired := createImage()
		expiresLater := createImage()
		last := createImage()
		for _, img := range []*dm.Image{first, deleted, expired, expiresLater, last} {
			addToAlbum(album, img, "")
		}
		addToAlbum(otherAlbum, createImage(), "")
		createImage()

		require.NoError(t, imageRepo.DeleteImageById(deleted.Id))
		past := time.Now().Add(-time.Minute)
		_, err := imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
		require.NoError(t, err)
		future := time.Now().Add(time.Hour)
		_, err = imageRepo.SetImagesExpiration([]string{expiresLater.Id}, &future)
		require.NoError(t, err)

		ids, _ := listIds(album, 0)
		require.Equal(t, []string{first.Id, expiresLater.Id, last.Id}, ids)
		// A limit keeps the most recently added images, oldest first.
		ids, _ = listIds(album, 2)
		require.Equal(t, []string{expiresLater.Id, last.Id}, ids)

		// Numbers never change: deleted and expired images leave gaps. The
		// total counts the live images, with or without a limit.
		numbers := func(limit int) ([]int, int) {
			images, total, err := imageRepo.ListAlbumImages(album.Id, limit)
			require.NoError(t, err)
			out := make([]int, len(images))
			for i, img := range images {
				out[i] = img.Number
			}
			return out, total
		}
		got, total := numbers(0)
		require.Equal(t, []int{1, 4, 5}, got)
		require.Equal(t, 3, total)
		got, total = numbers(2)
		require.Equal(t, []int{4, 5}, got)
		require.Equal(t, 3, total)

		empty := newAlbum("empty")
		images, total, err := imageRepo.ListAlbumImages(empty.Id, 10)
		require.NoError(t, err)
		require.Empty(t, images)
		require.Zero(t, total)

		// Listing after a number returns the live images numbered above it,
		// oldest first, and whether a limit left some out.
		after := func(number int, limit int) ([]int, bool) {
			images, more, err := imageRepo.ListAlbumImagesAfter(album.Id, number, limit)
			require.NoError(t, err)
			out := make([]int, len(images))
			for i, img := range images {
				out[i] = img.Number
			}
			return out, more
		}
		got, more := after(0, 0)
		require.Equal(t, []int{1, 4, 5}, got)
		require.False(t, more)
		got, more = after(1, 10)
		require.Equal(t, []int{4, 5}, got)
		require.False(t, more)
		got, more = after(0, 2)
		require.Equal(t, []int{1, 4}, got)
		require.True(t, more)
		got, more = after(4, 1)
		require.Equal(t, []int{5}, got)
		require.False(t, more)
		got, more = after(5, 10)
		require.Empty(t, got)
		require.False(t, more)
		images, more, err = imageRepo.ListAlbumImagesAfter(empty.Id, 0, 10)
		require.NoError(t, err)
		require.Empty(t, images)
		require.False(t, more)
	})

	t.Run("numbers are not reused after a removal", func(t *testing.T) {
		album := newAlbum("gaps")
		a, b, c := createImage(), createImage(), createImage()
		addToAlbum(album, a, "")
		addToAlbum(album, b, "")
		_, err := imageRepo.RemoveImagesFromAlbum(album.Id, []string{b.Id})
		require.NoError(t, err)
		addToAlbum(album, c, "")
		// Adding b again gives it a new number at the end.
		addToAlbum(album, b, "")
		images, _, err := imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		got := map[string]int{}
		for _, img := range images {
			got[img.Image.Id] = img.Number
		}
		require.Equal(t, map[string]int{a.Id: 1, c.Id: 3, b.Id: 4}, got)
	})

	t.Run("concurrent additions get distinct numbers in commit order", func(t *testing.T) {
		album := newAlbum("concurrent")
		const n = 20
		imgs := make([]*dm.Image, n)
		for i := range imgs {
			imgs[i] = createImage()
		}
		var wg sync.WaitGroup
		errs := make(chan error, n)
		for _, img := range imgs {
			wg.Add(1)
			go func(img *dm.Image) {
				defer wg.Done()
				_, err := imageRepo.AddImagesToAlbum(album.Id, []dm.AlbumImageEntry{{ImageId: img.Id}}, owner.Id)
				errs <- err
			}(img)
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			require.NoError(t, err)
		}
		images, total, err := imageRepo.ListAlbumImages(album.Id, 0)
		require.NoError(t, err)
		require.Equal(t, n, total)
		for i, img := range images {
			require.Equal(t, i+1, img.Number)
		}
	})

	t.Run("adding to a missing album fails", func(t *testing.T) {
		_, err := imageRepo.AddImagesToAlbum(uuid.New().String(), []dm.AlbumImageEntry{{ImageId: createImage().Id}}, owner.Id)
		require.ErrorIs(t, err, image.ErrAlbumNotFound)
	})

	t.Run("adding to a deleted album fails", func(t *testing.T) {
		album, err := imageRepo.CreateAlbum("deleted", owner.Id)
		require.NoError(t, err)
		_, err = conn.Exec("UPDATE album_table SET deleted_at = now() WHERE id = $1", album.Id)
		require.NoError(t, err)
		_, err = imageRepo.AddImagesToAlbum(album.Id, []dm.AlbumImageEntry{{ImageId: createImage().Id}}, owner.Id)
		require.ErrorIs(t, err, image.ErrAlbumNotFound)
	})

	t.Run("get album by id", func(t *testing.T) {
		album, err := imageRepo.CreateAlbum("by id", owner.Id)
		require.NoError(t, err)
		got, err := imageRepo.GetAlbumById(album.Id)
		require.NoError(t, err)
		require.Equal(t, album.Identifier, got.Identifier)
		require.False(t, got.UpdatedAt.IsZero())
		for _, id := range []string{"not-a-uuid", uuid.NewString(), album.Identifier} {
			got, err = imageRepo.GetAlbumById(id)
			require.NoError(t, err)
			require.Nil(t, got, id)
		}
		deleted, err := imageRepo.DeleteAlbum(album.Id)
		require.NoError(t, err)
		require.True(t, deleted)
		got, err = imageRepo.GetAlbumById(album.Id)
		require.NoError(t, err)
		require.Nil(t, got)
		deleted, err = imageRepo.DeleteAlbum(album.Id)
		require.NoError(t, err)
		require.False(t, deleted)
	})

	t.Run("list and count albums", func(t *testing.T) {
		lister, err := identityRepo.CreateUserWithOrganization("album-lister@home.arpa", "album-lister-org", "password")
		require.NoError(t, err)
		filters := image.ListAlbumsFilters{CreatedById: lister.Id}
		var created []*dm.Album
		for _, title := range []string{"a", "b", "c", "d"} {
			album, err := imageRepo.CreateAlbum(title, lister.Id)
			require.NoError(t, err)
			created = append(created, album)
		}
		_, err = imageRepo.DeleteAlbum(created[1].Id)
		require.NoError(t, err)

		count, err := imageRepo.CountAlbums(filters)
		require.NoError(t, err)
		require.Equal(t, 3, count)
		all, err := imageRepo.CountAlbums(image.ListAlbumsFilters{})
		require.NoError(t, err)
		require.Greater(t, all, count)

		page, more, err := imageRepo.ListAlbums(filters, nil, 2)
		require.NoError(t, err)
		require.True(t, more)
		require.Equal(t, []string{created[3].Id, created[2].Id}, []string{page[0].Id, page[1].Id})
		last := page[1]
		page, more, err = imageRepo.ListAlbums(filters, &image.AlbumCursor{CreatedAt: last.CreatedAt, Id: last.Id}, 2)
		require.NoError(t, err)
		require.False(t, more)
		require.Len(t, page, 1)
		require.Equal(t, created[0].Id, page[0].Id)

		// Albums created in the same instant are ordered by id, so no page
		// skips or repeats one.
		cursor := image.AlbumCursor{CreatedAt: created[2].CreatedAt, Id: "ffffffff-ffff-ffff-ffff-ffffffffffff"}
		page, _, err = imageRepo.ListAlbums(filters, &cursor, 10)
		require.NoError(t, err)
		require.Equal(t, created[2].Id, page[0].Id)

		encoded := image.EncodeAlbumCursor(cursor)
		decoded, err := image.DecodeAlbumCursor(encoded)
		require.NoError(t, err)
		require.True(t, decoded.CreatedAt.Equal(cursor.CreatedAt))
		require.Equal(t, cursor.Id, decoded.Id)
		for _, bad := range []string{"", "!!", "bm90LWEtY3Vyc29y"} {
			_, err := image.DecodeAlbumCursor(bad)
			require.ErrorIs(t, err, image.ErrInvalidAlbumCursor, bad)
		}
	})

	t.Run("count album images counts live images", func(t *testing.T) {
		withImages, err := imageRepo.CreateAlbum("counted", owner.Id)
		require.NoError(t, err)
		empty, err := imageRepo.CreateAlbum("empty", owner.Id)
		require.NoError(t, err)
		addToAlbum(withImages, createImage(), "")
		deleted := createImage()
		addToAlbum(withImages, deleted, "")
		require.NoError(t, imageRepo.DeleteImageById(deleted.Id))
		expired := createImage()
		addToAlbum(withImages, expired, "")
		past := time.Now().Add(-time.Minute)
		_, err = imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
		require.NoError(t, err)

		counts, err := imageRepo.CountAlbumImages([]string{withImages.Id, empty.Id})
		require.NoError(t, err)
		require.Equal(t, map[string]int{withImages.Id: 1}, counts)
		counts, err = imageRepo.CountAlbumImages(nil)
		require.NoError(t, err)
		require.Empty(t, counts)
	})

	t.Run("rename an album", func(t *testing.T) {
		album, err := imageRepo.CreateAlbum("old title", owner.Id)
		require.NoError(t, err)
		renamed, err := imageRepo.UpdateAlbumTitle(album.Id, "new title")
		require.NoError(t, err)
		require.Equal(t, "new title", renamed.Title)
		require.Equal(t, album.Identifier, renamed.Identifier)
		require.True(t, renamed.UpdatedAt.After(album.UpdatedAt))
		_, err = imageRepo.UpdateAlbumTitle(album.Id, strings.Repeat("x", dm.AlbumMaxTitleLength+1))
		require.ErrorIs(t, err, image.ErrAlbumTitleTooLong)
		_, err = imageRepo.DeleteAlbum(album.Id)
		require.NoError(t, err)
		renamed, err = imageRepo.UpdateAlbumTitle(album.Id, "too late")
		require.NoError(t, err)
		require.Nil(t, renamed)
	})

	t.Run("caption edits and an image's albums", func(t *testing.T) {
		first, err := imageRepo.CreateAlbum("first", owner.Id)
		require.NoError(t, err)
		second, err := imageRepo.CreateAlbum("second", owner.Id)
		require.NoError(t, err)
		gone, err := imageRepo.CreateAlbum("gone", owner.Id)
		require.NoError(t, err)
		img := createImage()
		addToAlbum(first, img, "in first")
		addToAlbum(second, createImage(), "")
		addToAlbum(second, img, "")
		addToAlbum(gone, img, "")
		_, err = imageRepo.DeleteAlbum(gone.Id)
		require.NoError(t, err)

		updated, err := imageRepo.UpdateAlbumImageCaption(second.Id, img.Id, "in second")
		require.NoError(t, err)
		require.Equal(t, "in second", updated.Caption)
		require.Equal(t, 2, updated.Number)
		require.Equal(t, img.Id, updated.Image.Id)
		updated, err = imageRepo.UpdateAlbumImageCaption(first.Id, img.Id, "")
		require.NoError(t, err)
		require.Equal(t, "", updated.Caption)
		updated, err = imageRepo.UpdateAlbumImageCaption(first.Id, createImage().Id, "x")
		require.NoError(t, err)
		require.Nil(t, updated)
		// Deleted albums and images are not changed.
		updated, err = imageRepo.UpdateAlbumImageCaption(gone.Id, img.Id, "x")
		require.NoError(t, err)
		require.Nil(t, updated)
		_, err = imageRepo.UpdateAlbumImageCaption(first.Id, img.Id, strings.Repeat("x", dm.ImageMaxCaptionLength+1))
		require.ErrorIs(t, err, image.ErrCaptionTooLong)

		memberships, err := imageRepo.ListImageAlbums(img.Id)
		require.NoError(t, err)
		require.Len(t, memberships, 2)
		require.Equal(t, first.Id, memberships[0].Album.Id)
		require.Equal(t, "", memberships[0].Caption)
		require.Equal(t, 1, memberships[0].Number)
		require.Equal(t, second.Id, memberships[1].Album.Id)
		require.Equal(t, "in second", memberships[1].Caption)
		require.Equal(t, 2, memberships[1].Number)

		require.NoError(t, imageRepo.DeleteImageById(img.Id))
		updated, err = imageRepo.UpdateAlbumImageCaption(second.Id, img.Id, "after delete")
		require.NoError(t, err)
		require.Nil(t, updated)
		memberships, err = imageRepo.ListImageAlbums(img.Id)
		require.NoError(t, err)
		require.Equal(t, "in second", memberships[1].Caption)
	})

	t.Run("adding requires the creator and their live images", func(t *testing.T) {
		stranger, err := identityRepo.CreateUserWithOrganization("album-stranger@home.arpa", "album-stranger-org", "password")
		require.NoError(t, err)
		album, err := imageRepo.CreateAlbum("checked", owner.Id)
		require.NoError(t, err)
		mine := createImage()
		expired := createImage()
		past := time.Now().Add(-time.Minute)
		_, err = imageRepo.SetImagesExpiration([]string{expired.Id}, &past)
		require.NoError(t, err)
		now := time.Now()

		_, err = image.AddOwnImagesToAlbum(imageRepo, album, stranger, []dm.AlbumImageEntry{{ImageId: mine.Id}}, now)
		require.ErrorIs(t, err, image.ErrAlbumNotFound)
		var notAddable *image.ImageNotAddableError
		_, err = image.AddOwnImagesToAlbum(imageRepo, album, owner, []dm.AlbumImageEntry{{ImageId: mine.Id}, {ImageId: expired.Id}}, now)
		require.ErrorAs(t, err, &notAddable)
		require.Equal(t, expired.Id, notAddable.ImageId)
		_, err = image.AddOwnImagesToAlbum(imageRepo, album, owner, []dm.AlbumImageEntry{{ImageId: uuid.NewString()}}, now)
		require.ErrorAs(t, err, &notAddable)
		added, err := image.AddOwnImagesToAlbum(imageRepo, album, owner, []dm.AlbumImageEntry{{ImageId: mine.Id}}, now)
		require.NoError(t, err)
		require.Equal(t, 1, added)
	})
}

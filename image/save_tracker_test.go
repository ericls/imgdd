package image_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/image"
	"github.com/ericls/imgdd/utils"
	"github.com/stretchr/testify/require"
)

func TestSaveTracker(t *testing.T) {
	newTracker := func(failSave, failDelete map[string]bool) (*image.SaveTracker, map[string]bool) {
		stored := map[string]bool{}
		save := func(_ utils.SeekerReader, filename string, _ string) error {
			if failSave[filename] {
				return errors.New("storage is down")
			}
			stored[filename] = true
			return nil
		}
		remove := func(filename string) error {
			if failDelete[filename] {
				return errors.New("cannot delete")
			}
			delete(stored, filename)
			return nil
		}
		return image.NewSaveTracker(save, remove), stored
	}

	t.Run("only files that were stored are tracked", func(t *testing.T) {
		saves, stored := newTracker(map[string]bool{"b": true}, nil)
		require.NoError(t, saves.Save(nil, "a", "image/png"))
		require.Error(t, saves.Save(nil, "b", "image/png"))
		require.Equal(t, []string{"a"}, saves.Saved())
		require.NoError(t, saves.DeleteSaved())
		require.Empty(t, stored)
		require.Empty(t, saves.Saved())
	})

	t.Run("every file is tried and failures are reported", func(t *testing.T) {
		saves, stored := newTracker(nil, map[string]bool{"a": true})
		require.NoError(t, saves.Save(nil, "a", "image/png"))
		require.NoError(t, saves.Save(nil, "b", "image/png"))
		err := saves.DeleteSaved()
		require.ErrorContains(t, err, "deleting a")
		require.Equal(t, map[string]bool{"a": true}, stored)
	})

	t.Run("files are kept when the transaction succeeded or its commit failed", func(t *testing.T) {
		for name, txErr := range map[string]error{
			"success":       nil,
			"commit failed": fmt.Errorf("%w: %w", db.ErrCommitFailed, errors.New("connection reset")),
		} {
			saves, stored := newTracker(nil, nil)
			require.NoError(t, saves.Save(nil, "a", "image/png"))
			deleted, err := saves.DeleteSavedAfter(txErr)
			require.NoError(t, err, name)
			require.False(t, deleted, name)
			require.True(t, stored["a"], name)
		}
	})

	t.Run("files are deleted after a rollback", func(t *testing.T) {
		saves, stored := newTracker(nil, nil)
		require.NoError(t, saves.Save(nil, "a", "image/png"))
		deleted, err := saves.DeleteSavedAfter(errors.New("insert failed"))
		require.NoError(t, err)
		require.True(t, deleted)
		require.Empty(t, stored)
	})
}

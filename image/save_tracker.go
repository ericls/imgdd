package image

import (
	"errors"
	"fmt"

	"github.com/ericls/imgdd/db"
	"github.com/ericls/imgdd/utils"
)

// SaveTracker wraps a SaveFunc and remembers the files it stored, so that a
// caller whose transaction rolls back can delete them again. Without it, a
// failed upload leaves its file in storage with no row pointing to it, and
// the cleanup task, which works from rows, never deletes it.
//
// Use it at the outermost transaction: an inner call can succeed and still
// be rolled back by a later step of the transaction around it.
type SaveTracker struct {
	save   SaveFunc
	delete func(filename string) error
	saved  []string
}

// NewSaveTracker tracks the files stored through save, which delete
// removes from the same storage.
func NewSaveTracker(save SaveFunc, delete func(filename string) error) *SaveTracker {
	return &SaveTracker{save: save, delete: delete}
}

// Save stores the file through the wrapped SaveFunc and remembers it.
func (t *SaveTracker) Save(file utils.SeekerReader, filename string, mimeType string) error {
	if err := t.save(file, filename, mimeType); err != nil {
		return err
	}
	t.saved = append(t.saved, filename)
	return nil
}

// Saved returns the files stored so far.
func (t *SaveTracker) Saved() []string {
	return t.saved
}

// DeleteSaved deletes every file stored so far, for when the transaction
// they were stored for has rolled back. It tries each file and returns the
// errors joined.
func (t *SaveTracker) DeleteSaved() error {
	var errs []error
	for _, filename := range t.saved {
		if err := t.delete(filename); err != nil {
			errs = append(errs, fmt.Errorf("deleting %s: %w", filename, err))
		}
	}
	t.saved = nil
	return errors.Join(errs...)
}

// DeleteSavedAfter cleans up after txErr, the error of a transaction run
// with db.RunInTransaction. The files are deleted unless the commit itself
// failed, when the transaction may have committed after all and deleting
// them could break a saved image. It reports whether it deleted them, and
// any error deleting them.
func (t *SaveTracker) DeleteSavedAfter(txErr error) (bool, error) {
	if txErr == nil || errors.Is(txErr, db.ErrCommitFailed) {
		return false, nil
	}
	return true, t.DeleteSaved()
}

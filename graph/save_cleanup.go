package graph

import "github.com/ericls/imgdd/image"

// deleteSavedAfterRollback deletes the files a mutation stored before its
// transaction rolled back, and logs what it could not delete.
func deleteSavedAfterRollback(saves *image.SaveTracker) {
	saved := saves.Saved()
	if err := saves.DeleteSaved(); err != nil {
		resolverLogger.Error().Err(err).Strs("files", saved).Msg("Unable to delete files stored by a rolled back mutation")
	}
}

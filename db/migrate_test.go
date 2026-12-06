package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateMigrationFiles(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"000009_a.up.sql", "000009_a.down.sql", "000010_b.up.sql", "000010_b.down.sql", "README.md"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), nil, 0o644))
	}

	up, down, err := createMigrationFiles(dir, "add_thing")
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "000011_add_thing.up.sql"), up)
	require.Equal(t, filepath.Join(dir, "000011_add_thing.down.sql"), down)
	require.FileExists(t, up)
	require.FileExists(t, down)

	_, _, err = createMigrationFiles(dir, "../escape")
	require.Error(t, err)
	_, _, err = createMigrationFiles(dir, "")
	require.Error(t, err)
}

func TestCreateMigrationFilesEmptyDir(t *testing.T) {
	up, _, err := createMigrationFiles(t.TempDir(), "first")
	require.NoError(t, err)
	require.Equal(t, "000001_first.up.sql", filepath.Base(up))
}

package db

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/ericls/imgdd/logging"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var fs embed.FS

var logger = logging.GetLogger("main")

func getMigrateInstance(conf *DBConfigDef) *migrate.Migrate {
	d, err := iofs.New(fs, "migrations")
	if err != nil {
		logger.Panic().Err(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", d, conf.URI())
	if err != nil {
		logger.Panic().Err(err)
	}
	return m
}

func RunMigrationUp(conf *DBConfigDef) {
	m := getMigrateInstance(conf)
	if err := m.Up(); err != nil {
		if err == migrate.ErrNoChange {
			logger.Info().Msg("No migrations to run")
			return
		}
		logger.Error().Err(err).Msg("Migrate up failed")
	} else {
		logger.Info().Msg("Migrated up")
	}
}

func MigrateToVersion(conf *DBConfigDef, version uint) {
	m := getMigrateInstance(conf)
	if err := m.Migrate(version); err != nil {
		if err == migrate.ErrNoChange {
			logger.Info().Msg("No migrations to run")
			return
		}
		logger.Error().Err(err).Msg("Migration failed")
	} else {
		logger.Info().Uint("version", version).Msg("Migrated to version")
	}
}

var migrationFileRe = regexp.MustCompile(`^(\d+)_.+\.(up|down)\.sql$`)

// CreateMigration is used in development to create a new, empty pair of
// sequential migration files in db/migrations (run from the project root).
// It writes the same names as `migrate create -ext sql -seq`, without
// depending on the migrate CLI and every database driver it links in.
func CreateMigration(name string) {
	up, down, err := createMigrationFiles(filepath.Join("db", "migrations"), name)
	if err != nil {
		logger.Panic().Err(err).Msg("Could not create migration")
	}
	logger.Info().Str("Event", "Migration created").Str("up", up).Str("down", down).Send()
}

func createMigrationFiles(dir, name string) (string, string, error) {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return "", "", fmt.Errorf("invalid migration name %q", name)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	var last uint64
	for _, e := range entries {
		m := migrationFileRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		n, err := strconv.ParseUint(m[1], 10, 64)
		if err != nil {
			return "", "", fmt.Errorf("parse migration version of %s: %w", e.Name(), err)
		}
		last = max(last, n)
	}
	base := filepath.Join(dir, fmt.Sprintf("%06d_%s", last+1, name))
	paths := [2]string{base + ".up.sql", base + ".down.sql"}
	for _, p := range paths {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			return "", "", err
		}
		if err := f.Close(); err != nil {
			return "", "", err
		}
	}
	return paths[0], paths[1], nil
}

package schema

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"path"
	"strconv"
	"strings"
)

//go:embed postgres/migrations/*.sql
var postgresMigrationFiles embed.FS

//go:embed sqlite/migrations/*.sql
var sqliteMigrationFiles embed.FS

type Migration struct {
	Version  int
	Name     string
	Checksum []byte
	SQL      string
}

func PostgresMigrations() ([]Migration, error) {
	return loadMigrations(postgresMigrationFiles, "postgres/migrations")
}

func SQLiteMigrations() ([]Migration, error) {
	return loadMigrations(sqliteMigrationFiles, "sqlite/migrations")
}

func loadMigrations(files embed.FS, dir string) ([]Migration, error) {
	entries, err := files.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	migrations := make([]Migration, 0, len(entries))
	for i, entry := range entries {
		fileName := entry.Name()
		prefix, name, _ := strings.Cut(strings.TrimSuffix(fileName, ".sql"), "_")

		version, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("migration %s: invalid version prefix: %w", fileName, err)
		}
		if version != i+1 {
			return nil, fmt.Errorf("migration %s: expected version %d", fileName, i+1)
		}

		raw, err := files.ReadFile(path.Join(dir, fileName))
		if err != nil {
			return nil, err
		}

		var rendered strings.Builder
		if err := render(fileName, string(raw), &rendered); err != nil {
			return nil, fmt.Errorf("migration %s: %w", fileName, err)
		}

		checksum := sha256.Sum256(raw)
		migrations = append(migrations, Migration{
			Version:  version,
			Name:     name,
			Checksum: checksum[:],
			SQL:      rendered.String(),
		})
	}

	return migrations, nil
}

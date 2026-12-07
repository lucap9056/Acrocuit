package postgres

import (
	"acrocuit/schema"
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const migrationLockKey int64 = 0x6163726f63756974

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := schema.PostgresMigrations()
	if err != nil {
		return err
	}

	var functionsSQL strings.Builder
	if err := schema.RenderFunctions(&functionsSQL); err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLockKey); err != nil {
		return err
	}

	createTable := `CREATE TABLE IF NOT EXISTS ` + schema.SchemaMigrationsTable + ` (
		` + schema.SchemaMigrations_VERSION + ` INT PRIMARY KEY,
		` + schema.SchemaMigrations_NAME + ` TEXT NOT NULL,
		` + schema.SchemaMigrations_CHECKSUM + ` BYTEA NOT NULL,
		` + schema.SchemaMigrations_APPLIED_AT + ` TIMESTAMPTZ NOT NULL DEFAULT now()
	)`
	if _, err := tx.Exec(ctx, createTable); err != nil {
		return err
	}

	version, err := verifyAppliedMigrations(ctx, tx, migrations)
	if err != nil {
		return err
	}

	if version == 0 {
		var hasBaselineTable bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, schema.SpaceGroupsTable).Scan(&hasBaselineTable); err != nil {
			return err
		}
		if hasBaselineTable {
			if err := recordMigration(ctx, tx, migrations[0]); err != nil {
				return err
			}
			version = 1
		}
	}

	for _, migration := range migrations[version:] {
		if _, err := tx.Exec(ctx, migration.SQL); err != nil {
			return fmt.Errorf("migration %d_%s: %w", migration.Version, migration.Name, err)
		}
		if err := recordMigration(ctx, tx, migration); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(ctx, functionsSQL.String()); err != nil {
		return fmt.Errorf("functions: %w", err)
	}

	return tx.Commit(ctx)
}

func verifyAppliedMigrations(ctx context.Context, tx pgx.Tx, migrations []schema.Migration) (int, error) {
	query := `SELECT ` + schema.SchemaMigrations_VERSION + `, ` + schema.SchemaMigrations_CHECKSUM + `
		FROM ` + schema.SchemaMigrationsTable + `
		ORDER BY ` + schema.SchemaMigrations_VERSION

	rows, err := tx.Query(ctx, query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	version := 0
	for rows.Next() {
		var checksum []byte
		if err := rows.Scan(&version, &checksum); err != nil {
			return 0, err
		}
		if version > len(migrations) {
			return 0, fmt.Errorf("database schema version %d is newer than this build (%d)", version, len(migrations))
		}

		migration := migrations[version-1]
		if !bytes.Equal(checksum, migration.Checksum) {
			return 0, fmt.Errorf("migration %d_%s was modified after being applied", migration.Version, migration.Name)
		}
	}

	return version, rows.Err()
}

func recordMigration(ctx context.Context, tx pgx.Tx, migration schema.Migration) error {
	query := `INSERT INTO ` + schema.SchemaMigrationsTable + ` (` +
		schema.SchemaMigrations_VERSION + `, ` + schema.SchemaMigrations_NAME + `, ` + schema.SchemaMigrations_CHECKSUM + `)
		VALUES ($1, $2, $3)`

	_, err := tx.Exec(ctx, query, migration.Version, migration.Name, migration.Checksum)
	return err
}

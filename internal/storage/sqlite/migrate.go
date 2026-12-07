package sqlite

import (
	"acrocuit/schema"
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func Migrate(ctx context.Context, db *sql.DB) error {
	migrations, err := schema.SQLiteMigrations()
	if err != nil {
		return err
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	var version int
	if err := conn.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("database schema version %d is newer than this build (%d)", version, len(migrations))
	}

	if version == 0 {
		var hasBaselineTable bool
		query := `SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`
		if err := conn.QueryRowContext(ctx, query, schema.SpaceGroupsTable).Scan(&hasBaselineTable); err != nil {
			return err
		}
		if hasBaselineTable {
			if _, err := conn.ExecContext(ctx, `PRAGMA user_version = 1`); err != nil {
				return err
			}
			version = 1
		}
	}

	if version == len(migrations) {
		return nil
	}

	// foreign_keys is a no-op inside a transaction, so table rebuilds need it switched off beforehand
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
		return err
	}

	migrateErr := applyMigrations(ctx, conn, migrations[version:])
	_, restoreErr := conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA foreign_keys = ON`)

	return errors.Join(migrateErr, restoreErr)
}

func applyMigrations(ctx context.Context, conn *sql.Conn, migrations []schema.Migration) error {
	for _, migration := range migrations {
		if err := applyMigration(ctx, conn, migration); err != nil {
			return fmt.Errorf("migration %d_%s: %w", migration.Version, migration.Name, err)
		}
	}
	return nil
}

func applyMigration(ctx context.Context, conn *sql.Conn, migration schema.Migration) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, migration.SQL); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, migration.Version)); err != nil {
		return err
	}

	violations, err := tx.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	hasViolation := violations.Next()
	violations.Close()
	if err := violations.Err(); err != nil {
		return err
	}
	if hasViolation {
		return errors.New("foreign key violation")
	}

	return tx.Commit()
}

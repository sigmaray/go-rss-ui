// This file configures Goose and runs database migration operations using embedded migration files.
package database

import (
	"database/sql"
	"embed"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

const migrationsDir = "migrations"

// openSQLDB opens a PostgreSQL connection for migration operations.
// Arguments:
// dsn is the database connection string used for this operation.
func openSQLDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	return db, nil
}

// configureGoose selects the PostgreSQL dialect and embedded migration source.
func configureGoose() error {
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	return nil
}

// RunMigrations applies all pending migrations using the supplied DSN.
// Arguments:
// dsn is the database connection string used for this operation.
func RunMigrations(dsn string) error {
	if err := configureGoose(); err != nil {
		return err
	}

	db, err := openSQLDB(dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := goose.Up(db, migrationsDir); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// RollbackMigration reverts the most recently applied migration.
// Arguments:
// dsn is the database connection string used for this operation.
func RollbackMigration(dsn string) error {
	if err := configureGoose(); err != nil {
		return err
	}

	db, err := openSQLDB(dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := goose.Down(db, migrationsDir); err != nil {
		return fmt.Errorf("failed to rollback migration: %w", err)
	}

	return nil
}

// MigrationStatus prints the applied and pending migration versions.
// Arguments:
// dsn is the database connection string used for this operation.
func MigrationStatus(dsn string) error {
	if err := configureGoose(); err != nil {
		return err
	}

	db, err := openSQLDB(dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	if err := goose.Status(db, migrationsDir); err != nil {
		return fmt.Errorf("failed to get migration status: %w", err)
	}

	return nil
}

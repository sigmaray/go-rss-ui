// This file provides command-line operations for database creation, migrations, and schema dumps.
package commands

import (
	"fmt"
	"strings"

	"go-rss-ui/app"
	"go-rss-ui/services"
)

// DropAllTablesResult is the result returned after clearing application tables.
type DropAllTablesResult = services.DropAllTablesResult

// GetAdminDSN returns the connection string used for database administration.
func GetAdminDSN() string {
	return services.GetAdminDSN()
}

// GetAppDSN returns the connection string used by the application database.
func GetAppDSN() string {
	return services.GetAppDSN()
}

// GetDBName returns the configured application database name.
func GetDBName() string {
	return services.GetDBName()
}

// CommandMigrate applies pending database migrations.
func CommandMigrate() {
	if err := services.MigrateDatabase(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to migrate database")
	}

	app.Logger.Info().Msg("Database migration completed successfully")
}

// CommandMigrateStatus prints the state of database migrations.
func CommandMigrateStatus() {
	if err := services.MigrationStatus(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to get migration status")
	}
}

// CommandMigrateDown rolls back the latest database migration.
func CommandMigrateDown() {
	if err := services.RollbackMigration(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to rollback migration")
	}

	app.Logger.Info().Msg("Database migration rolled back successfully")
}

// DropAllTables removes all application tables and returns the operation summary.
func DropAllTables() (DropAllTablesResult, error) {
	return services.DropAllTables()
}

// CommandDropAllTables runs the command-line operation that clears application tables.
func CommandDropAllTables() {
	result, err := DropAllTables()
	if err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to drop all tables")
	}

	if len(result.TableNames) == 0 {
		app.Logger.Info().Msg("No tables found in database")
		return
	}

	for _, tableName := range result.TableNames {
		hadError := false
		for _, errMsg := range result.Errors {
			if strings.HasPrefix(errMsg, tableName+":") {
				hadError = true
				app.Logger.Error().Str("table", tableName).Msg("Failed to drop table")
				break
			}
		}
		if !hadError {
			app.Logger.Info().Str("table", tableName).Msg("Table dropped successfully")
		}
	}

	if len(result.Errors) > 0 {
		errorMsg := fmt.Sprintf(
			"Dropped %d table(s), but encountered errors: %s",
			result.DroppedCount,
			strings.Join(result.Errors, "; "),
		)
		app.Logger.Fatal().Msg(errorMsg)
	}

	app.Logger.Info().Int("count", result.DroppedCount).Msg("All tables dropped successfully")
}

// CommandDropDB drops the configured application database.
func CommandDropDB() {
	dbname := GetDBName()
	if err := services.DropDatabase(); err != nil {
		app.Logger.Fatal().Err(err).Str("database", dbname).Msg("Failed to drop database")
	}

	app.Logger.Info().Str("database", dbname).Msg("Database dropped successfully")
}

// CommandCreateDB creates the configured application database if needed.
func CommandCreateDB() {
	dbname := GetDBName()
	created, err := services.CreateDatabase()
	if err != nil {
		app.Logger.Fatal().Err(err).Str("database", dbname).Msg("Failed to create database")
	}

	if !created {
		app.Logger.Info().Str("database", dbname).Msg("Database already exists")
		return
	}

	app.Logger.Info().Str("database", dbname).Msg("Database created successfully")
}

// DumpDBStructure writes the current database schema to the structure dump file.
func DumpDBStructure() error {
	return services.DumpDBStructure()
}

// CommandDumpDBStructure runs the schema dump command and reports its result.
func CommandDumpDBStructure() {
	if err := DumpDBStructure(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to dump database structure")
	}

	app.Logger.Info().Str("file", "structure.sql").Msg("Database structure dumped successfully")
}

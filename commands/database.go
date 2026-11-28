// Этот файл содержит команды CLI для создания базы данных, миграций и выгрузки схемы.
package commands

import (
	"fmt"
	"strings"

	"go-rss-ui/app"
	"go-rss-ui/services"
)

// DropAllTablesResult содержит результат очистки таблиц приложения.
type DropAllTablesResult = services.DropAllTablesResult

// GetAdminDSN возвращает строку подключения для администрирования базы данных.
func GetAdminDSN() string {
	return services.GetAdminDSN()
}

// GetAppDSN возвращает строку подключения, используемую базой данных приложения.
func GetAppDSN() string {
	return services.GetAppDSN()
}

// GetDBName возвращает настроенное имя базы данных приложения.
func GetDBName() string {
	return services.GetDBName()
}

// CommandMigrate применяет ожидающие миграции базы данных.
func CommandMigrate() {
	if err := services.MigrateDatabase(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to migrate database")
	}

	app.Logger.Info().Msg("Database migration completed successfully")
}

// CommandMigrateStatus выводит состояние миграций базы данных.
func CommandMigrateStatus() {
	if err := services.MigrationStatus(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to get migration status")
	}
}

// CommandMigrateDown отменяет последнюю миграцию базы данных.
func CommandMigrateDown() {
	if err := services.RollbackMigration(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to rollback migration")
	}

	app.Logger.Info().Msg("Database migration rolled back successfully")
}

// DropAllTables удаляет все таблицы приложения и возвращает сводку операции.
func DropAllTables() (DropAllTablesResult, error) {
	return services.DropAllTables()
}

// CommandDropAllTables запускает команду очистки таблиц приложения.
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

// CommandDropDB удаляет настроенную базу данных приложения.
func CommandDropDB() {
	dbname := GetDBName()
	if err := services.DropDatabase(); err != nil {
		app.Logger.Fatal().Err(err).Str("database", dbname).Msg("Failed to drop database")
	}

	app.Logger.Info().Str("database", dbname).Msg("Database dropped successfully")
}

// CommandCreateDB при необходимости создаёт настроенную базу данных приложения.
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

// DumpDBStructure записывает текущую схему базы данных в файл выгрузки.
func DumpDBStructure() error {
	return services.DumpDBStructure()
}

// CommandDumpDBStructure выполняет выгрузку схемы и сообщает результат.
func CommandDumpDBStructure() {
	if err := DumpDBStructure(); err != nil {
		app.Logger.Fatal().Err(err).Msg("Failed to dump database structure")
	}

	app.Logger.Info().Str("file", "structure.sql").Msg("Database structure dumped successfully")
}

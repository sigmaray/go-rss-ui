// Этот файл формирует параметры подключения к БД и функции административного доступа к SQL.
package services

import (
	"database/sql"
	"fmt"
	"strings"

	"go-rss-ui/config"
	"go-rss-ui/database"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ensurePrimaryDatabase создаёт настроенную базу данных, если она ещё не существует.
func ensurePrimaryDatabase() {
	if database.DB == nil {
		database.Connect()
	}
}

// GetAdminDSN возвращает строку подключения для администрирования базы данных.
func GetAdminDSN() string {
	host, user, password, _, port := config.GetDBConfig()
	sslmode := config.GetEnvOrDefault("GO_RSS_UI_DB_SSLMODE", "disable")

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=postgres port=%s sslmode=%s",
		host,
		user,
		password,
		port,
		sslmode,
	)
}

// GetAppDSN возвращает строку подключения к базе данных приложения.
func GetAppDSN() string {
	return config.GetDSN()
}

// GetDBName возвращает настроенное имя базы данных приложения.
func GetDBName() string {
	_, _, _, dbname, _ := config.GetDBConfig()
	return dbname
}

// openAdminSQLDB открывает соединение PostgreSQL с административной базой данных.
func openAdminSQLDB() (*sql.DB, error) {
	db, err := gorm.Open(postgres.Open(GetAdminDSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db.DB()
}

// quoteIdentifier экранирует идентификатор PostgreSQL для использования в SQL-запросе.
// Параметры:
// name — идентификатор SQL, который нужно экранировать перед добавлением в запрос к базе данных.
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// isUniqueConstraintError сообщает, является ли err нарушением ограничения уникальности базы данных.
// Параметры:
// err — ошибка базы данных, проверяемая на дубликат или нарушение уникального ключа.
func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "duplicate key") ||
		strings.Contains(errStr, "unique constraint") ||
		strings.Contains(errStr, "23505") ||
		strings.Contains(errStr, "unique constraint failed")
}

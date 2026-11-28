// This file builds database connection settings and provides helpers for administrative SQL access.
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

// ensurePrimaryDatabase creates the configured database when it does not exist.
func ensurePrimaryDatabase() {
	if database.DB == nil {
		database.Connect()
	}
}

// GetAdminDSN returns a connection string for database-level administration.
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

// GetAppDSN returns a connection string for the application database.
func GetAppDSN() string {
	return config.GetDSN()
}

// GetDBName returns the configured application database name.
func GetDBName() string {
	_, _, _, dbname, _ := config.GetDBConfig()
	return dbname
}

// openAdminSQLDB opens a PostgreSQL connection to the administrative database.
func openAdminSQLDB() (*sql.DB, error) {
	db, err := gorm.Open(postgres.Open(GetAdminDSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db.DB()
}

// quoteIdentifier escapes a PostgreSQL identifier for use in SQL statements.
// Arguments:
// name is the SQL identifier to escape before embedding in a database statement.
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// isUniqueConstraintError reports whether err is a database uniqueness violation.
// Arguments:
// err is the database error checked for a duplicate or unique-key violation.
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

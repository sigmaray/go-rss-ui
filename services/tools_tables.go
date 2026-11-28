// This file clears application data tables for test and maintenance operations.
package services

import (
	"fmt"
	"strings"

	"go-rss-ui/database"
)

var coreTableTruncateQueries = map[string]string{
	"users": "TRUNCATE TABLE users CASCADE",
	"feeds": "TRUNCATE TABLE feeds CASCADE",
	"items": "TRUNCATE TABLE items CASCADE",
}

// ClearAllCoreTables removes records from the application data tables.
func ClearAllCoreTables() error {
	ensurePrimaryDatabase()

	for _, tableName := range []string{"items", "feeds", "users"} {
		if err := database.DB.Exec(coreTableTruncateQueries[tableName]).Error; err != nil {
			return err
		}
	}
	NotifyFeedScheduleChanged()

	return nil
}

// ClearCoreTable clears one supported application table by name.
// Arguments:
// tableName names the supported database table to clear.
func ClearCoreTable(tableName string) error {
	ensurePrimaryDatabase()

	query, ok := coreTableTruncateQueries[strings.ToLower(tableName)]
	if !ok {
		return fmt.Errorf("invalid table name. allowed tables: users, feeds, items")
	}

	err := database.DB.Exec(query).Error
	if err == nil && strings.EqualFold(tableName, "feeds") {
		NotifyFeedScheduleChanged()
	}
	return err
}

// Этот файл проверяет, что файлы миграций встроены в приложение.
package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEmbedMigrations проверяет, что SQL-файлы миграций включены во встроенную файловую систему.
// Параметры:
// t предоставляет проверки, хуки очистки и отчёты об ошибках теста.
func TestEmbedMigrations(t *testing.T) {
	entries, err := embedMigrations.ReadDir(migrationsDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	foundInitial := false
	for _, entry := range entries {
		if entry.Name() == "00001_initial_schema.sql" {
			foundInitial = true
			break
		}
	}

	assert.True(t, foundInitial, "initial migration should be embedded")
}

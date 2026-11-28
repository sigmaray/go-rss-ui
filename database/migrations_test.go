// This file tests that database migration files are embedded in the application.
package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEmbedMigrations verifies migration SQL files are included in the embedded filesystem.
// Arguments:
// t provides test assertions, cleanup hooks, and failure reporting.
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

// This file tests configuration parsing and normalization behavior.
package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGetServerPortTrimsWhitespace verifies valid ports are returned without surrounding whitespace.
// Arguments:
// t provides environment setup, assertions, and failure reporting.
func TestGetServerPortTrimsWhitespace(t *testing.T) {
	previousPort, wasSet := os.LookupEnv("GO_RSS_UI_PORT")
	require.NoError(t, os.Setenv("GO_RSS_UI_PORT", " 8082 "))
	t.Cleanup(func() {
		if wasSet {
			_ = os.Setenv("GO_RSS_UI_PORT", previousPort)
		} else {
			_ = os.Unsetenv("GO_RSS_UI_PORT")
		}
	})

	require.Equal(t, "8082", GetServerPort())
}

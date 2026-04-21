package model

import (
	"os"
	"testing"
)

func legacyMySQLTestsEnabled() bool {
	return os.Getenv("LEGACY_MYSQL_TESTS") == "1"
}

func requireLegacyMySQLTests(t *testing.T) {
	t.Helper()
	if !legacyMySQLTestsEnabled() {
		t.Skip("legacy MySQL tests are disabled; set LEGACY_MYSQL_TESTS=1 to enable")
	}
}

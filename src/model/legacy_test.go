package model

import (
	"os"
	"testing"
)

func requireLegacyMySQLTests(t *testing.T) {
	t.Helper()
	if os.Getenv("LEGACY_MYSQL_TESTS") != "1" {
		t.Skip("legacy MySQL tests are disabled; set LEGACY_MYSQL_TESTS=1 to enable")
	}
}

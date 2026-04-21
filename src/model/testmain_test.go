package model

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	if legacyMySQLTestsEnabled() {
		if err := InitMySQL(); err != nil {
			panic(err)
		}
		defer CloseMySQL()
	}

	code := m.Run()
	os.Exit(code)
}

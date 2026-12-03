package api

import (
	"os"
	"testing"
)

// Upstream API tests cover the reset and credential routes the read-only build
// disables; readonly_test.go turns the switch back on for its own cases.
func TestMain(m *testing.M) {
	readOnlyBuild = false
	os.Exit(m.Run())
}

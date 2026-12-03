package codex

import (
	"os"
	"testing"

	"github.com/AaronFeledy/claude-usage-widget/server/internal/credstore"
)

// Upstream tests exercise refresh and write-back; readonly_test.go turns the
// read-only build switch back on for its own cases.
func TestMain(m *testing.M) {
	credstore.ReadOnlyCredentials = false
	os.Exit(m.Run())
}

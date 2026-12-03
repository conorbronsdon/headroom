package credstore_test

import (
	"os"
	"testing"

	"github.com/AaronFeledy/claude-usage-widget/server/internal/credstore"
)

func TestMain(m *testing.M) {
	credstore.ReadOnlyCredentials = false
	os.Exit(m.Run())
}

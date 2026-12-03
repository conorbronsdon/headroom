package resetauto

import (
	"os"
	"testing"

	"github.com/AaronFeledy/claude-usage-widget/server/internal/poller"
)

// Upstream tests exercise automatic resets; the read-only test below turns the
// build switch back on.
func TestMain(m *testing.M) {
	ReadOnlyBuild = false
	os.Exit(m.Run())
}

// With the switch on, Observe returns before loading any persisted
// authorization: a zero Automation has no store, so reaching Load would panic.
func TestReadOnlyBuildObserveNeverLoadsOrFires(t *testing.T) {
	ReadOnlyBuild = true
	t.Cleanup(func() { ReadOnlyBuild = false })
	a := &Automation{}
	a.Observe(ProviderClaude, poller.Entry{})
	a.Observe(ProviderCodex, poller.Entry{})
}

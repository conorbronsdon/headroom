package claude

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/AaronFeledy/claude-usage-widget/server/internal/credstore"
)

// The read-only build must refuse before taking Claude Code's refresh lock or
// spending the refresh token, so concurrent Claude Code sessions stay signed in.
func TestReadOnlyClaudeRefreshTakesNoLockAndNoExchange(t *testing.T) {
	credstore.ReadOnlyCredentials = true
	t.Cleanup(func() { credstore.ReadOnlyCredentials = false })
	dir := t.TempDir()
	path := filepath.Join(dir, ".credentials.json")
	original := []byte(`{"claudeAiOauth":{"accessToken":"a1","refreshToken":"r1","expiresAt":1}}`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	store := fileStore{path: path, claudeCodeDir: dir}
	exchanged := false
	_, err := store.refresh(context.Background(), credstore.TokenPair{Access: "a1", Refresh: "r1"}, func([]byte) (credentialUpdate, error) {
		exchanged = true
		return credentialUpdate{}, nil
	})
	if !errors.Is(err, credstore.ErrNotWritable) {
		t.Fatalf("err = %v, want ErrNotWritable", err)
	}
	if exchanged {
		t.Fatal("exchange ran")
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(original) {
		t.Fatal("credentials changed")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("lock or temp files created: %v", entries)
	}
}

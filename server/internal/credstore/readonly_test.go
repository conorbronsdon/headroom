package credstore_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/AaronFeledy/claude-usage-widget/server/internal/credstore"
)

func readOnly(t *testing.T) {
	t.Helper()
	credstore.ReadOnlyCredentials = true
	t.Cleanup(func() { credstore.ReadOnlyCredentials = false })
}

// The read-only build must never exchange, lock or write, even when the file
// still holds the spent pair (the case upstream refreshes).
func TestReadOnlyRefreshTokensNeverExchangesLocksOrWrites(t *testing.T) {
	readOnly(t)
	dir := t.TempDir()
	path := filepath.Join(dir, ".credentials.json")
	original := []byte(`{"access":"a1","refresh":"r1"}`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(path)
	exchanged := false
	codec := credstore.TokenCodec[credstore.TokenPair]{
		Pair:  func([]byte) (credstore.TokenPair, error) { return credstore.TokenPair{Access: "a1", Refresh: "r1"}, nil },
		Apply: func([]byte, credstore.TokenPair) ([]byte, error) { return []byte(`{"access":"a2","refresh":"r2"}`), nil },
		Of:    func(p credstore.TokenPair) credstore.TokenPair { return p },
	}
	_, _, err := credstore.RefreshTokens(context.Background(), path, credstore.TokenPair{Access: "a1", Refresh: "r1"}, codec,
		func([]byte) (credstore.TokenPair, error) {
			exchanged = true
			return credstore.TokenPair{Access: "a2", Refresh: "r2"}, nil
		})
	if !errors.Is(err, credstore.ErrNotWritable) {
		t.Fatalf("err = %v, want ErrNotWritable", err)
	}
	if exchanged {
		t.Fatal("token exchange ran in the read-only build")
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(original) {
		t.Fatalf("credentials changed: %s", got)
	}
	after, _ := os.Stat(path)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Fatal("credentials file mtime changed")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("extra files created next to credentials: %v", entries)
	}
}

func TestReadOnlyRefreshNeverCallsPrepare(t *testing.T) {
	readOnly(t)
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	err := credstore.Refresh(context.Background(), path, func([]byte) (credstore.Mutator, error) {
		called = true
		return nil, nil
	})
	if !errors.Is(err, credstore.ErrNotWritable) || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

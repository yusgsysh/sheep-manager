package storage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newStore(t *testing.T) *Local {
	t.Helper()
	store, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestLocalRoundTrip(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	const key = "sheep/photo/current.webp"
	const content = "webp-bytes"

	if err := store.Save(key, strings.NewReader(content)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reader, err := store.Open(key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	body, err := io.ReadAll(reader)
	reader.Close()
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != content {
		t.Fatalf("content = %q", body)
	}
	keys, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0] != key {
		t.Fatalf("List = %v", keys)
	}
	if err := store.Delete(key); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Open(key); err == nil {
		t.Fatal("Open after Delete should fail")
	}
	if err := store.Delete(key); err != nil {
		t.Fatalf("Delete missing should be a no-op: %v", err)
	}
}

func TestLocalOverwritesAtomically(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	const key = "sheep/photo/current.webp"
	if err := store.Save(key, strings.NewReader("first")); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(key, strings.NewReader("second")); err != nil {
		t.Fatal(err)
	}
	reader, err := store.Open(key)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(reader)
	reader.Close()
	if string(body) != "second" {
		t.Fatalf("content after overwrite = %q", body)
	}
}

func TestLocalRejectsTraversal(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	for _, key := range []string{"", ".", "..", "../escape", "a/../../escape", "/../escape"} {
		if err := store.Save(key, strings.NewReader("x")); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("Save(%q) = %v, want ErrInvalidKey", key, err)
		}
	}
	// A leading slash is stripped and kept inside the root, not treated as an
	// absolute host path.
	if err := store.Save("/inside/photo.webp", strings.NewReader("x")); err != nil {
		t.Errorf("Save leading slash: %v", err)
	}
	absolute := filepath.Join(store.root, "inside", "photo.webp")
	if _, err := os.Stat(absolute); err != nil {
		t.Errorf("stored path = %s: %v", absolute, err)
	}
}

func TestLocalPermissions(t *testing.T) {
	t.Parallel()
	store := newStore(t)
	if err := store.Save("photo.webp", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(store.root, "photo.webp"))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o640 {
		t.Fatalf("mode = %o, want 640", mode)
	}
}

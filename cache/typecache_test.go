package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTypeCachePutGetRoundTrip(t *testing.T) {
	store, err := NewTypeCache(filepath.Join(t.TempDir(), "typeinfo"), 0)
	if err != nil {
		t.Fatalf("NewTypeCache failed: %v", err)
	}

	document := []byte(`{"pkg_path":"example.com/mod"}`)
	if err := store.Put("0123456789abcdef0123", document); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	got, ok := store.Get("0123456789abcdef0123")
	if !ok {
		t.Fatal("Get returned false for a stored key")
	}

	if string(got) != string(document) {
		t.Fatalf("Get returned %q, want %q", got, document)
	}

	if _, ok := store.Get("ffffffffffffffffffff"); ok {
		t.Fatal("Get returned true for a key that was never stored")
	}

	count, err := store.Count()
	if err != nil || count != 1 {
		t.Fatalf("Count returned %d and %v, want 1 and no error", count, err)
	}
}

func TestTypeCacheRejectsNonHexKey(t *testing.T) {
	dir := t.TempDir()

	store, err := NewTypeCache(dir, 0)
	if err != nil {
		t.Fatalf("NewTypeCache failed: %v", err)
	}

	for _, key := range []string{"", "not-hex", "../escape", "0123ABCDEF", "0123/../x"} {
		if _, ok := store.Get(key); ok {
			t.Errorf("Get(%q) returned true", key)
		}

		if err := store.Put(key, []byte("{}")); err == nil {
			t.Errorf("Put(%q) returned no error", key)
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}

	if len(entries) != 0 {
		t.Fatalf("a rejected key left %d files in the cache directory", len(entries))
	}
}

func TestTypeCachePrunesAtHighWater(t *testing.T) {
	store, err := NewTypeCache(t.TempDir(), 10)
	if err != nil {
		t.Fatalf("NewTypeCache failed: %v", err)
	}

	start := time.Unix(1_700_000_000, 0)

	for i := range 12 {
		key := "0000000000000000" + string(rune('a'+i/6)) + string(rune('a'+i%6))
		if err := store.Put(key, []byte("{}")); err != nil {
			t.Fatalf("Put(%s) failed: %v", key, err)
		}

		stamp := start.Add(time.Duration(i) * time.Second)
		if err := os.Chtimes(filepath.Join(store.dir, key+typeCacheEntrySuffix), stamp, stamp); err != nil {
			t.Fatalf("Chtimes(%s) failed: %v", key, err)
		}
	}

	count, err := store.Count()
	if err != nil {
		t.Fatalf("Count failed: %v", err)
	}

	if count != 9 {
		t.Fatalf("the cache holds %d entries after 12 puts with a budget of 10, want 9 (the low water)", count)
	}

	if _, ok := store.Get("0000000000000000aa"); ok {
		t.Fatal("the oldest entry survived the pruning")
	}

	if _, ok := store.Get("0000000000000000ad"); !ok {
		t.Fatal("the fourth-oldest entry did not survive the pruning")
	}
}

func TestNewTypeCacheReportsUnwritableDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")

	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	if _, err := NewTypeCache(filepath.Join(file, "typeinfo"), 0); err == nil {
		t.Fatal("NewTypeCache returned no error for a directory under a file")
	}
}

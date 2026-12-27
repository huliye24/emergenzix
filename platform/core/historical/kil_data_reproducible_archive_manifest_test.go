package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestKILDA10GenerateManifestSimple(t *testing.T) {
	// Create temporary directory with two files
	dir, err := os.MkdirTemp("", "hist_test")
	if err != nil {
		t.Fatalf("unable to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	files := map[string]string{
		"a.txt": "hello",
		"b.txt": "world",
	}

	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	manifest, err := NewKILDA10Manifest(dir, "v1", "abc123", "testsrc", "2023-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("NewKILDA10Manifest error: %v", err)
	}

	if len(manifest.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(manifest.Items))
	}

	// Items should be sorted by Path
	if manifest.Items[0].Path != "a.txt" || manifest.Items[1].Path != "b.txt" {
		t.Fatalf("items not sorted by path: %v", manifest.Items)
	}

	// Verify sizes and hashes
	for name, expected := range files {
		var ent *KILDA10FileEntry
		for i := range manifest.Items {
			if manifest.Items[i].Path == name {
				ent = &manifest.Items[i]
				break
			}
		}
		if ent == nil {
			t.Fatalf("file %s not found in manifest", name)
		}
		if ent.Size != int64(len(expected)) {
			t.Fatalf("size mismatch for %s: expected %d, got %d", name, len(expected), ent.Size)
		}
		hash := sha256.Sum256([]byte(expected))
		if hex.EncodeToString(hash[:]) != ent.Hash {
			t.Fatalf("hash mismatch for %s: expected %s, got %s", name, hex.EncodeToString(hash[:]), ent.Hash)
		}
	}
}

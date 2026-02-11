package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanDirectory(t *testing.T) {
	tmp := t.TempDir()
	// Create a fake requirements.txt
	reqs := filepath.Join(tmp, "requirements.txt")
	os.WriteFile(reqs, []byte("flask==2.0.1\nrequests==2.28.0\n"), 0644)

	results := ScanDirectory(tmp)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Total != 2 {
		t.Errorf("expected 2 packages, got %d", results[0].Total)
	}
}

func TestScanEmptyDir(t *testing.T) {
	tmp := t.TempDir()
	results := ScanDirectory(tmp)
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty dir, got %d", len(results))
	}
}

func TestLockfilePatterns(t *testing.T) {
	for name, eco := range lockfilePatterns {
		if eco == "" {
			t.Errorf("empty ecosystem for %s", name)
		}
		if name == "" {
			t.Error("empty lockfile name")
		}
	}
}

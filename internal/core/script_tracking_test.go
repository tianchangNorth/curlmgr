package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tianchangNorth/curlmgr/internal/model"
)

func TestValidateAllowedDomain(t *testing.T) {
	if err := validateAllowedDomain("https://storage.googleapis.com/a.sh", []string{"storage.googleapis.com"}); err != nil {
		t.Fatalf("expected allowed domain, got %v", err)
	}
	if err := validateAllowedDomain("https://evil.com/a.sh", []string{"storage.googleapis.com"}); err == nil {
		t.Fatal("expected blocked domain")
	}
}

func TestSnapshotAndDiffArtifacts(t *testing.T) {
	root := t.TempDir()
	before, err := snapshotManagedRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "a.txt")
	if err := os.WriteFile(p, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := snapshotManagedRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	diff := diffTrackedArtifacts(before, after)
	if len(diff) == 0 {
		t.Fatal("expected tracked artifact")
	}
}

func TestCleanupTrackedArtifacts(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.txt")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cleanupTrackedArtifacts(root, []model.TrackedArtifact{{Path: p, Kind: "file", Action: "created"}})
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("expected file removed, stat err=%v", err)
	}
}

func TestCleanupTrackedArtifactsKeepsModifiedFiles(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.txt")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cleanupTrackedArtifacts(root, []model.TrackedArtifact{{Path: p, Kind: "file", Action: "modified"}})
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("expected modified file kept, stat err=%v", err)
	}
}

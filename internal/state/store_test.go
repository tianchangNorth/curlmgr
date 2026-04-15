package state

import (
	"path/filepath"
	"testing"

	"github.com/tianchangNorth/curlmgr/internal/model"
)

func TestStorePackagesRoundTrip(t *testing.T) {
	d := t.TempDir()
	s := New(d)
	in := model.PackagesState{Packages: map[string]model.PackageState{
		"jq": {Name: "jq", CurrentVersion: "1.7", BinName: "jq", Versions: map[string]model.InstalledVersion{}},
	}}
	if err := s.SavePackages(in); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadPackages()
	if err != nil {
		t.Fatal(err)
	}
	if got.Packages["jq"].CurrentVersion != "1.7" {
		t.Fatalf("unexpected version: %s", got.Packages["jq"].CurrentVersion)
	}
	if s.PackagesPath != filepath.Join(d, "packages.json") {
		t.Fatalf("unexpected packages path: %s", s.PackagesPath)
	}
}

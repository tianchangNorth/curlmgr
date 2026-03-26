package fsx

import (
	"fmt"
	"os"
	"path/filepath"
)

type Paths struct {
	Root      string
	Apps      string
	Bin       string
	Cache     string
	Logs      string
	State     string
	Manifests string
	Registry  string
}

func ResolvePaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home: %w", err)
	}
	root := filepath.Join(home, ".curlmgr")
	return Paths{
		Root:      root,
		Apps:      filepath.Join(root, "apps"),
		Bin:       filepath.Join(root, "bin"),
		Cache:     filepath.Join(root, "cache"),
		Logs:      filepath.Join(root, "logs"),
		State:     filepath.Join(root, "state"),
		Manifests: filepath.Join(root, "manifests"),
		Registry:  filepath.Join(root, "registry"),
	}, nil
}

func EnsureDirs(p Paths) error {
	dirs := []string{p.Root, p.Apps, p.Bin, p.Cache, p.Logs, p.State, p.Manifests, p.Registry}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}
	return nil
}

func EnsureWithinRoot(root, target string) error {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return err
	}
	if rel == ".." || len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator) {
		return fmt.Errorf("target out of managed root: %s", target)
	}
	return nil
}

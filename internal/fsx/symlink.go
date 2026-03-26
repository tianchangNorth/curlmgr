package fsx

import (
	"fmt"
	"os"
	"path/filepath"
)

func AtomicSymlink(linkPath, target string) error {
	tmp := linkPath + ".new"
	_ = os.Remove(tmp)
	if err := os.Symlink(target, tmp); err != nil {
		return fmt.Errorf("create temp symlink: %w", err)
	}
	if err := os.Rename(tmp, linkPath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("swap symlink: %w", err)
	}
	return nil
}

func LinkBinary(binDir, name, binaryName string) error {
	linkPath := filepath.Join(binDir, name)
	target := filepath.Join("..", "apps", name, "current", binaryName)
	return AtomicSymlink(linkPath, target)
}

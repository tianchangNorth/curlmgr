package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var versionRe = regexp.MustCompile(`\d+\.\d+(?:\.\d+)?`)

func inferVersionFromName(name string) string {
	m := versionRe.FindString(name)
	if m != "" {
		return m
	}
	return time.Now().UTC().Format("20060102150405")
}

func inferNameFromURL(url string) string {
	base := filepath.Base(url)
	base = strings.TrimSuffix(base, ".tar.gz")
	base = strings.TrimSuffix(base, ".tgz")
	base = strings.TrimSuffix(base, ".zip")
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == "/" {
		return "tool"
	}
	return sanitizeName(base)
}

func sanitizeName(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.ReplaceAll(v, " ", "-")
	v = strings.ReplaceAll(v, "_", "-")
	if v == "" {
		return "tool"
	}
	return v
}

func ensureExecutable(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	mode := st.Mode() | 0o111
	return os.Chmod(path, mode)
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := out.ReadFrom(in); err != nil {
		return err
	}
	return nil
}

func statusFromPaths(appVersionPath, binPath string) string {
	if _, err := os.Stat(appVersionPath); err != nil {
		return "missing"
	}
	if _, err := os.Stat(binPath); err != nil {
		return "broken"
	}
	return "installed"
}

func ensurePackageExists(packages map[string]any, name string) error {
	if _, ok := packages[name]; !ok {
		return fmt.Errorf("package %s not installed", name)
	}
	return nil
}

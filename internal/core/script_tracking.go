package core

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tianchangNorth/curlmgr/internal/fsx"
	"github.com/tianchangNorth/curlmgr/internal/model"
)

type trackedFileMeta struct {
	Kind        string
	Mode        os.FileMode
	Size        int64
	ModTimeUnix int64
	LinkTarget  string
}

func validateAllowedDomain(rawURL string, allowDomains []string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid script url: %w", err)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("invalid script host")
	}
	if len(allowDomains) == 0 {
		return fmt.Errorf("script mode requires at least one --allow-domain")
	}
	host = strings.ToLower(host)
	for _, d := range allowDomains {
		domain := strings.ToLower(strings.TrimSpace(d))
		if domain == "" {
			continue
		}
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return nil
		}
	}
	return fmt.Errorf("domain %s is not in allow list", host)
}

func askScriptConfirmation(url, shell, checksum string) (bool, error) {
	fmt.Printf("[SECURITY WARNING]\n")
	fmt.Printf("You are about to execute a remote script.\n")
	fmt.Printf("Source: %s\n", url)
	fmt.Printf("Shell: %s\n", shell)
	fmt.Printf("SHA256: %s\n", checksum)
	fmt.Printf("Continue? [y/N]: ")
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		return false, err
	}
	line = strings.TrimSpace(strings.ToLower(line))
	return line == "y" || line == "yes", nil
}

func snapshotManagedRoot(root string) (map[string]trackedFileMeta, error) {
	state := map[string]trackedFileMeta{}
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return state, nil
	}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		kind := "file"
		if info.Mode()&os.ModeSymlink != 0 {
			kind = "symlink"
		} else if info.IsDir() {
			kind = "dir"
		}
		meta := trackedFileMeta{Kind: kind, Mode: info.Mode(), Size: info.Size(), ModTimeUnix: info.ModTime().Unix()}
		if kind == "symlink" {
			target, _ := os.Readlink(path)
			meta.LinkTarget = target
		}
		state[filepath.Clean(path)] = meta
		return nil
	})
	return state, err
}

func diffTrackedArtifacts(before, after map[string]trackedFileMeta) []model.TrackedArtifact {
	artifacts := make([]model.TrackedArtifact, 0)
	for path, a := range after {
		if b, ok := before[path]; !ok {
			artifacts = append(artifacts, model.TrackedArtifact{Path: path, Kind: a.Kind, Action: "created"})
		} else if b.Kind != a.Kind || b.Mode != a.Mode || b.Size != a.Size || b.ModTimeUnix != a.ModTimeUnix || b.LinkTarget != a.LinkTarget {
			artifacts = append(artifacts, model.TrackedArtifact{Path: path, Kind: a.Kind, Action: "modified"})
		}
	}
	sort.Slice(artifacts, func(i, j int) bool {
		return len(artifacts[i].Path) > len(artifacts[j].Path)
	})
	return artifacts
}

func cleanupTrackedArtifacts(root string, artifacts []model.TrackedArtifact) {
	for _, a := range artifacts {
		if a.Action != "created" {
			continue
		}
		if err := fsx.EnsureWithinRoot(root, a.Path); err != nil {
			continue
		}
		switch a.Kind {
		case "dir":
			_ = os.Remove(a.Path)
		case "file", "symlink":
			_ = os.Remove(a.Path)
		default:
			_ = os.Remove(a.Path)
		}
	}
}

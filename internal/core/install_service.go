package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tianchangNorth/curlmgr/internal/archive"
	"github.com/tianchangNorth/curlmgr/internal/download"
	"github.com/tianchangNorth/curlmgr/internal/fsx"
	"github.com/tianchangNorth/curlmgr/internal/logging"
	"github.com/tianchangNorth/curlmgr/internal/model"
	"github.com/tianchangNorth/curlmgr/internal/platform"
	"github.com/tianchangNorth/curlmgr/internal/security"
	"github.com/tianchangNorth/curlmgr/internal/source"
)

type resolvedInstall struct {
	name                string
	version             string
	downloadURL         string
	sourceRef           model.SourceRef
	cacheName           string
	checksum            string
	preferredBinary     string
	preferredBinaryPath string
}

func (s Service) Install(req InstallRequest) (InstallResult, error) {
	in, err := source.Parse(req.Target)
	if err != nil {
		return InstallResult{}, err
	}

	osName, arch, err := platform.Current()
	if err != nil {
		return InstallResult{}, err
	}

	resolved, err := s.resolveInstallInput(in, osName, arch)
	if err != nil {
		return InstallResult{}, err
	}
	effectiveChecksum := strings.TrimSpace(req.Checksum)
	if effectiveChecksum == "" {
		effectiveChecksum = strings.TrimSpace(resolved.checksum)
	}

	packages, err := s.Store.LoadPackages()
	if err != nil {
		return InstallResult{}, err
	}
	previousPkg, hadPrevious := packages.Packages[resolved.name]
	if hadPrevious && previousPkg.CurrentVersion == resolved.version {
		if result, ok := s.alreadyInstalledResult(previousPkg, resolved); ok {
			return result, nil
		}
	}

	if req.RunScript {
		if in.Kind != source.KindURL {
			return InstallResult{}, fmt.Errorf("--run-script only supports url input")
		}
		if err := validateAllowedDomain(resolved.downloadURL, req.AllowDomains); err != nil {
			return InstallResult{}, err
		}
		if effectiveChecksum == "" {
			return InstallResult{}, fmt.Errorf("--run-script requires --checksum")
		}
		if strings.TrimSpace(req.ScriptShell) == "" {
			req.ScriptShell = "bash"
		}
	}

	cachePath := filepath.Join(s.Paths.Cache, resolved.name, resolved.version, resolved.cacheName)
	if err := download.File(resolved.downloadURL, cachePath); err != nil {
		logging.RecordOperation(s.Store, "install", resolved.name, resolved.version, resolved.downloadURL, "failed", err.Error())
		return InstallResult{}, err
	}
	if effectiveChecksum != "" {
		if err := security.VerifySHA256(cachePath, effectiveChecksum); err != nil {
			logging.RecordOperation(s.Store, "install", resolved.name, resolved.version, resolved.downloadURL, "failed", err.Error())
			return InstallResult{}, err
		}
	}

	appVersionDir := filepath.Join(s.Paths.Apps, resolved.name, resolved.version)
	stagingDir := appVersionDir + ".new"
	_ = os.RemoveAll(stagingDir)
	if err := os.MkdirAll(filepath.Dir(appVersionDir), 0o755); err != nil {
		return InstallResult{}, err
	}
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return InstallResult{}, err
	}

	binName := resolved.name
	if resolved.preferredBinary != "" {
		binName = filepath.Base(resolved.preferredBinary)
	}
	binaryPath := filepath.Join(stagingDir, binName)
	artifacts := []model.TrackedArtifact{}

	if req.RunScript {
		if !req.Yes {
			ok, err := askScriptConfirmation(resolved.downloadURL, req.ScriptShell, effectiveChecksum)
			if err != nil {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, err
			}
			if !ok {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, fmt.Errorf("script execution cancelled by user")
			}
		}
		before, err := snapshotManagedRoot(s.Paths.Root)
		if err != nil {
			_ = os.RemoveAll(stagingDir)
			return InstallResult{}, err
		}
		if err := runManagedScript(cachePath, stagingDir, req.ScriptShell, s.Paths); err != nil {
			_ = os.RemoveAll(stagingDir)
			logging.RecordOperation(s.Store, "install", resolved.name, resolved.version, resolved.downloadURL, "failed", err.Error())
			return InstallResult{}, err
		}
		after, err := snapshotManagedRoot(s.Paths.Root)
		if err != nil {
			_ = os.RemoveAll(stagingDir)
			return InstallResult{}, err
		}
		artifacts = diffTrackedArtifacts(before, after)

		if _, err := os.Stat(binaryPath); err != nil {
			binName = ""
		}
	} else {
		if archive.IsArchive(cachePath) {
			extractDir := filepath.Join(stagingDir, "_extract")
			if err := archive.Extract(cachePath, extractDir); err != nil {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, err
			}
			found, err := archive.FindBinary(extractDir, firstNonEmpty(resolved.preferredBinaryPath, resolved.preferredBinary))
			if err != nil {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, err
			}
			binName = filepath.Base(found)
			binaryPath = filepath.Join(stagingDir, binName)
			if err := copyFile(found, binaryPath); err != nil {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, err
			}
		} else {
			if err := copyFile(cachePath, binaryPath); err != nil {
				_ = os.RemoveAll(stagingDir)
				return InstallResult{}, err
			}
		}
		if err := ensureExecutable(binaryPath); err != nil {
			_ = os.RemoveAll(stagingDir)
			return InstallResult{}, err
		}
	}

	backupDir := appVersionDir + ".old"
	_ = os.RemoveAll(backupDir)
	backupMoved := false
	if _, err := os.Lstat(appVersionDir); err == nil {
		if err := os.Rename(appVersionDir, backupDir); err != nil {
			_ = os.RemoveAll(stagingDir)
			return InstallResult{}, fmt.Errorf("backup existing install: %w", err)
		}
		backupMoved = true
	}
	if err := os.Rename(stagingDir, appVersionDir); err != nil {
		_ = os.RemoveAll(stagingDir)
		restoreInstallRollback(appVersionDir, backupDir, backupMoved, s.Paths, resolved.name, previousPkg, hadPrevious)
		return InstallResult{}, err
	}
	artifacts = normalizeTrackedArtifacts(artifacts, stagingDir, appVersionDir)

	if err := os.MkdirAll(filepath.Join(s.Paths.Apps, resolved.name), 0o755); err != nil {
		restoreInstallRollback(appVersionDir, backupDir, backupMoved, s.Paths, resolved.name, previousPkg, hadPrevious)
		return InstallResult{}, err
	}
	if err := fsx.AtomicSymlink(filepath.Join(s.Paths.Apps, resolved.name, "current"), resolved.version); err != nil {
		restoreInstallRollback(appVersionDir, backupDir, backupMoved, s.Paths, resolved.name, previousPkg, hadPrevious)
		return InstallResult{}, err
	}
	if binName != "" {
		if err := fsx.LinkBinary(s.Paths.Bin, resolved.name, binName); err != nil {
			restoreInstallRollback(appVersionDir, backupDir, backupMoved, s.Paths, resolved.name, previousPkg, hadPrevious)
			return InstallResult{}, err
		}
	} else {
		_ = os.Remove(filepath.Join(s.Paths.Bin, resolved.name))
	}

	pkg := packages.Packages[resolved.name]
	if pkg.Versions == nil {
		pkg.Versions = map[string]model.InstalledVersion{}
	}
	pkg.Name = resolved.name
	pkg.CurrentVersion = resolved.version
	pkg.BinName = binName
	pkg.Source = resolved.sourceRef
	if req.RunScript {
		pkg.InstallKind = "script"
		pkg.Managed = true
		pkg.Script = &model.ScriptMeta{
			SourceURL:      resolved.downloadURL,
			Shell:          req.ScriptShell,
			Checksum:       effectiveChecksum,
			AllowedDomains: req.AllowDomains,
			ExecutedAt:     time.Now().UTC(),
		}
	} else if archive.IsArchive(cachePath) {
		pkg.InstallKind = "archive"
		pkg.Managed = false
	} else {
		pkg.InstallKind = "binary"
		pkg.Managed = false
	}
	pkg.Versions[resolved.version] = model.InstalledVersion{
		Version:     resolved.version,
		InstallPath: appVersionDir,
		InstalledAt: time.Now().UTC(),
		SourceURL:   resolved.downloadURL,
		Artifacts:   artifacts,
	}
	pkg.UpdatedAt = time.Now().UTC()
	packages.Packages[resolved.name] = pkg
	if err := s.Store.SavePackages(packages); err != nil {
		restoreInstallRollback(appVersionDir, backupDir, backupMoved, s.Paths, resolved.name, previousPkg, hadPrevious)
		return InstallResult{}, err
	}
	_ = os.RemoveAll(backupDir)

	logging.RecordOperation(s.Store, "install", resolved.name, resolved.version, resolved.downloadURL, "success", "")
	return InstallResult{Name: resolved.name, Version: resolved.version, Binary: filepath.Join(s.Paths.Bin, resolved.name), Source: resolved.downloadURL, Installed: true}, nil
}

func (s Service) alreadyInstalledResult(pkg model.PackageState, resolved resolvedInstall) (InstallResult, bool) {
	appVersionDir := filepath.Join(s.Paths.Apps, resolved.name, resolved.version)
	if _, err := os.Stat(appVersionDir); err != nil {
		return InstallResult{}, false
	}
	if pkg.BinName != "" {
		if _, err := os.Stat(filepath.Join(s.Paths.Bin, resolved.name)); err != nil {
			return InstallResult{}, false
		}
	}
	return InstallResult{
		Name:      resolved.name,
		Version:   resolved.version,
		Binary:    filepath.Join(s.Paths.Bin, resolved.name),
		Source:    resolved.downloadURL,
		Installed: false,
	}, true
}

func restoreInstallRollback(appVersionDir, backupDir string, backupMoved bool, paths fsx.Paths, name string, previousPkg model.PackageState, hadPrevious bool) {
	_ = os.RemoveAll(appVersionDir)
	if backupMoved {
		_ = os.Rename(backupDir, appVersionDir)
	}
	if hadPrevious {
		_ = fsx.AtomicSymlink(filepath.Join(paths.Apps, name, "current"), previousPkg.CurrentVersion)
		if previousPkg.BinName != "" {
			_ = fsx.LinkBinary(paths.Bin, name, previousPkg.BinName)
		} else {
			_ = os.Remove(filepath.Join(paths.Bin, name))
		}
		return
	}
	_ = os.Remove(filepath.Join(paths.Apps, name, "current"))
	_ = os.Remove(filepath.Join(paths.Bin, name))
}

func normalizeTrackedArtifacts(artifacts []model.TrackedArtifact, stagingDir, appVersionDir string) []model.TrackedArtifact {
	out := make([]model.TrackedArtifact, 0, len(artifacts))
	stagingDir = filepath.Clean(stagingDir)
	appVersionDir = filepath.Clean(appVersionDir)
	for _, a := range artifacts {
		path := filepath.Clean(a.Path)
		if path == stagingDir {
			path = appVersionDir
		} else if rel, err := filepath.Rel(stagingDir, path); err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
			path = filepath.Join(appVersionDir, rel)
		}
		a.Path = path
		out = append(out, a)
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (s Service) resolveInstallInput(in source.Input, osName, arch string) (resolvedInstall, error) {
	var out resolvedInstall
	switch in.Kind {
	case source.KindURL:
		out.name = inferNameFromURL(in.URL)
		out.version = time.Now().UTC().Format("20060102150405")
		out.downloadURL = in.URL
		out.sourceRef = model.SourceRef{Type: "url", URL: in.URL}
		out.cacheName = filepath.Base(in.URL)
	case source.KindGitHub:
		rel, err := download.LatestRelease(in.Repo)
		if err != nil {
			return out, err
		}
		asset, err := download.SelectAsset(rel.Assets, osName, arch)
		if err != nil {
			return out, err
		}
		out.name = in.Name
		out.version = strings.TrimPrefix(rel.TagName, "v")
		if strings.TrimSpace(out.version) == "" {
			out.version = inferVersionFromName(asset.Name)
		}
		out.downloadURL = asset.URL
		out.sourceRef = model.SourceRef{Type: "github_release", Repo: in.Repo}
		out.cacheName = asset.Name
	case source.KindManifest:
		manifestPath := filepath.Join(s.Paths.Manifests, in.Name+".yaml")
		m, err := source.LoadManifest(manifestPath)
		if err != nil {
			return out, fmt.Errorf("local manifest not found for %s (registry not enabled in v0.1): %w", in.Name, err)
		}
		out.name = sanitizeName(m.Name)
		out.version = m.Version
		out.checksum = strings.TrimSpace(m.Checksum.SHA256)
		out.preferredBinary = strings.TrimSpace(m.Install.Bin)
		out.preferredBinaryPath = strings.TrimSpace(m.Install.BinaryPath)
		if out.version == "" {
			out.version = time.Now().UTC().Format("20060102150405")
		}
		if m.Source.Type == "github_release" && m.Source.Repo != "" {
			rel, err := download.LatestRelease(m.Source.Repo)
			if err != nil {
				return out, err
			}
			asset, err := download.SelectAsset(rel.Assets, osName, arch, m.Asset.Pattern)
			if err != nil {
				return out, err
			}
			out.downloadURL = asset.URL
			out.cacheName = asset.Name
			out.sourceRef = model.SourceRef{Type: "github_release", Repo: m.Source.Repo}
		} else if m.Source.Type == "url" && m.Source.URL != "" {
			out.downloadURL = m.Source.URL
			out.cacheName = filepath.Base(m.Source.URL)
			out.sourceRef = model.SourceRef{Type: "url", URL: m.Source.URL}
		} else {
			return out, fmt.Errorf("unsupported manifest source")
		}
	default:
		return out, fmt.Errorf("unsupported input kind: %s", in.Kind)
	}
	return out, nil
}

func runManagedScript(scriptPath, stagingDir, shell string, paths fsx.Paths) error {
	homeDir := filepath.Join(stagingDir, ".home")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		return err
	}
	cmd := exec.Command(shell, scriptPath)
	cmd.Dir = stagingDir
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"HOME="+homeDir,
		"PATH="+paths.Bin+":/usr/bin:/bin",
		"CURLMGR_ROOT="+paths.Root,
		"CURLMGR_APP_DIR="+stagingDir,
		"PREFIX="+stagingDir,
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run script: %w", err)
	}
	return nil
}

func (s Service) List() ([]ListItem, error) {
	packages, err := s.Store.LoadPackages()
	if err != nil {
		return nil, err
	}
	items := make([]ListItem, 0, len(packages.Packages))
	for name, pkg := range packages.Packages {
		sourceValue := pkg.Source.Type
		if pkg.Source.Repo != "" {
			sourceValue = pkg.Source.Repo
		} else if pkg.Source.URL != "" {
			sourceValue = pkg.Source.URL
		}
		status := statusFromPaths(filepath.Join(s.Paths.Apps, name, pkg.CurrentVersion), filepath.Join(s.Paths.Bin, name))
		if pkg.InstallKind == "script" && pkg.Managed {
			status = "installed(managed-script)"
		}
		items = append(items, ListItem{
			Name:    name,
			Version: pkg.CurrentVersion,
			Source:  sourceValue,
			Status:  status,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (s Service) Info(name string) (Info, error) {
	packages, err := s.Store.LoadPackages()
	if err != nil {
		return Info{}, err
	}
	pkg, ok := packages.Packages[name]
	if !ok {
		return Info{}, fmt.Errorf("package not installed: %s", name)
	}
	versions := make([]string, 0, len(pkg.Versions))
	for v := range pkg.Versions {
		versions = append(versions, v)
	}
	sort.Strings(versions)
	cur := pkg.Versions[pkg.CurrentVersion]
	sourceValue := pkg.Source.Type
	if pkg.Source.Repo != "" {
		sourceValue = pkg.Source.Repo
	} else if pkg.Source.URL != "" {
		sourceValue = pkg.Source.URL
	}
	scriptSource := ""
	if pkg.Script != nil {
		scriptSource = pkg.Script.SourceURL
	}
	return Info{
		Name:              pkg.Name,
		CurrentVersion:    pkg.CurrentVersion,
		InstalledVersions: versions,
		InstallPath:       cur.InstallPath,
		BinaryPath:        filepath.Join(s.Paths.Bin, pkg.Name),
		Source:            sourceValue,
		InstalledAt:       cur.InstalledAt.Format(time.RFC3339),
		InstallKind:       pkg.InstallKind,
		Managed:           pkg.Managed,
		ArtifactsCount:    len(cur.Artifacts),
		ScriptSource:      scriptSource,
	}, nil
}

func (s Service) Update(name string) (InstallResult, bool, error) {
	packages, err := s.Store.LoadPackages()
	if err != nil {
		return InstallResult{}, false, err
	}
	pkg, ok := packages.Packages[name]
	if !ok {
		return InstallResult{}, false, fmt.Errorf("package not installed: %s", name)
	}

	if pkg.InstallKind == "script" && pkg.Managed {
		if pkg.Script == nil || strings.TrimSpace(pkg.Script.SourceURL) == "" {
			return InstallResult{}, false, fmt.Errorf("script metadata missing, please reinstall")
		}
		res, err := s.Install(InstallRequest{
			Target:       pkg.Script.SourceURL,
			Checksum:     pkg.Script.Checksum,
			RunScript:    true,
			Yes:          true,
			AllowDomains: pkg.Script.AllowedDomains,
			ScriptShell:  pkg.Script.Shell,
		})
		if err != nil {
			return InstallResult{}, false, err
		}
		return res, true, nil
	}

	switch pkg.Source.Type {
	case "github_release":
		rel, err := download.LatestRelease(pkg.Source.Repo)
		if err != nil {
			return InstallResult{}, false, err
		}
		latest := strings.TrimPrefix(rel.TagName, "v")
		if latest == "" {
			latest = inferVersionFromName(rel.Name)
		}
		if latest == pkg.CurrentVersion {
			return InstallResult{}, false, nil
		}
		res, err := s.Install(InstallRequest{Target: pkg.Source.Repo})
		if err != nil {
			return InstallResult{}, false, err
		}
		return res, true, nil
	case "url":
		res, err := s.Install(InstallRequest{Target: pkg.Source.URL})
		if err != nil {
			return InstallResult{}, false, err
		}
		return res, true, nil
	default:
		return InstallResult{}, false, fmt.Errorf("update unsupported source type: %s", pkg.Source.Type)
	}
}

func (s Service) Uninstall(name string, purge bool) error {
	packages, err := s.Store.LoadPackages()
	if err != nil {
		return err
	}
	pkg, ok := packages.Packages[name]
	if !ok {
		return fmt.Errorf("package not installed: %s", name)
	}

	appDir := filepath.Join(s.Paths.Apps, name)
	if err := fsx.EnsureWithinRoot(s.Paths.Root, appDir); err != nil {
		return err
	}
	if pkg.InstallKind == "script" && pkg.Managed {
		cur, ok := pkg.Versions[pkg.CurrentVersion]
		if ok {
			cleanupTrackedArtifacts(s.Paths.Root, cur.Artifacts)
		}
	}
	if pkg.BinName != "" {
		if err := fsx.EnsureWithinRoot(s.Paths.Root, filepath.Join(s.Paths.Bin, name)); err != nil {
			return err
		}
		_ = os.Remove(filepath.Join(s.Paths.Bin, name))
	}
	if err := os.RemoveAll(appDir); err != nil {
		return err
	}
	if purge {
		_ = os.RemoveAll(filepath.Join(s.Paths.Cache, name))
		_ = os.Remove(filepath.Join(s.Paths.Manifests, name+".yaml"))
	}
	delete(packages.Packages, name)
	if err := s.Store.SavePackages(packages); err != nil {
		return err
	}
	logging.RecordOperation(s.Store, "uninstall", name, pkg.CurrentVersion, pkg.Source.Type, "success", "")
	return nil
}

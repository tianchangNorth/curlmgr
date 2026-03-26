package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"curlmgr/internal/archive"
	"curlmgr/internal/download"
	"curlmgr/internal/fsx"
	"curlmgr/internal/logging"
	"curlmgr/internal/model"
	"curlmgr/internal/platform"
	"curlmgr/internal/security"
	"curlmgr/internal/source"
)

func (s Service) Install(req InstallRequest) (InstallResult, error) {
	in, err := source.Parse(req.Target)
	if err != nil {
		return InstallResult{}, err
	}

	osName, arch, err := platform.Current()
	if err != nil {
		return InstallResult{}, err
	}

	var (
		name        string
		version     string
		downloadURL string
		sourceRef   model.SourceRef
		cacheName   string
	)

	switch in.Kind {
	case source.KindURL:
		name = inferNameFromURL(in.URL)
		version = time.Now().UTC().Format("20060102150405")
		downloadURL = in.URL
		sourceRef = model.SourceRef{Type: "url", URL: in.URL}
		cacheName = filepath.Base(in.URL)
	case source.KindGitHub:
		rel, err := download.LatestRelease(in.Repo)
		if err != nil {
			return InstallResult{}, err
		}
		asset, err := download.SelectAsset(rel.Assets, osName, arch)
		if err != nil {
			return InstallResult{}, err
		}
		name = in.Name
		version = strings.TrimPrefix(rel.TagName, "v")
		if strings.TrimSpace(version) == "" {
			version = inferVersionFromName(asset.Name)
		}
		downloadURL = asset.URL
		sourceRef = model.SourceRef{Type: "github_release", Repo: in.Repo}
		cacheName = asset.Name
	case source.KindManifest:
		manifestPath := filepath.Join(s.Paths.Manifests, in.Name+".yaml")
		m, err := source.LoadManifest(manifestPath)
		if err != nil {
			return InstallResult{}, fmt.Errorf("local manifest not found for %s (registry not enabled in v0.1): %w", in.Name, err)
		}
		name = sanitizeName(m.Name)
		version = m.Version
		if version == "" {
			version = time.Now().UTC().Format("20060102150405")
		}
		if m.Source.Type == "github_release" && m.Source.Repo != "" {
			rel, err := download.LatestRelease(m.Source.Repo)
			if err != nil {
				return InstallResult{}, err
			}
			asset, err := download.SelectAsset(rel.Assets, osName, arch)
			if err != nil {
				return InstallResult{}, err
			}
			downloadURL = asset.URL
			cacheName = asset.Name
			sourceRef = model.SourceRef{Type: "github_release", Repo: m.Source.Repo}
		} else if m.Source.Type == "url" && m.Source.URL != "" {
			downloadURL = m.Source.URL
			cacheName = filepath.Base(m.Source.URL)
			sourceRef = model.SourceRef{Type: "url", URL: m.Source.URL}
		} else {
			return InstallResult{}, fmt.Errorf("unsupported manifest source")
		}
		if req.Checksum == "" {
			req.Checksum = strings.TrimSpace(m.Checksum.SHA256)
		}
	default:
		return InstallResult{}, fmt.Errorf("unsupported input kind: %s", in.Kind)
	}

	cachePath := filepath.Join(s.Paths.Cache, name, version, cacheName)
	if err := download.File(downloadURL, cachePath); err != nil {
		logging.RecordOperation(s.Store, "install", name, version, downloadURL, "failed", err.Error())
		return InstallResult{}, err
	}
	if req.Checksum != "" {
		if err := security.VerifySHA256(cachePath, req.Checksum); err != nil {
			logging.RecordOperation(s.Store, "install", name, version, downloadURL, "failed", err.Error())
			return InstallResult{}, err
		}
	}

	appVersionDir := filepath.Join(s.Paths.Apps, name, version)
	stagingDir := appVersionDir + ".new"
	_ = os.RemoveAll(stagingDir)
	if err := os.MkdirAll(stagingDir, 0o755); err != nil {
		return InstallResult{}, err
	}

	binName := name
	binaryPath := filepath.Join(stagingDir, binName)
	if archive.IsArchive(cachePath) {
		extractDir := filepath.Join(stagingDir, "_extract")
		if err := archive.Extract(cachePath, extractDir); err != nil {
			_ = os.RemoveAll(stagingDir)
			return InstallResult{}, err
		}
		found, err := archive.FindBinary(extractDir, "")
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

	_ = os.RemoveAll(appVersionDir)
	if err := os.Rename(stagingDir, appVersionDir); err != nil {
		_ = os.RemoveAll(stagingDir)
		return InstallResult{}, err
	}

	if err := os.MkdirAll(filepath.Join(s.Paths.Apps, name), 0o755); err != nil {
		return InstallResult{}, err
	}
	if err := fsx.AtomicSymlink(filepath.Join(s.Paths.Apps, name, "current"), version); err != nil {
		return InstallResult{}, err
	}
	if err := fsx.LinkBinary(s.Paths.Bin, name, binName); err != nil {
		return InstallResult{}, err
	}

	packages, err := s.Store.LoadPackages()
	if err != nil {
		return InstallResult{}, err
	}
	pkg := packages.Packages[name]
	if pkg.Versions == nil {
		pkg.Versions = map[string]model.InstalledVersion{}
	}
	pkg.Name = name
	pkg.CurrentVersion = version
	pkg.BinName = binName
	pkg.Source = sourceRef
	pkg.Versions[version] = model.InstalledVersion{
		Version:     version,
		InstallPath: appVersionDir,
		InstalledAt: time.Now().UTC(),
		SourceURL:   downloadURL,
	}
	pkg.UpdatedAt = time.Now().UTC()
	packages.Packages[name] = pkg
	if err := s.Store.SavePackages(packages); err != nil {
		return InstallResult{}, err
	}

	logging.RecordOperation(s.Store, "install", name, version, downloadURL, "success", "")
	return InstallResult{Name: name, Version: version, Binary: filepath.Join(s.Paths.Bin, name), Source: downloadURL, Installed: true}, nil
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
	return Info{
		Name:              pkg.Name,
		CurrentVersion:    pkg.CurrentVersion,
		InstalledVersions: versions,
		InstallPath:       cur.InstallPath,
		BinaryPath:        filepath.Join(s.Paths.Bin, pkg.Name),
		Source:            sourceValue,
		InstalledAt:       cur.InstalledAt.Format(time.RFC3339),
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
	if err := fsx.EnsureWithinRoot(s.Paths.Root, filepath.Join(s.Paths.Bin, name)); err != nil {
		return err
	}
	_ = os.Remove(filepath.Join(s.Paths.Bin, name))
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

package download

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"
)

type ReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type Release struct {
	TagName    string         `json:"tag_name"`
	Name       string         `json:"name"`
	Prerelease bool           `json:"prerelease"`
	Assets     []ReleaseAsset `json:"assets"`
}

func LatestRelease(repo string) (Release, error) {
	u := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return Release{}, fmt.Errorf("build github request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "curlmgr")
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("request github release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Release{}, fmt.Errorf("github api failed: status %d", resp.StatusCode)
	}
	var r Release
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Release{}, fmt.Errorf("decode github release: %w", err)
	}
	return r, nil
}

func SelectAsset(assets []ReleaseAsset, osName, arch string, patterns ...string) (ReleaseAsset, error) {
	if len(assets) == 0 {
		return ReleaseAsset{}, fmt.Errorf("no assets in release")
	}
	pattern := ""
	if len(patterns) > 0 {
		pattern = strings.TrimSpace(patterns[0])
	}
	if pattern != "" {
		filtered := make([]ReleaseAsset, 0, len(assets))
		for _, a := range assets {
			if assetMatchesPattern(a.Name, pattern) {
				filtered = append(filtered, a)
			}
		}
		if len(filtered) == 0 {
			return ReleaseAsset{}, fmt.Errorf("no release asset matches pattern %q", pattern)
		}
		assets = filtered
	}
	if usable := filterInstallableAssets(assets); len(usable) > 0 {
		assets = usable
	} else {
		return ReleaseAsset{}, fmt.Errorf("no installable release assets")
	}
	needle1 := strings.ToLower(osName + "_" + arch)
	needle2 := strings.ToLower(osName + "-" + arch)
	needle3 := strings.ToLower(osName)
	needle4 := strings.ToLower(arch)

	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if strings.Contains(name, needle1) || strings.Contains(name, needle2) {
			return a, nil
		}
	}
	for _, a := range assets {
		name := strings.ToLower(a.Name)
		if strings.Contains(name, needle3) && strings.Contains(name, needle4) {
			return a, nil
		}
	}
	if len(assets) == 1 {
		return assets[0], nil
	}
	return ReleaseAsset{}, fmt.Errorf("cannot select asset for %s/%s", osName, arch)
}

func assetMatchesPattern(name, pattern string) bool {
	name = strings.TrimSpace(name)
	pattern = strings.TrimSpace(pattern)
	if name == "" || pattern == "" {
		return false
	}
	if strings.ContainsAny(pattern, "*?[") {
		if ok, err := path.Match(pattern, name); err == nil && ok {
			return true
		}
	}
	return strings.Contains(strings.ToLower(name), strings.ToLower(pattern))
}

func filterInstallableAssets(assets []ReleaseAsset) []ReleaseAsset {
	out := make([]ReleaseAsset, 0, len(assets))
	for _, a := range assets {
		if !isLikelySidecarAsset(a.Name) {
			out = append(out, a)
		}
	}
	return out
}

func isLikelySidecarAsset(name string) bool {
	lower := strings.ToLower(name)
	sidecarSuffixes := []string{".sha256", ".sha256sum", ".sha512", ".sha512sum", ".sig", ".asc", ".pem"}
	for _, suffix := range sidecarSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	sidecarNames := []string{"checksums.txt", "sha256sums", "sha256sums.txt", "sha512sums", "sha512sums.txt"}
	for _, sidecar := range sidecarNames {
		if lower == sidecar {
			return true
		}
	}
	return false
}

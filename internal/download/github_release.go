package download

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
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

func SelectAsset(assets []ReleaseAsset, osName, arch string) (ReleaseAsset, error) {
	if len(assets) == 0 {
		return ReleaseAsset{}, fmt.Errorf("no assets in release")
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

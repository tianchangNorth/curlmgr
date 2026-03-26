package source

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Source  struct {
		Type string `yaml:"type"`
		Repo string `yaml:"repo"`
		URL  string `yaml:"url"`
	} `yaml:"source"`
	Asset struct {
		Pattern string `yaml:"pattern"`
	} `yaml:"asset"`
	Install struct {
		Type       string `yaml:"type"`
		Bin        string `yaml:"bin"`
		BinaryPath string `yaml:"binary_path"`
	} `yaml:"install"`
	Checksum struct {
		SHA256 string `yaml:"sha256"`
	} `yaml:"checksum"`
}

func LoadManifest(path string) (Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest: %w", err)
	}
	var m Manifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return Manifest{}, fmt.Errorf("parse manifest: %w", err)
	}
	if m.Name == "" {
		return Manifest{}, fmt.Errorf("manifest missing name")
	}
	return m, nil
}

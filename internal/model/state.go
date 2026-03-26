package model

import "time"

type SourceRef struct {
	Type string `json:"type"`
	URL  string `json:"url,omitempty"`
	Repo string `json:"repo,omitempty"`
}

type InstalledVersion struct {
	Version     string    `json:"version"`
	InstallPath string    `json:"install_path"`
	InstalledAt time.Time `json:"installed_at"`
	SourceURL   string    `json:"source_url,omitempty"`
}

type PackageState struct {
	Name           string                      `json:"name"`
	CurrentVersion string                      `json:"current_version"`
	BinName        string                      `json:"bin_name"`
	Source         SourceRef                   `json:"source"`
	Versions       map[string]InstalledVersion `json:"versions"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

type PackagesState struct {
	Packages map[string]PackageState `json:"packages"`
}

type OperationRecord struct {
	Action    string    `json:"action"`
	Package   string    `json:"package"`
	Version   string    `json:"version,omitempty"`
	Source    string    `json:"source,omitempty"`
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

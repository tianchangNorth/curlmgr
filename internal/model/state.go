package model

import "time"

type SourceRef struct {
	Type string `json:"type"`
	URL  string `json:"url,omitempty"`
	Repo string `json:"repo,omitempty"`
}

type TrackedArtifact struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Action string `json:"action"`
}

type ScriptMeta struct {
	SourceURL      string    `json:"source_url"`
	Shell          string    `json:"shell"`
	Checksum       string    `json:"checksum"`
	AllowedDomains []string  `json:"allowed_domains,omitempty"`
	ExecutedAt     time.Time `json:"executed_at"`
}

type InstalledVersion struct {
	Version     string            `json:"version"`
	InstallPath string            `json:"install_path"`
	InstalledAt time.Time         `json:"installed_at"`
	SourceURL   string            `json:"source_url,omitempty"`
	Artifacts   []TrackedArtifact `json:"artifacts,omitempty"`
}

type PackageState struct {
	Name           string                      `json:"name"`
	CurrentVersion string                      `json:"current_version"`
	BinName        string                      `json:"bin_name"`
	Source         SourceRef                   `json:"source"`
	Versions       map[string]InstalledVersion `json:"versions"`
	InstallKind    string                      `json:"install_kind,omitempty"`
	Managed        bool                        `json:"managed,omitempty"`
	Script         *ScriptMeta                 `json:"script,omitempty"`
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

package core

type InstallRequest struct {
	Target       string
	Checksum     string
	RunScript    bool
	Yes          bool
	AllowDomains []string
	ScriptShell  string
}

type InstallResult struct {
	Name      string
	Version   string
	Binary    string
	Source    string
	Installed bool
}

type ListItem struct {
	Name    string
	Version string
	Source  string
	Status  string
}

type Info struct {
	Name              string
	CurrentVersion    string
	InstalledVersions []string
	InstallPath       string
	BinaryPath        string
	Source            string
	InstalledAt       string
	InstallKind       string
	Managed           bool
	ArtifactsCount    int
	ScriptSource      string
}

package core

type InstallRequest struct {
	Target   string
	Checksum string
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
}

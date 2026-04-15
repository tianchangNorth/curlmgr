# curlmgr

**English** | [简体中文](README.zh-CN.md)

curlmgr, short for Curl Manager, is a lightweight CLI package manager for command-line tools distributed through direct URLs, GitHub Releases, local manifests, or explicit install scripts.

It is designed for the messy middle ground between "download a binary by hand" and "use a full system package manager". curlmgr gives those downloaded CLI tools a predictable install layout, local metadata, updates, uninstall support, source visibility, checksum verification, and a safer alternative to untracked `curl | bash` workflows.

curlmgr is not intended to replace Homebrew, apt, dnf, pacman, or other system package managers. It focuses on user-space management for standalone CLI tools.

## Status

Current version: `V0.1`, MVP stage.

Implemented commands:

| Command | Description |
|---|---|
| `cm install <name|owner/repo|url>` | Install from a local manifest, GitHub Release, or URL |
| `cm list` | List installed packages |
| `cm info <name>` | Show package details |
| `cm update <name>` | Update one package |
| `cm uninstall <name> [--purge]` | Uninstall one package |

The current scope is the core install/update/uninstall loop. Registry search, multi-version switching, rollback, and export/import are planned for later versions.

## When To Use It

curlmgr works well for:

- Single-file CLI tools published through GitHub Releases.
- `.tar.gz`, `.tgz`, and `.zip` CLI archives.
- Internal tools distributed through direct download URLs.
- User-space installs that should not require root permissions.
- Tools that need a manifest to pin source, version, checksum, and binary path.

curlmgr is not a good fit for:

- Packages that need system dependency resolution.
- Complex source builds.
- GUI applications.
- System services.
- Install scripts that require real sandboxing or privileged system changes.

## Requirements

- Go 1.22+ for building from source.
- macOS or Linux.
- `~/.curlmgr/bin` should be added to `PATH` for installed tools.

Supported platform detection:

| OS | Architecture |
|---|---|
| `darwin` | `amd64`, `arm64` |
| `linux` | `amd64`, `arm64` |

## Install curlmgr

The recommended installation path is a prebuilt archive from GitHub Releases.

Release assets use this naming format:

```text
curlmgr_<version>_<os>_<arch>.tar.gz
```

Examples:

```text
curlmgr_0.1.0_darwin_arm64.tar.gz
curlmgr_0.1.0_darwin_amd64.tar.gz
curlmgr_0.1.0_linux_arm64.tar.gz
curlmgr_0.1.0_linux_amd64.tar.gz
checksums.txt
```

Each archive contains:

```text
cm
README.md
README.zh-CN.md
LICENSE
```

### Install Script

For better visibility, download the script first and review it before running:

```bash
curl -fsSLO https://raw.githubusercontent.com/tianchangNorth/curlmgr/main/install.sh
sh install.sh
```

By default, the script installs the latest release to:

```text
~/.local/bin/cm
```

Install a specific version:

```bash
CURLMGR_VERSION=v0.1.0 sh install.sh
```

Install to a custom directory:

```bash
CURLMGR_INSTALL_DIR="$HOME/bin" sh install.sh
```

The script downloads the matching release archive and `checksums.txt`, verifies sha256, and installs `cm`.

### Manual Install

Example for macOS arm64:

```bash
version="0.1.0"
asset="curlmgr_${version}_darwin_arm64.tar.gz"

curl -fsSLO "https://github.com/tianchangNorth/curlmgr/releases/download/v${version}/${asset}"
curl -fsSLO "https://github.com/tianchangNorth/curlmgr/releases/download/v${version}/checksums.txt"
grep "  ${asset}$" checksums.txt
shasum -a 256 "${asset}"
tar -xzf "${asset}"
install -m 0755 "curlmgr_${version}_darwin_arm64/cm" "$HOME/.local/bin/cm"
```

Linux users can replace `darwin_arm64` with `linux_amd64` or `linux_arm64` and use `sha256sum` for verification.

### go install

If you already have Go installed:

```bash
go install github.com/tianchangNorth/curlmgr/cmd/cm@latest
```

This is convenient for developers. Most users should prefer prebuilt release archives.

## Build From Source

```bash
go mod tidy
go test ./...
go build -o cm ./cmd/cm
```

If your default Go cache is restricted, use a temporary cache:

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go build -o cm ./cmd/cm
```

## PATH Setup

curlmgr links installed tools into:

```text
~/.curlmgr/bin/
```

Add it to your shell path.

zsh:

```bash
echo 'export PATH="$HOME/.curlmgr/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

bash:

```bash
echo 'export PATH="$HOME/.curlmgr/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

## Quick Start

Show help:

```bash
./cm --help
```

Install from a GitHub Release:

```bash
./cm install jqlang/jq
```

List installed packages:

```bash
./cm list
```

Show package details:

```bash
./cm info jq
```

Update a package:

```bash
./cm update jq
```

Uninstall a package:

```bash
./cm uninstall jq
```

Remove package cache and local manifest too:

```bash
./cm uninstall jq --purge
```

## Commands

### install

```bash
cm install <name|owner/repo|url> [flags]
```

Input resolution:

| Input | Example | Resolution |
|---|---|---|
| `<name>` | `jq` | Reads `~/.curlmgr/manifests/jq.yaml` |
| `<owner/repo>` | `jqlang/jq` | Queries GitHub latest release |
| `<url>` | `https://example.com/tool.tar.gz` | Downloads directly |

Common flags:

| Flag | Description |
|---|---|
| `--checksum <sha256>` | Expected sha256 of the downloaded file |
| `--run-script` | Explicitly run a downloaded install script |
| `--allow-domain <domain>` | Allowed script source domain, repeatable |
| `--script-shell <shell>` | Shell used for script mode, default `bash` |
| `--yes` | Skip interactive confirmation before script execution |

Install a direct binary:

```bash
cm install https://example.com/mytool
```

Install an archive:

```bash
cm install https://example.com/mytool-darwin-arm64.tar.gz
```

Install with checksum:

```bash
cm install https://example.com/mytool --checksum 0123456789abcdef...
```

If the same version is already installed and both the version directory and bin link are valid, curlmgr skips the reinstall:

```text
Already installed <name>@<version>
```

### list

```bash
cm list
```

Output columns:

| Column | Description |
|---|---|
| `NAME` | Package name |
| `VERSION` | Current version |
| `SOURCE` | Source repo, URL, or source type |
| `STATUS` | Install status |

Common statuses:

| Status | Description |
|---|---|
| `installed` | Version directory and bin link exist |
| `broken` | Version directory exists but bin link is missing or invalid |
| `missing` | Current version directory is missing |
| `installed(managed-script)` | Installed through managed script mode |

### info

```bash
cm info <name>
```

The command prints:

- Name
- Current version
- Installed versions
- Install path
- Bin path
- Source
- Installed time
- Install kind
- Script metadata when available
- Tracked artifact count

### update

```bash
cm update <name>
```

Update behavior:

- GitHub Release sources query the latest release and compare versions.
- URL sources are downloaded again and use a timestamp version.
- Script sources reuse the saved script URL, checksum, allow-list, and shell.

Only single-package updates are supported in `V0.1`.

### uninstall

```bash
cm uninstall <name>
cm uninstall <name> --purge
```

Default uninstall removes:

- `~/.curlmgr/apps/<name>/`
- `~/.curlmgr/bin/<name>`
- Local state entry

`--purge` also removes:

- `~/.curlmgr/cache/<name>/`
- `~/.curlmgr/manifests/<name>.yaml`

For packages installed through script mode, curlmgr cleans up recorded `created` artifacts. It does not delete `modified` artifacts, which avoids removing files that existed before the script ran.

## Manifest

Local manifests live in:

```text
~/.curlmgr/manifests/<name>.yaml
```

Installing by name:

```bash
cm install jq
```

reads:

```text
~/.curlmgr/manifests/jq.yaml
```

### URL Manifest

```yaml
name: mytool
version: 1.0.0

source:
  type: url
  url: https://example.com/releases/mytool-darwin-arm64.tar.gz

install:
  binary_path: bin/mytool

checksum:
  sha256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
```

### GitHub Release Manifest

```yaml
name: fd
version: 10.2.0

source:
  type: github_release
  repo: sharkdp/fd

asset:
  pattern: "*darwin-arm64*.tar.gz"

install:
  binary_path: fd

checksum:
  sha256: "<optional>"
```

### Manifest Fields

| Field | Required | Description |
|---|---|---|
| `name` | Yes | Package name and default bin link name |
| `version` | No | Install version, timestamp if empty |
| `source.type` | Yes | `url` or `github_release` |
| `source.url` | Required for URL | Download URL |
| `source.repo` | Required for GitHub | `owner/repo` |
| `asset.pattern` | No | GitHub Release asset filter |
| `install.bin` | No | Expected binary file name |
| `install.binary_path` | No | Relative binary path inside an archive |
| `checksum.sha256` | No | sha256 of the downloaded file |

`asset.pattern` supports glob syntax:

```yaml
asset:
  pattern: "*linux-amd64*.tar.gz"
```

If the pattern is not a glob, curlmgr also supports case-insensitive substring matching.

## Install Flow

A normal install roughly follows these steps:

1. Parse the input.
2. Read a manifest or GitHub Release metadata.
3. Select an asset for the current platform.
4. Download to `~/.curlmgr/cache/<name>/<version>/`.
5. Verify sha256 when a checksum is configured.
6. Extract the archive when needed.
7. Select the binary from manifest data or heuristics.
8. Write the version directory under `~/.curlmgr/apps/<name>/<version>/`.
9. Switch `~/.curlmgr/apps/<name>/current`.
10. Create or update `~/.curlmgr/bin/<name>`.
11. Write `packages.json` and `operations.json`.

The commit phase attempts to keep the previously installed version usable. Reinstalling the same complete version is skipped.

## Local Data Directory

Runtime root:

```text
~/.curlmgr/
```

Layout:

```text
~/.curlmgr/
  apps/
    jq/
      1.7.1/
      current -> 1.7.1
  bin/
    jq -> ../apps/jq/current/jq
  cache/
    jq/
      1.7.1/
  logs/
  state/
    packages.json
    operations.json
  manifests/
    jq.yaml
  registry/
```

Directory meanings:

| Directory | Description |
|---|---|
| `apps/` | Installed version directories |
| `bin/` | User PATH symlinks |
| `cache/` | Download cache |
| `logs/` | Reserved log directory |
| `state/` | Local JSON state |
| `manifests/` | Local manifests |
| `registry/` | Reserved for registry support |

## Security Model

curlmgr reduces the risk and disorder of ad-hoc CLI downloads, but it does not provide a system-level sandbox.

### Default Behavior

- Remote scripts are not executed by default.
- Implicit `curl | bash` is not supported.
- checksum is optional, but strongly recommended for URL and manifest installs.
- `.zip`, `.tar.gz`, and `.tgz` extraction blocks path traversal.
- Managed installs are kept under `~/.curlmgr`.
- GitHub Release asset selection filters common sidecar files such as `.sha256`, `.sig`, and `.asc`.
- Downloads use a 10 minute timeout and a 512 MB default size limit.

### Script Mode

Script mode must be explicitly enabled:

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com
```

Without `--yes`, curlmgr shows the source, shell, and sha256 before asking for confirmation.

Skip confirmation:

```bash
cm install https://example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com \
  --yes
```

Script execution environment:

| Variable | Meaning |
|---|---|
| `HOME` | Temporary home under the staging directory |
| `PATH` | `~/.curlmgr/bin:/usr/bin:/bin` |
| `CURLMGR_ROOT` | curlmgr root |
| `CURLMGR_APP_DIR` | Current staging directory |
| `PREFIX` | Current staging directory |

Important notes:

- Script mode is not a container, VM, or seccomp sandbox.
- Scripts still run as the current user.
- curlmgr records created and modified files inside `~/.curlmgr`.
- Uninstall only removes script-created artifacts.
- Use script mode only for trusted sources and pin checksums.

## Update Strategy

GitHub Release source:

- Queries `https://api.github.com/repos/<owner>/<repo>/releases/latest`.
- Uses `tag_name` without a leading `v` as the version.
- Reports already up to date when versions match.
- Reuses the install flow when an update is available.

URL source:

- Downloads the URL again.
- Uses a timestamp as the version.
- Works best for internal tools or fixed URL distribution.

Script source:

- Reuses the saved script URL, checksum, allow-list, and shell.
- Runs update in non-interactive mode.

## Troubleshooting

### `cm install jq` cannot find a manifest

Plain names are resolved through local manifests. Create:

```text
~/.curlmgr/manifests/jq.yaml
```

or install directly from a GitHub repo:

```bash
cm install jqlang/jq
```

### GitHub asset cannot be selected

Possible causes:

- The release has multiple assets and names do not include the current `os/arch`.
- The matched asset is a checksum or signature file.
- The package needs an explicit manifest `asset.pattern`.

Example:

```yaml
asset:
  pattern: "*darwin-arm64*.tar.gz"
```

### Installed command is not found

Check whether `~/.curlmgr/bin` is in `PATH`:

```bash
echo "$PATH"
```

Check links:

```bash
ls -l ~/.curlmgr/bin
```

Inspect package state:

```bash
cm list
cm info <name>
```

### checksum mismatch

curlmgr verifies the downloaded file itself. Make sure:

- The checksum is complete.
- The URL still points to the same file.
- The GitHub Release asset did not change.
- You are not using a checksum for a file inside an archive.

### Script mode is rejected

Script mode requires:

- URL input.
- `--run-script`.
- `--checksum`.
- At least one `--allow-domain`.
- URL host must match the allowed domain or one of its subdomains.

Example:

```bash
cm install https://downloads.example.com/install.sh \
  --run-script \
  --checksum 0123456789abcdef... \
  --allow-domain example.com
```

## Development

Common commands:

```bash
go test ./...
go vet ./...
go build -o cm ./cmd/cm
```

Temporary Go cache:

```bash
GOCACHE=/tmp/curlmgr-gocache go test ./...
GOCACHE=/tmp/curlmgr-gocache go vet ./...
GOCACHE=/tmp/curlmgr-gocache go build -o /tmp/curlmgr-cm ./cmd/cm
```

Coverage:

```bash
GOCACHE=/tmp/curlmgr-gocache go test -cover ./...
```

Module layout:

| Module | Description |
|---|---|
| `cmd/cm` | CLI entry point |
| `internal/cli` | Cobra commands, output, and exit codes |
| `internal/core` | install/list/info/update/uninstall orchestration |
| `internal/source` | Input parsing and manifest loading |
| `internal/download` | GitHub Release lookup and downloads |
| `internal/archive` | zip, tar.gz extraction and binary lookup |
| `internal/fsx` | Paths, directories, and symlinks |
| `internal/security` | checksum verification |
| `internal/state` | JSON state storage |
| `internal/logging` | Operation records |
| `internal/model` | State models |
| `internal/platform` | Platform detection |

## Roadmap

V0.2:

- Manifest registry
- `search`
- `doctor`
- Configurable checksum policy
- `update --all`
- `--dry-run`

V0.3:

- Multi-version management
- `use`
- `rollback`
- `export` / `import`
- Resumable downloads

## License

curlmgr is licensed under the MIT License. See [LICENSE](LICENSE).

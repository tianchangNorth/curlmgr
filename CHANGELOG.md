# Changelog

All notable changes to curlmgr will be documented in this file.

## Unreleased

- Add GitHub Actions release packaging for macOS and Linux on amd64 and arm64.
- Add `install.sh` for checksum-verified binary installation from GitHub Releases.
- Add English default documentation with a Simplified Chinese README and language switch links.
- Expand README with installation, manifest, safety, and troubleshooting documentation.

## v0.1.0

- Implement the MVP CLI: `install`, `list`, `info`, `update`, and `uninstall`.
- Support URL, local manifest, and GitHub Release sources.
- Add checksum verification for downloaded artifacts.
- Add managed script mode with explicit checksum, domain allow-list, and confirmation requirements.
- Add local state, operation records, version directories, and managed bin symlinks.
- Add MIT License.

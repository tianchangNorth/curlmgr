#!/usr/bin/env sh
set -eu

REPO="${CURLMGR_REPO:-tianchangNorth/curlmgr}"
VERSION="${CURLMGR_VERSION:-latest}"
INSTALL_DIR="${CURLMGR_INSTALL_DIR:-$HOME/.local/bin}"

detect_os() {
  os="$(uname -s)"
  case "$os" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *) echo "unsupported os: $os" >&2; exit 1 ;;
  esac
}

detect_arch() {
  arch="$(uname -m)"
  case "$arch" in
    x86_64 | amd64) echo "amd64" ;;
    arm64 | aarch64) echo "arm64" ;;
    *) echo "unsupported arch: $arch" >&2; exit 1 ;;
  esac
}

need_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required command: $1" >&2
    exit 1
  fi
}

download() {
  url="$1"
  dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -q "$url" -O "$dest"
  else
    echo "missing required command: curl or wget" >&2
    exit 1
  fi
}

latest_version() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
      sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' |
      head -n 1
  elif command -v wget >/dev/null 2>&1; then
    wget -q "https://api.github.com/repos/${REPO}/releases/latest" -O - |
      sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' |
      head -n 1
  fi
}

verify_checksum() {
  archive="$1"
  checksums="$2"
  asset="$3"

  if command -v sha256sum >/dev/null 2>&1; then
    expected="$(grep "  ${asset}$" "$checksums" | awk '{print $1}')"
    actual="$(sha256sum "$archive" | awk '{print $1}')"
  elif command -v shasum >/dev/null 2>&1; then
    expected="$(grep "  ${asset}$" "$checksums" | awk '{print $1}')"
    actual="$(shasum -a 256 "$archive" | awk '{print $1}')"
  else
    echo "missing required command: sha256sum or shasum" >&2
    exit 1
  fi

  if [ -z "$expected" ]; then
    echo "checksum for ${asset} not found" >&2
    exit 1
  fi
  if [ "$expected" != "$actual" ]; then
    echo "checksum mismatch for ${asset}" >&2
    echo "expected: $expected" >&2
    echo "actual:   $actual" >&2
    exit 1
  fi
}

main() {
  need_cmd tar
  need_cmd install

  os="$(detect_os)"
  arch="$(detect_arch)"

  if [ "$VERSION" = "latest" ]; then
    VERSION="$(latest_version)"
    if [ -z "$VERSION" ]; then
      echo "failed to resolve latest release" >&2
      exit 1
    fi
  fi

  version_without_v="${VERSION#v}"
  asset="curlmgr_${version_without_v}_${os}_${arch}.tar.gz"
  base_url="https://github.com/${REPO}/releases/download/${VERSION}"

  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT INT HUP TERM

  archive="${tmp_dir}/${asset}"
  checksums="${tmp_dir}/checksums.txt"

  download "${base_url}/${asset}" "$archive"
  download "${base_url}/checksums.txt" "$checksums"
  verify_checksum "$archive" "$checksums" "$asset"

  mkdir -p "$INSTALL_DIR"
  tar -xzf "$archive" -C "$tmp_dir"
  install -m 0755 "${tmp_dir}/curlmgr_${version_without_v}_${os}_${arch}/cm" "${INSTALL_DIR}/cm"

  echo "curlmgr installed to ${INSTALL_DIR}/cm"
  echo "Make sure ${INSTALL_DIR} is in your PATH."
}

main "$@"

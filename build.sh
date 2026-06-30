#!/usr/bin/env bash
set -euo pipefail

APP_NAME="filehub"
PKG="./cmd/filehub"
DIST_DIR="dist"

usage() {
  cat <<'EOF'
Usage:
  ./build.sh [GOOS] [GOARCH]
  ./build.sh all

Examples:
  ./build.sh                 # build for current OS/arch
  ./build.sh linux amd64
  ./build.sh linux arm64
  ./build.sh darwin amd64
  ./build.sh darwin arm64
  ./build.sh all             # build linux/darwin x amd64/arm64

Supported:
  GOOS:   linux, darwin
  GOARCH: amd64, arm64
EOF
}

host_goos() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux) echo "linux" ;;
    *) echo "unsupported" ;;
  esac
}

host_goarch() {
  case "$(uname -m)" in
    x86_64 | amd64) echo "amd64" ;;
    arm64 | aarch64) echo "arm64" ;;
    *) echo "unsupported" ;;
  esac
}

validate_target() {
  local goos="$1"
  local goarch="$2"

  case "$goos" in
    linux | darwin) ;;
    *) echo "unsupported GOOS: $goos" >&2; usage; exit 2 ;;
  esac

  case "$goarch" in
    amd64 | arm64) ;;
    *) echo "unsupported GOARCH: $goarch" >&2; usage; exit 2 ;;
  esac
}

build_one() {
  local goos="$1"
  local goarch="$2"
  validate_target "$goos" "$goarch"

  mkdir -p "$DIST_DIR"
  local output="${DIST_DIR}/${APP_NAME}-${goos}-${goarch}"
  if [[ "$goos" == "windows" ]]; then
    output="${output}.exe"
  fi

  echo "==> building ${output}"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build \
    -trimpath \
    -ldflags="-s -w" \
    -o "$output" \
    "$PKG"
}

main() {
  case "${1:-}" in
    -h | --help | help)
      usage
      ;;
    all)
      build_one linux amd64
      build_one linux arm64
      build_one darwin amd64
      build_one darwin arm64
      ;;
    "")
      local goos goarch
      goos="$(host_goos)"
      goarch="$(host_goarch)"
      validate_target "$goos" "$goarch"
      build_one "$goos" "$goarch"
      ;;
    *)
      if [[ $# -ne 2 ]]; then
        echo "expected GOOS and GOARCH, or 'all'" >&2
        usage
        exit 2
      fi
      build_one "$1" "$2"
      ;;
  esac
}

main "$@"

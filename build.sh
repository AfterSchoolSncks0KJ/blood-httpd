#!/bin/sh
# Build from source with the Blood version pinned in package.blood.
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
  "") ;;
  --https) command -v go >/dev/null || { echo "Install Go 1.22 or later for HTTPS." >&2; exit 1; } ;;
  *) echo "Usage: ./build.sh [--https]" >&2; exit 1 ;;
esac
version=0.0.27
case "$(uname -s)/$(uname -m)" in
  Linux/x86_64)
    platform=linux-x86_64
    sum=cf8ed8424b7a6bf28425c3464ba9f4d4c005bd0a3c424a14df612ece0e28878a ;;
  Linux/aarch64)
    platform=linux-arm64
    sum=ad4bcbe4fe12e65ca046b0d20f3ee0da6071c7149c9a466cf1626da9133971a8 ;;
  *) echo "This build script supports Linux on x86-64 and ARM64." >&2; exit 1 ;;
esac

if [ -z "${BLOOD_CC:-}" ]; then
  for candidate in clang clang-23 clang-22 clang-21 clang-20 clang-19 clang-18 clang-17 clang-16; do
    command -v "$candidate" >/dev/null 2>&1 || continue
    major=$("$candidate" -dumpversion | cut -d. -f1)
    if [ "$major" -ge 16 ]; then
      BLOOD_CC=$(command -v "$candidate")
      export BLOOD_CC
      break
    fi
  done
fi
: "${BLOOD_CC:?Install Clang 16 or later, or set BLOOD_CC.}"

if command -v blood >/dev/null 2>&1 && (cd / && blood --version 2>&1) | grep -q '^blood 0\.0\.27 '; then
  compiler=$(command -v blood)
else
  tmp=$(mktemp -d)
  trap 'rm -rf -- "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  archive=blood-$version-$platform.tar.gz
  echo "Downloading Blood $version for $platform to a temporary directory..."
  curl --proto '=https' --proto-redir '=https' -fLsS --retry 3 \
    "https://github.com/anomalyco/blood/releases/download/v$version/$archive" -o "$tmp/$archive"
  (cd "$tmp" && printf '%s  %s\n' "$sum" "$archive" | sha256sum -c -)
  tar -xzf "$tmp/$archive" -C "$tmp"
  compiler="$tmp/blood"
fi

"$compiler" pkg fetch
"$compiler" check --frozen
"$compiler" test --frozen
BLOOD_CPU=generic "$compiler" build --release --frozen -o blood-httpd
if [ "${1:-}" = --https ]; then
  (cd tlsbridge && CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags '-s -w' -o ../blood-https .)
  echo "HTTPS build complete. Set TLS_CERT_FILE and TLS_KEY_FILE, then run ./blood-https."
else
  echo "HTTP build complete. Run ./blood-httpd to start the server."
fi

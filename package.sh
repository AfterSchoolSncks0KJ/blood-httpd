#!/bin/sh
# Package the Linux build and the tracked sample site for a manual release.
set -eu
cd "$(dirname "$0")"

case "$(uname -s)/$(uname -m)" in
  Linux/x86_64) arch=amd64 ;;
  Linux/aarch64) arch=arm64 ;;
  *) echo "Package on the Linux machine that built the executable." >&2; exit 1 ;;
esac
test -x ./blood-httpd || { echo "Run ./build.sh first." >&2; exit 1; }
case "${1:-}" in
  "") ;;
  --https) test -x ./blood-https || { echo "Run ./build.sh --https first." >&2; exit 1; } ;;
  *) echo "Usage: ./package.sh [--https]" >&2; exit 1 ;;
esac

mkdir -p dist
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM
target="$stage/blood-httpd"
mkdir -p "$target/public" "$target/docs"
cp blood-httpd blood-httpd.service README.md LICENSE "$target/"
cp docs/linux.md "$target/docs/"
cp docs/https.md "$target/docs/"
if [ "${1:-}" = --https ]; then
  cp blood-https blood-https.service dev-cert.sh "$target/"
  chmod 755 "$target/blood-https" "$target/dev-cert.sh"
fi
cp -R licenses "$target/"
# Include only the sample site's files, even if public/ has other local files.
for asset in index.html style.css status.js drop.svg server.svg; do
  cp "public/$asset" "$target/public/"
done
chmod 755 "$target/blood-httpd"
name="blood-httpd-linux-$arch.tar.gz"
if [ "${1:-}" = --https ]; then name="blood-httpd-https-linux-$arch.tar.gz"; fi
tar -czf "dist/$name" -C "$stage" blood-httpd
(cd dist && sha256sum "$name" > "$name.sha256")
printf 'Created dist/%s and its SHA-256 checksum.\n' "$name"

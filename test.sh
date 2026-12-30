#!/bin/sh
# Start a separate test server on the loopback interface.
set -eu
cd "$(dirname "$0")"
test -x ./blood-httpd || { echo "Run ./build.sh first." >&2; exit 1; }
for tool in wget cmp; do
  command -v "$tool" >/dev/null || { echo "Install $tool to run the HTTP tests." >&2; exit 1; }
done
unset http_proxy HTTP_PROXY all_proxy ALL_PROXY
port=${TEST_PORT:-18080}
case "$port" in ''|*[!0-9]*) echo "Invalid TEST_PORT" >&2; exit 1 ;; esac
base="http://127.0.0.1:$port"
tmp=$(mktemp -d)
pid=
cleanup() {
  if [ -n "$pid" ]; then
    kill -TERM "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
  rm -rf -- "$tmp"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM
BLOOD_HOST=127.0.0.1 PORT="$port" ./blood-httpd >"$tmp/server.log" 2>&1 &
pid=$!
attempt=0
until grep -q '^Serving public/' "$tmp/server.log"; do
  if ! kill -0 "$pid" 2>/dev/null || [ "$attempt" -ge 5 ]; then
    cat "$tmp/server.log" >&2
    exit 1
  fi
  attempt=$((attempt + 1))
  sleep 1
done

check() {
  code=$1
  path=$2
  wget -t 1 -T 3 -S -O "$tmp/body" "$base$path" 2>"$tmp/headers" || true
  if ! grep -Eq "HTTP/1[.]1 $code " "$tmp/headers"; then
    cat "$tmp/headers" "$tmp/server.log" >&2
    exit 1
  fi
  printf 'OK  %s  %s\n' "$code" "$path"
}
check 200 /health
grep -qx '{"status":"ok"}' "$tmp/body"
check 200 /
cmp public/index.html "$tmp/body"
for asset in style.css status.js server.svg drop.svg; do
  check 200 "/$asset"
  cmp "public/$asset" "$tmp/body"
done
check 404 /.hidden
check 404 /__blood_missing_file__
kill -TERM "$pid"
wait "$pid"
pid=
echo "All HTTP tests passed."

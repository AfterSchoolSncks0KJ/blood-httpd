#!/bin/sh
# Generate a short-lived, self-signed identity for local testing only.
set -eu
cd "$(dirname "$0")"
umask 077
if ! mkdir certs; then
  echo "Choose a fresh project directory or move the existing certs/ aside first." >&2
  exit 1
fi
openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 \
  -noenc -sha256 -days 7 -subj '/CN=localhost' \
  -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' \
  -addext 'basicConstraints=critical,CA:FALSE' \
  -addext 'keyUsage=critical,digitalSignature' \
  -addext 'extendedKeyUsage=serverAuth' \
  -keyout certs/key.pem -out certs/cert.pem
echo "Created a test certificate for localhost and 127.0.0.1 valid for seven days."
echo "TLS_CERT_FILE=certs/cert.pem TLS_KEY_FILE=certs/key.pem ./blood-https"

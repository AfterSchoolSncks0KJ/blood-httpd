# HTTPS with blood-httpd

The optional `blood-https` launcher handles TLS using Go's [crypto/tls](https://pkg.go.dev/crypto/tls) library. It starts the Blood executable from the same directory and forwards the decrypted bytes over a private Unix socket. Blood handles HTTP/1.1, routing, and file access. No additional HTTP port opens on the network. The server does not request client certificates.

## Start with a local certificate

From a source checkout, install the normal build dependencies plus Go 1.22 or later and OpenSSL 3. Use your distribution's current security updates.

```sh
sudo apt install golang-go openssl
./build.sh --https
```

The **HTTPS release archive** already contains both Linux executables. Keep them together. You only need the `openssl` command to generate a test certificate.

Run these commands from the directory containing both executables.

```sh
./dev-cert.sh
TLS_CERT_FILE=certs/cert.pem TLS_KEY_FILE=certs/key.pem ./blood-https
```

The script creates a seven-day, self-signed certificate for `localhost` and `127.0.0.1`. It refuses to overwrite an existing `certs/` directory. The private key stays on your machine. Browsers do not trust this test certificate by default.

From a second terminal in the same directory, verify the certificate and query the server.

```sh
curl --cacert certs/cert.pem https://127.0.0.1:8443/health
# {"status":"ok"}
```

Press **Ctrl+C** in the first terminal to stop both processes. You can run `./blood-httpd` separately for plain HTTP. It rejects TLS settings to prevent an accidental plaintext start.

## Choose a TLS version range

Set the two limits on the launcher. Every combination below runs HTTP/1.1 over HTTPS.

| Use | TLS_MIN_VERSION | TLS_MAX_VERSION |
| --- | --- | --- |
| Default | 1.2 | 1.3 |
| TLS 1.3 only | 1.3 | 1.3 |
| TLS 1.2 only | 1.2 | 1.2 |
| Isolated compatibility test | 1.1 | 1.3 |

> [!WARNING]
> [RFC 8996](https://www.rfc-editor.org/rfc/rfc8996.html#section-5) deprecates TLS 1.1. Leave it disabled on internet-facing services. Use compatibility mode only for isolated tests with legacy clients and no sensitive data. Some clients or system policies may refuse obsolete protocols.

For an isolated test with clients spanning all three versions, run

```sh
TLS_CERT_FILE=certs/cert.pem TLS_KEY_FILE=certs/key.pem \
TLS_MIN_VERSION=1.1 TLS_MAX_VERSION=1.3 ./blood-https
```

The default bind address is `127.0.0.1` and the default HTTPS port is `8443`. Use `PORT` to change it. Setting `BLOOD_HOST=0.0.0.0` binds every IPv4 interface. This does not change the certificate names. Clients must use an address or DNS name covered by the certificate.

The launcher rejects TLS 1.0, unknown versions, reversed limits, missing certificates, and mismatched keys. It accepts up to 128 concurrent connections and allows ten seconds for a TLS handshake. Connections have a five-minute lifetime. There is no plaintext fallback or HTTP redirect.

## Use an existing certificate

Pass PEM file paths. Put the server certificate first in the certificate file, followed by any intermediate certificates. The private key must match and must be unencrypted. Both files must be outside `public/` and no larger than 2 MiB each. Restrict key access to the service account. Do not copy secrets into the site directory, commit them, or package them.

```sh
TLS_CERT_FILE=/etc/blood-httpd/fullchain.pem \
TLS_KEY_FILE=/etc/blood-httpd/privkey.pem \
PORT=8443 ./blood-https
```

Restart the launcher after replacing either file. Certificate issuance, renewal, and client trust remain the operator's responsibility.

## Run with systemd

The optional [blood-https.service](../blood-https.service) uses systemd credentials to pass the certificate and key to the dynamic service user. It defaults to loopback and TLS 1.2 through 1.3. Stage a matching certificate chain and key at `/etc/blood-httpd/fullchain.pem` and `/etc/blood-httpd/privkey.pem`. Keep the private key readable only by root. The following first-install commands assume these files are already in place.

```sh
sudo install -d -m 755 /opt/blood-httpd/public
sudo install -m 755 blood-httpd blood-https /opt/blood-httpd/
sudo cp -R public/. /opt/blood-httpd/public/
sudo install -m 644 blood-https.service /etc/systemd/system/blood-https.service
sudo systemctl daemon-reload
sudo systemctl enable --now blood-https
systemctl status blood-https
```

If you previously installed `blood-httpd.service`, it remains independent and continues to serve plain HTTP until you stop it. For HTTPS only, stop and disable that other service with `sudo systemctl disable --now blood-httpd`. Check the HTTPS logs with `journalctl -u blood-https -n 50`. After a renewal run `sudo systemctl restart blood-https`.

## Test and package

From a Linux source checkout, build with `./build.sh --https`, then run

```sh
./test.sh
(cd tlsbridge && go test -v -count=1 -timeout 2m ./...)
./package.sh --https
```

The integration tests launch both processes with a temporary certificate, verify the certificate chain and negotiated protocol, check the HTTP response, and confirm rejection of excluded TLS versions. The release script packages both binaries and the sample site. It leaves local certificates and private keys out of the archive.

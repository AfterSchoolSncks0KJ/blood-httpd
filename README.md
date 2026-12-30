<img align="right" width="160" src="public/server.svg" alt="">

# blood-httpd

A lightweight static HTTP/1.1 server for Linux written in [Blood](https://github.com/anomalyco/blood), with an optional HTTPS listener.

Put a site in `public/` and start the server. It listens on `127.0.0.1:8080` by default, serves directory index pages, and supports conditional requests, single byte ranges, and graceful shutdown.

## Quick start

### From source

On Ubuntu 24.04 or Debian 13, run these commands from the repository root.

```sh
sudo apt update
sudo apt install build-essential clang curl git ca-certificates wget diffutils
./build.sh
./blood-httpd
```

The build script uses **Blood 0.0.27**. If that version is missing, the script downloads the official compiler to a temporary directory and verifies its SHA-256 checksum. It fetches the locked dependencies, checks the code, runs the unit tests, and builds the executable. Run it as a regular user.

### From a Linux release archive

If you have the prebuilt x86-64 archive and its checksum, you can start the server without a compiler.

```sh
sha256sum -c blood-httpd-linux-amd64.tar.gz.sha256
tar -xzf blood-httpd-linux-amd64.tar.gz
cd blood-httpd
./blood-httpd
```

Open [http://127.0.0.1:8080/](http://127.0.0.1:8080/). Edit `public/index.html` and refresh the browser to see your changes. Press **Ctrl+C** to stop the server.

## HTTPS

The HTTPS launcher starts the Blood application on a private Unix socket. It uses Go's standard TLS library and defaults to **TLS 1.2 and 1.3** on `127.0.0.1:8443`. Both executables are included in the `blood-httpd-https-linux-amd64.tar.gz` archive. Extract it in a fresh directory to keep an existing site intact.

From source, install `golang-go` and `openssl` alongside the normal build dependencies and run `./build.sh --https`. With both executables in place, run the following for a local test.

```sh
./dev-cert.sh
TLS_CERT_FILE=certs/cert.pem TLS_KEY_FILE=certs/key.pem ./blood-https
```

In another terminal, run `curl --cacert certs/cert.pem https://127.0.0.1:8443/health`.

The [HTTPS guide](docs/https.md) covers existing certificates, a dedicated systemd service, TLS version limits, and isolated compatibility testing with deprecated TLS 1.1. TLS 1.0 is always disabled.

## Try HTTP

In another terminal, check the process and request just the first five bytes of the sample page.

```sh
curl -fsS http://127.0.0.1:8080/health
# {"status":"ok"}

curl -fsS --range 0-4 http://127.0.0.1:8080/index.html
# <!doc
```

| Request | Result |
| --- | --- |
| `GET /` | Serves `public/index.html` |
| `GET /docs/` | Serves `public/docs/index.html` if present |
| `HEAD /index.html` | Returns headers without a body |
| `GET /health` | Returns a JSON process check, independent of site content |
| `GET /.env` | Returns 404, even if the hidden file exists |
| `POST /` | Returns 405 with `Allow: GET, HEAD` |

## Configuration

| Variable | Default | Accepted values |
| --- | --- | --- |
| `PORT` | `8080` | 1 through 65535 |
| `BLOOD_HOST` | `127.0.0.1` | `127.0.0.1` for local access or `0.0.0.0` for all IPv4 interfaces |

If port 8080 is already in use, start another instance on a free port.

```sh
PORT=9090 ./blood-httpd
```

See the [Linux guide](docs/linux.md) for SSH access, systemd setup, and troubleshooting.

> [!IMPORTANT]
> Use this project for development and testing. Blood is in [early pre-alpha](https://github.com/anomalyco/blood/tree/v0.0.27#readme). The standalone `blood-httpd` process uses plain HTTP. Neither mode provides application login. Keep the loopback binding for local tests.

The server buffers up to 8 MiB per file or requested range. It blocks dotfiles, symbolic links, and directory listings. Only trusted users should have write access to `public/` and its parents. Server-side scripts are served as static files, so keep secrets and private code outside the site directory.

## Development

The application lives in `main.blood`. The tests in `main_tests.blood` cover port validation, routing, HTTP methods, byte ranges, and hidden files. The manifest and lockfile pin the compiler and dependencies.

```sh
./build.sh     # Check, unit-test and compile
./test.sh      # Run HTTP checks against a temporary loopback server
./package.sh   # Write an HTTP archive and checksum to dist/
```

The HTTP tests use port 18080. To choose another port, run `TEST_PORT=18081 ./test.sh`. The packaging script includes the sample site's five named files. Run it from a clean checkout before distributing a build.

Use `./build.sh --https` and `./package.sh --https` to include the TLS launcher. GitHub Actions checks HTTP and HTTPS on Ubuntu for pushes to `main` and pull requests. Publication is manual.

## License

Copyright © 2026 [AfterSchoolSncks0KJ](https://github.com/AfterSchoolSncks0KJ). Released under the [MIT License](LICENSE).

See the separate [Blood notices](licenses/blood/) and [Go license](licenses/go/LICENSE).

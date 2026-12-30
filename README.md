<img align="right" width="160" src="public/server.svg" alt="">

# blood-httpd

A lightweight HTTP/1.1 server written in [Blood](https://github.com/anomalyco/blood) for serving static sites on Linux.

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

## Try it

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
> Use this project for development and testing. Blood is in [early pre-alpha](https://github.com/anomalyco/blood/tree/v0.0.27#readme). This server uses plain HTTP without authentication. Keep the local binding for remote testing and connect over SSH.

The server buffers up to 8 MiB per file or requested range. It blocks dotfiles, symbolic links, and directory listings. Only trusted users should have write access to `public/` and its parents. Server-side scripts are served as static files, so keep secrets and private code outside the site directory.

## Development

The application lives in `main.blood`. The tests in `main_tests.blood` cover port validation, routing, HTTP methods, byte ranges, and hidden files. The manifest and lockfile pin the compiler and dependencies.

```sh
./build.sh     # Check, unit-test and compile
./test.sh      # Run HTTP checks against a temporary loopback server
./package.sh   # Write a Linux archive and checksum to dist/
```

The HTTP tests use port 18080. To choose another port, run `TEST_PORT=18081 ./test.sh`. The packaging script includes the sample site's five named files. Run it from a clean checkout before distributing a build.

GitHub Actions runs the checks on Ubuntu for pushes to `main` and pull requests. Publication is manual.

## License

Copyright © 2026 [AfterSchoolSncks0KJ](https://github.com/AfterSchoolSncks0KJ). Released under the [MIT License](LICENSE).

The Blood components have their own [license and notices](licenses/blood/).

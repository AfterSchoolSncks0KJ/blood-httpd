# Running blood-httpd on Linux

Run the executable from the directory containing `public/`. Use an unprivileged account. The default HTTP listener accepts local IPv4 connections on port 8080. For the HTTPS listener on port 8443, follow the [HTTPS guide](https.md).

## Connect to a remote server

Start `./blood-httpd` on the Linux host. On your computer, open a tunnel using your SSH account and hostname.

```sh
ssh -N -L 9090:127.0.0.1:8080 user@server
```

Keep the tunnel open and visit [http://127.0.0.1:9090/](http://127.0.0.1:9090/). The first port is local to your computer. The last port must match the HTTP listener on the remote host.

To test on a trusted LAN, you can start the server on all IPv4 interfaces. This exposes it on every address reachable through your network and firewall.

```sh
BLOOD_HOST=0.0.0.0 PORT=8080 ./blood-httpd
```

## Install as a systemd service

Check whether the port is free before installing. An existing web server or a copy of blood-httpd may already be using it.

```sh
ss -ltnp 'sport = :8080'
```

If necessary, edit `Environment=PORT=8080` in [blood-httpd.service](../blood-httpd.service) before installation. Use the same port for the health check.

The commands below are for a first installation. They copy the executable and sample site to `/opt/blood-httpd/` and enable the service at boot.

```sh
sudo install -d -m 755 /opt/blood-httpd/public
sudo install -m 755 blood-httpd /opt/blood-httpd/blood-httpd
sudo cp -R public/. /opt/blood-httpd/public/
sudo install -m 644 blood-httpd.service /etc/systemd/system/blood-httpd.service
sudo systemctl daemon-reload
sudo systemctl enable --now blood-httpd
systemctl status blood-httpd
curl -fsS http://127.0.0.1:8080/health
```

The service uses a dynamic account. Make sure that account can read the website and traverse its directories. Edit the installed copy in `/opt/blood-httpd/public/` to update the site. SIGTERM allows up to five seconds for active requests to finish.

Read recent logs with `journalctl -u blood-httpd -n 50`. To stop the service and disable startup at boot, run `sudo systemctl disable --now blood-httpd`.

## Troubleshooting

| Symptom | Action |
| --- | --- |
| Address already in use | Inspect the listener with `ss -ltnp 'sport = :8080'` or choose a free port with `PORT=9090 ./blood-httpd`. |
| Cannot access public/ | Change to the directory containing both `blood-httpd` and `public/`. |
| Permission denied | Check file permissions. After extracting a ZIP, run `chmod +x build.sh test.sh package.sh` in the source directory. |
| Exec format error | Check `uname -m`. The amd64 archive targets x86-64. Build from source on a supported ARM64 machine. |
| Clang missing | Install Clang 16 or newer. To select a version, run `BLOOD_CC=/usr/bin/clang-18 ./build.sh` with the path to your compiler. |
| HTTP 413 on a large file | Request a range of up to 8 MiB or use smaller files. |

See the [Blood platform requirements](https://github.com/anomalyco/blood/tree/v0.0.27#readme) for supported CPUs and compiler prerequisites.

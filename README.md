# Switch 2 Wake

Wake a docked Nintendo Switch 2 from your iPhone or with Siri. A Raspberry Pi records the wake signal from a paired Joy-Con 2 once, then broadcasts it over Bluetooth when you run the shortcut.

[![Install Wake Switch 2 from iCloud](https://img.shields.io/badge/Apple_Shortcuts-Install_Wake_Switch_2-1463DC?style=for-the-badge&logo=apple&logoColor=white)](https://www.icloud.com/shortcuts/ce6df6f61eb145b4b3c1fbbbe83165a2)

[Set up the Pi](#1-install-and-record-the-wake-signal) · [Download the signed shortcut](https://github.com/Jasstkn/switch2-wake/releases/latest/download/Wake-Switch-2.shortcut)

Keep the Pi within Bluetooth range of the dock. Use a dedicated Bluetooth adapter because the app changes its scanning and advertising settings. Avoid sharing it with headphones, keyboards or other Bluetooth services.

## 1. Install and record the wake signal

Use a regular account on Raspberry Pi OS with systemd, sudo, OpenSSL and Go 1.27.5 or newer. From the repository directory, run the installer.

```sh
./install.sh
```

The installer generates a private token and starts a systemd service on `127.0.0.1:8080`. The service runs as `switch2-wake` and uses sudo only for the fixed wake command.

If `/etc/switch2-wake/controller.json` already exists, skip capture and test the wake command below. Otherwise, start capture on the Pi.

```sh
sudo /usr/local/bin/switch2-wake capture
```

Put the console to sleep. Hold the paired right Joy-Con 2 near the Pi and press **HOME** within 90 seconds. Wait for the Pi to confirm it saved the controller data.

Put the console back to sleep and test the wake signal from the Pi.

```sh
sudo /usr/local/bin/switch2-wake wake
```

Check that the console wakes up. This may also turn on a connected TV.

## 2. Connect the iPhone

This example uses Tailscale on the Pi and iPhone. Connect both to the same tailnet and check the existing HTTPS routes.

```sh
sudo tailscale serve status
```

If a route already forwards to `127.0.0.1:8080`, keep its URL. If the default HTTPS route is free, run the following command.

```sh
sudo tailscale serve --bg http://127.0.0.1:8080
```

Append `/wake` to the HTTPS address printed by Serve, for example `https://my-pi.example.ts.net/wake`. Run this command in a private terminal on the Pi to display the token.

```sh
sudo sed -n 's/^SWITCH_WAKE_TOKEN=//p' /etc/switch2-wake/server.env
```

**Keep the endpoint private.** Anyone who can reach it and has the token can wake the console.

## 3. Install the iPhone shortcut

1. On your iPhone, open [Wake-Switch-2 tpl on iCloud](https://www.icloud.com/shortcuts/ce6df6f61eb145b4b3c1fbbbe83165a2) and tap **Get Shortcut**.
2. Enter the complete HTTPS URL ending in `/wake`, then paste the token alone without `Bearer`.
3. Add the shortcut, run it once and allow the connection to the Pi. Rename it to **Wake Switch 2** to use “Hey Siri, Wake Switch 2.”

If iCloud is unavailable, [download the signed shortcut](https://github.com/Jasstkn/switch2-wake/releases/latest/download/Wake-Switch-2.shortcut) in Safari and open it in Files. Keep your configured shortcut private. It contains your access token.

## HTTP and CLI reference

Send an empty `POST /wake` with the header `Authorization: Bearer YOUR_TOKEN`. A 204 response means the Bluetooth broadcast completed. The Pi cannot confirm whether the console woke up.

| Status | What to check |
| --- | --- |
| 401 | Verify the token and Authorization header. |
| 409 | Wait for the previous wake request to finish. |
| 502 | Check the controller file, Bluetooth adapter and service logs. |

```sh
systemctl status switch2-wake
journalctl -u switch2-wake -n 50
```

## Maintenance

- Run `./install.sh` again from the updated source directory. It preserves the controller file and token, replaces the systemd unit and sudoers rule, and restarts the server. Keep local systemd changes in a drop-in.
- Capture defaults to `hci0`. Use `capture -adapter hci1` for another adapter. Capture never overwrites an existing file. Use `-config` with both `capture` and `wake` to test an alternative file.
- The installer migrates the old `/etc/switch-wake` directory to `/etc/switch2-wake`. If both exist, review their contents before retrying. The installer will not merge them.

## Development

Tests use simulated Bluetooth events and run on macOS and Linux. Live Bluetooth requires Linux.

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
go install github.com/umputun/spot/cmd/spot@v1.22.0
```

Put the Go binary directory on your PATH. Copy `.env.example` to `.env`
if you do not already have one. The example targets Linux ARM64. Omit
both target settings for native builds.

```sh
make check  # Check formatting, lint, run race tests and scan for vulnerabilities
make build  # Write build/<os>-<arch>/switch2-wake
```

`make lint` checks both host and target code so a Mac can lint the Linux
Bluetooth implementation. Use `make fmt` to apply formatting. For local
HTTP development, set `SWITCH_WAKE_TOKEN` and use `make run`. The wake
endpoint still needs the installed Linux helper and its sudoers rule.

### Update an installed binary

Use the installer above for initial setup. For binary updates, set `PI_HOST`
and `PI_USER` in `.env`. Select the same target for build and deploy.
Spot uses the SSH agent and checks the host key against `~/.ssh/known_hosts`.
The SSH user needs a home under `/home` and non-interactive sudo to
replace the executable in `/usr/local/bin`.

```sh
make plan    # Preview the copy locally
make deploy  # Copy the existing Linux ARM64 or AMD64 build
```

Spot checks the CPU, skips identical files and replaces the executable
atomically. The token, controller capture, sudoers rule and systemd unit
stay in place. The next wake request uses the new helper immediately.
Run `sudo systemctl restart switch2-wake` to update the HTTP server.

### Release the shortcut

To release the shortcut, edit `shortcuts/Wake-Switch-2.plist` on macOS and keep both setup values as placeholders. Run `./shortcuts/sign.sh` and attach `build/Wake-Switch-2.shortcut` to each GitHub release. Keep the filename unchanged so the download link continues to work.

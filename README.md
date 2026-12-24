# Switch 2 Wake

Wake a docked Nintendo Switch 2 from an iPhone Shortcut. A Raspberry Pi
records the wake signal from a paired Joy-Con 2 once, then broadcasts it
over Bluetooth whenever the Shortcut sends an authenticated request.

The same Go binary handles capture, wake and HTTP requests.

## Install on the Pi

Use a dedicated Bluetooth adapter within range of the dock. The app changes
the adapter’s scanning and advertising settings. Avoid an adapter shared
with headphones, keyboards or other Bluetooth services.

The installer needs Raspberry Pi OS with systemd, Go 1.22+, sudo and OpenSSL.
Run it from the project directory as a regular user.

```sh
./install.sh
```

The HTTP service runs as the switch2-wake user on 127.0.0.1:8080. The installer
grants that user permission to run only the fixed wake command through sudo.
The server starts at boot.

## Record the Joy-Con signal

Skip this step if /etc/switch2-wake/controller.json already exists.

```sh
sudo /usr/local/bin/switch2-wake capture
```

Put the console to sleep. Hold the paired right Joy-Con 2 near the Pi and
press HOME within 90 seconds. Wait for the confirmation message.

Capture defaults to hci0. Use `-adapter hci1` for another adapter.
The controller file is private and capture refuses to overwrite it.
To try another capture, choose a new path with `-config`.

To test, put the console back to sleep and run the following command.
This can turn on a connected TV.

```sh
sudo /usr/local/bin/switch2-wake wake
```

Check the console itself. The Pi can confirm it sent the signal, but it
cannot tell whether the console woke up.

## Connect the iPhone

Connect the Pi and iPhone to the same tailnet. If Tailscale Serve already
forwards HTTPS to 127.0.0.1:8080, keep the existing URL. For a fresh setup
with no other service on the default HTTPS route, run:

```sh
sudo tailscale serve --bg http://127.0.0.1:8080
```

Append `/wake` to the HTTPS address. To get the token, run
`sudo cat /etc/switch2-wake/server.env` privately and copy the value after
`SWITCH_WAKE_TOKEN=`.

On your iPhone, [add Wake-Switch-2 tpl from iCloud](https://www.icloud.com/shortcuts/ce6df6f61eb145b4b3c1fbbbe83165a2).

You can also [download the signed Shortcut from GitHub Releases](https://github.com/Jasstkn/switch2-wake/releases/latest/download/Wake-Switch-2.shortcut)
and open it from Files → Downloads. This option requires repository access.

1. Enter the full wake URL, including `/wake`.
2. Paste the token alone. The Shortcut adds `Bearer` for you.
3. Run the Shortcut and allow access to the Pi when prompted.

The iCloud copy is named **Wake-Switch-2 tpl**. You can rename it to
**Wake Switch 2** in Shortcuts after import.

Both versions contain placeholders. Your configured copy stores the token
as text. Share the original download, and keep your configured copy private.

## Troubleshooting

| HTTP status | Meaning |
| --- | --- |
| 204 | The broadcast completed. An empty response is expected. |
| 401 | Check the Authorization header and token. |
| 409 | Another wake request is running. |
| 502 | Check the controller file, adapter and service logs. |

```sh
systemctl status switch2-wake
journalctl -u switch2-wake -n 50
tailscale serve status
```

## Update

Run `./install.sh` from the updated source directory. It preserves the
controller file and token, replaces the systemd unit and sudoers rule,
and restarts the server. Keep local systemd changes in a drop-in.

When upgrading from the old `switch-wake` layout, the installer migrates
the configuration to `/etc/switch2-wake` and keeps the existing token and
controller data. If both directories exist, check their contents before
retrying. The installer will not merge them.

## Tests

`go test ./...` uses simulated Bluetooth events and never sends a wake
signal. Run the tests on macOS or Linux. Only Linux supports live Bluetooth.
The command fixtures in testdata were recorded from the earlier
helper with a simulated adapter and sample controller data.

## Release the Shortcut

On macOS, edit `shortcuts/Wake-Switch-2.plist` and keep both setup values
as placeholders. Run `./shortcuts/sign.sh` and attach
`build/Wake-Switch-2.shortcut` to each GitHub release. Keep the filename
unchanged so the download link continues to work.

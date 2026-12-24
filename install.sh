#!/bin/sh
set -eu
cd "$(dirname "$0")"
[ "$(id -u)" != 0 ] || { echo "Run without sudo. The installer uses sudo when needed."; exit 1; }

migrate_legacy_install() {
    sudo test -d /etc/switch-wake || return 0
    if sudo test -e /etc/switch2-wake; then
        echo "Both configuration directories exist. Resolve the conflict first." >&2
        exit 1
    fi
    if sudo test -f /etc/systemd/system/switch2-wake.service &&
        [ "$(systemctl show -p User --value switch2-wake.service)" = switch-wake ] &&
        ! id switch2-wake >/dev/null 2>&1; then
        sudo systemctl stop switch2-wake
        sudo usermod -l switch2-wake switch-wake
        if getent group switch-wake >/dev/null && ! getent group switch2-wake >/dev/null; then
            sudo groupmod -n switch2-wake switch-wake
        fi
    fi
    sudo mv -T /etc/switch-wake /etc/switch2-wake
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go test ./...
go build -trimpath -o "$tmp/switch2-wake" .
sudo visudo -cf deploy/switch2-wake.sudoers
migrate_legacy_install

if ! id switch2-wake >/dev/null 2>&1; then
    sudo useradd --system --no-create-home --shell /usr/sbin/nologin switch2-wake
fi
sudo install -d -m700 /etc/switch2-wake
if ! sudo test -e /etc/switch2-wake/server.env; then
    token=$(openssl rand -hex 32)
    printf 'SWITCH_WAKE_TOKEN=%s\n' "$token" > "$tmp/server.env"
    sudo install -m600 "$tmp/server.env" /etc/switch2-wake/server.env
fi
sudo install -m755 "$tmp/switch2-wake" /usr/local/bin/switch2-wake.new
sudo mv /usr/local/bin/switch2-wake.new /usr/local/bin/switch2-wake
sudo install -m440 deploy/switch2-wake.sudoers /etc/sudoers.d/switch2-wake
sudo install -m644 deploy/switch2-wake.service /etc/systemd/system/switch2-wake.service
sudo systemctl daemon-reload
sudo systemctl enable switch2-wake
sudo systemctl restart switch2-wake
sudo systemctl is-active --quiet switch2-wake
# Retire only the exact legacy permission for this executable.
if sudo test -f /etc/sudoers.d/switch-wake &&
    sed 's/^switch2-wake /switch-wake /' deploy/switch2-wake.sudoers | sudo cmp -s - /etc/sudoers.d/switch-wake; then
    sudo rm /etc/sudoers.d/switch-wake
fi
if ! sudo test -f /etc/switch2-wake/controller.json; then
    echo 'Next, run sudo /usr/local/bin/switch2-wake capture'
fi

#!/bin/sh
# Run on the server from the upload directory. Safe to repeat; never overwrites
# an existing configuration or secrets.
set -eu
cd "$(dirname "$0")"

id unifi-view-switcher >/dev/null 2>&1 || useradd --system --no-create-home --shell /usr/sbin/nologin unifi-view-switcher
install -d -m 750 -o unifi-view-switcher -g unifi-view-switcher /etc/unifi-view-switcher
[ -f /etc/unifi-view-switcher/config.toml ] || install -m 640 -o root -g unifi-view-switcher config.example.toml /etc/unifi-view-switcher/config.toml

if [ -f /usr/local/bin/unifi-view-switcher ]; then
	cp -p /usr/local/bin/unifi-view-switcher /usr/local/bin/unifi-view-switcher.old
fi
install -m 755 unifi-view-switcher /usr/local/bin/unifi-view-switcher
install -m 644 unifi-view-switcher.service /etc/systemd/system/unifi-view-switcher.service
# Keep logs from filling the disk: 30 days or 1 GB, whichever comes first.
install -d -m 755 /etc/systemd/journald.conf.d
if ! cmp -s journald.conf /etc/systemd/journald.conf.d/50-size-limit.conf; then
	install -m 644 journald.conf /etc/systemd/journald.conf.d/50-size-limit.conf
	systemctl restart systemd-journald
fi
systemctl daemon-reload

# The service rewrites these when settings are saved in the web UI.
for f in config.toml secrets.toml config.toml.bak secrets.toml.bak; do
	[ ! -f "/etc/unifi-view-switcher/$f" ] || { chown unifi-view-switcher:unifi-view-switcher "/etc/unifi-view-switcher/$f"; chmod 600 "/etc/unifi-view-switcher/$f"; }
done

if [ ! -f /etc/unifi-view-switcher/secrets.toml ]; then
	echo "no /etc/unifi-view-switcher/secrets.toml: create it, then run this script again"
	exit 0
fi
systemctl enable unifi-view-switcher
systemctl restart unifi-view-switcher
sleep 2
systemctl is-active unifi-view-switcher

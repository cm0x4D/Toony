#!/bin/sh
# Installs the Toony firmware on the Raspberry Pi. Run as root by
# `task install -- user@host` from the staging directory it copied over.
# Usage: install.sh <user the service runs as>
set -eu

user="$1"
src=$(dirname "$0")

id "$user" >/dev/null

install -m 0755 "$src/toony" /usr/local/bin/toony

# Configuration with the Jellyfin token: readable by root only (systemd reads
# it before dropping privileges). Never overwritten by later installs.
install -d -m 0755 /etc/toony
if [ ! -f /etc/toony/toony.env ]; then
  install -m 0600 "$src/toony.env.example" /etc/toony/toony.env
  echo "Created /etc/toony/toony.env - fill in the Jellyfin settings."
fi

sed "s/@USER@/$user/" "$src/toony.service" >/etc/systemd/system/toony.service
systemctl daemon-reload
systemctl enable toony.service >/dev/null

if grep -q '^JELLYFIN_TOKEN=..*' /etc/toony/toony.env; then
  systemctl restart toony.service
  echo "Installed and (re)started toony.service. Logs: journalctl -u toony -f"
else
  echo "Installed. Edit /etc/toony/toony.env, then: sudo systemctl start toony"
fi

rm -rf "$src"

#!/bin/sh
# Experimental: installs what RomM games need on the Raspberry Pi: RetroArch
# with the NES (Nestopia) and SNES (Snes9x) cores, and a sudo rule that lets
# the firmware stop and start mpv. Run as root by
# `task install-games -- user@host` from the staging directory.
# Usage: install-games.sh <user the firmware runs as>
set -eu

user="$1"
src=$(dirname "$0")

id "$user" >/dev/null

apt-get update
apt-get install -y --no-install-recommends retroarch libretro-nestopia libretro-snes9x curl

# Gamepad button layouts: Debian's RetroArch has none, so without them a pad
# is detected but no button does anything. Installs (or updates) RetroArch's
# official collection for its udev input driver.
autoconfig=/usr/share/libretro/autoconfig
rm -rf "$src/autoconfig" && mkdir -p "$src/autoconfig"
curl -fsSL https://github.com/libretro/retroarch-joypad-autoconfig/archive/refs/heads/master.tar.gz |
  tar -xz -C "$src/autoconfig" --strip-components=1 --wildcards '*/udev/*'
rm -rf "$autoconfig/udev" && mkdir -p "$autoconfig"
mv "$src/autoconfig/udev" "$autoconfig/udev"
echo "Installed $(ls "$autoconfig/udev" | wc -l) gamepad profiles in $autoconfig/udev"

# Validate the sudo rule before installing it: a broken file in
# /etc/sudoers.d can lock out sudo.
sed "s/@USER@/$user/" "$src/toony-games.sudoers" >"$src/toony-games.sudoers.tmp"
visudo -cf "$src/toony-games.sudoers.tmp" >/dev/null
install -m 0440 "$src/toony-games.sudoers.tmp" /etc/sudoers.d/toony-games

# Settings: added (empty) to an existing configuration, never overwritten.
if [ -f /etc/toony/toony.env ] && ! grep -q '^ROMM_URL=' /etc/toony/toony.env; then
  printf '\n# Experimental: games from RomM in RetroArch (both needed, either empty disables games)\nROMM_URL=\nROMM_TOKEN=\n' >>/etc/toony/toony.env
  echo "Added ROMM_URL and ROMM_TOKEN to /etc/toony/toony.env - fill them in."
fi

echo "RetroArch installed. Set ROMM_URL and ROMM_TOKEN in /etc/toony/toony.env, then: sudo systemctl restart toony"
rm -rf "$src"

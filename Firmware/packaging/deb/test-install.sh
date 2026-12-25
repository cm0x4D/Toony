#!/bin/sh
# Tests the toony package in a throwaway Debian trixie (arm64) system that
# looks like Raspberry Pi OS Lite: Debian with contrib/non-free and the
# Raspberry Pi package repository, plus Pi-style boot files. Installs,
# reinstalls, removes and purges the package and fails on any deviation.
# Destructive: run it only in a container, as root.
# Usage: test-install.sh <toony_*.deb> [--no-raspi-repo]
set -eu

deb=$(realpath "$1")
fail() { echo "FAIL: $*" >&2; exit 1; }
step() { echo; echo "===== $*"; }
export DEBIAN_FRONTEND=noninteractive

step "Raspberry Pi OS-like package sources"
sed -i 's/^Components: main$/Components: main contrib non-free non-free-firmware/' \
  /etc/apt/sources.list.d/debian.sources
apt-get update -qq
if [ "${2:-}" != --no-raspi-repo ]; then
  apt-get install -y -qq --no-install-recommends curl ca-certificates >/dev/null
  # The key comes from Raspberry Pi's keyring package, as on Raspberry Pi OS.
  pool=http://archive.raspberrypi.com/debian/pool/main/r/raspberrypi-archive-keyring/
  keyring=$(curl -fsSL "$pool" | grep -oE 'raspberrypi-archive-keyring_[^"]+_all\.deb' | sort -uV | tail -1)
  curl -fsSLo /tmp/keyring.deb "$pool$keyring"
  dpkg -i /tmp/keyring.deb >/dev/null
  key=$(dpkg -L raspberrypi-archive-keyring | grep -E '^/usr/share/keyrings/.*\.(gpg|pgp)$' | head -1)
  [ -n "$key" ] || fail "no key in $keyring"
  printf 'Types: deb\nURIs: http://archive.raspberrypi.com/debian/\nSuites: trixie\nComponents: main\nSigned-By: %s\n' \
    "$key" >/etc/apt/sources.list.d/raspi.sources
  apt-get update -qq
  echo "Raspberry Pi repository added ($keyring)"
fi

mkdir -p /boot/firmware
printf '[all]\ndtparam=audio=on\ncamera_auto_detect=1\n\n[cm5]\ndtoverlay=dwc2,dr_mode=host\n\n[all]\n' >/boot/firmware/config.txt
echo 'console=serial0,115200 console=tty1 root=PARTUUID=1234-02 rootfstype=ext4 fsck.repair=yes rootwait' >/boot/firmware/cmdline.txt
cp /boot/firmware/config.txt /tmp/config.orig
cp /boot/firmware/cmdline.txt /tmp/cmdline.orig

step "Install $(basename "$deb")"
apt-get install -y -q "$deb"
dpkg -s toony | grep -q '^Status: install ok installed' || fail "not installed"
apt-cache policy mpv retroarch plymouth | grep -E '^[a-z]|\*\*\*' || true

getent passwd toony >/dev/null || fail "user toony missing"
getent passwd toony-mpv >/dev/null || fail "user toony-mpv missing"
[ "$(stat -c %a:%U /etc/toony/toony.env)" = 600:root ] || fail "toony.env permissions"
[ "$(stat -c %a:%U /etc/sudoers.d/toony)" = 440:root ] || fail "sudoers permissions"
visudo -cf /etc/sudoers.d/toony
sudo -l -U toony | grep -q 'NOPASSWD: /usr/bin/systemctl stop toony-mpv.service, /usr/bin/systemctl start toony-mpv.service' ||
  fail "sudo rule"
grep -qx 'dtparam=uart0=on' /boot/firmware/config.txt || fail "uart0 not enabled"
for opt in console=tty3 quiet splash plymouth.ignore-serial-consoles; do
  grep -q " $opt\( \|$\)" /boot/firmware/cmdline.txt || fail "cmdline lacks $opt"
done
[ "$(plymouth-set-default-theme)" = toony-splash ] || fail "splash theme not selected"
for unit in toony.service toony-mpv.service; do
  [ -e "/etc/systemd/system/multi-user.target.wants/$unit" ] || fail "$unit not enabled"
done
systemd-analyze verify /usr/lib/systemd/system/toony.service /usr/lib/systemd/system/toony-mpv.service
for core in nestopia snes9x; do
  [ -f "/usr/lib/aarch64-linux-gnu/libretro/${core}_libretro.so" ] || fail "core $core missing"
done
ls /usr/share/toony/joypad-autoconfig/udev/*.cfg >/dev/null || fail "gamepad profiles missing"
/usr/bin/toony -h 2>&1 | grep -q -- -mpv-service || fail "firmware binary"

step "Reinstall (upgrade path): settings kept, boot files not changed twice"
sed -i 's/^JELLYFIN_USER=.*/JELLYFIN_USER=test-user/' /etc/toony/toony.env
cp /boot/firmware/cmdline.txt /tmp/cmdline.installed
apt-get install -y -q --reinstall -o Dpkg::Options::=--force-confold "$deb"
grep -qx 'JELLYFIN_USER=test-user' /etc/toony/toony.env || fail "settings overwritten"
[ "$(grep -c 'dtparam=uart0=on' /boot/firmware/config.txt)" = 1 ] || fail "uart0 added twice"
cmp -s /tmp/cmdline.installed /boot/firmware/cmdline.txt || fail "cmdline changed again"

step "Remove"
apt-get remove -y -q toony
[ "$(plymouth-set-default-theme)" != toony-splash ] || fail "splash theme still selected"
[ ! -e /etc/systemd/system/multi-user.target.wants/toony.service ] || fail "service still enabled"

step "Purge: boot files restored"
apt-get purge -y -q toony
cmp /tmp/config.orig /boot/firmware/config.txt || fail "config.txt not restored"
cmp /tmp/cmdline.orig /boot/firmware/cmdline.txt || fail "cmdline.txt not restored"
for p in /etc/toony /etc/sudoers.d/toony /var/lib/toony-setup; do
  [ ! -e "$p" ] || fail "$p left after purge"
done

echo
echo "PASS: package installs, upgrades, removes and purges cleanly"

#!/bin/sh
# Installs or updates the Plymouth boot splash on the Raspberry Pi. Run as root
# by `task install-splash -- user@host` from the staging directory it copied over.
set -eu

src=$(dirname "$0")
theme=/usr/share/plymouth/themes/toony-splash
cmdline=/boot/firmware/cmdline.txt

if ! command -v plymouth-set-default-theme >/dev/null; then
  apt-get update && apt-get install -y plymouth plymouth-themes
fi

install -d -m 0755 "$theme"
install -m 0644 "$src/SplashScreen.png" "$src/toony-splash.plymouth" \
  "$src/toony-splash.script" "$theme/"

# Selects the theme and rebuilds the initramfs (also needed when only the
# image changed, since Plymouth loads it from the initramfs).
plymouth-set-default-theme -R toony-splash

# Kernel command line: must stay a single line. Only changed if needed.
if [ "$(wc -l <"$cmdline")" -gt 1 ]; then
  echo "WARNING: $cmdline has more than one line - not changed." >&2
else
  line=$(cat "$cmdline")
  new=$(printf ' %s ' "$line" | sed 's/ console=tty1 / console=tty3 /; s/^ //; s/ $//')
  for opt in quiet splash plymouth.ignore-serial-consoles logo.nologo \
    loglevel=3 vt.global_cursor_default=0; do
    case " $new " in *" $opt "*) ;; *) new="$new $opt" ;; esac
  done
  if [ "$new" != "$line" ]; then
    cp "$cmdline" "$cmdline.bak"
    printf '%s\n' "$new" >"$cmdline"
    echo "Updated $cmdline (backup: $cmdline.bak)."
  fi
fi

rm -rf "$src"
echo "Splash screen installed. It shows from the next boot (sudo reboot)."

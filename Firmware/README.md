# Raspberry Pi 5 Setup Guide (Headless `mpv` + IPC + Go 1.27)

Complete setup guide for a headless Raspberry Pi 5 running 64-bit Raspberry Pi OS Lite, `mpv` over DRM/KMS in IPC standby mode via `systemd`, Go 1.27, hardware power button and 3.3V power LED, UART0 for a PN532 NFC reader, and an optional Plymouth boot splash screen.

## Quick Start

The firmware and the boot splash are installed from the development machine with [Task](https://taskfile.dev) (details in section 8). The Pi itself still needs the one-time setup from sections 1 to 4 (OS, hardware, UART, `mpv.service` and the `mpv` group).

```bash
task install -- user@toony.local          # build, copy and install the firmware as toony.service
task install-splash -- user@toony.local   # optional: install or update the boot splash
ssh user@toony.local 'sudo nano /etc/toony/toony.env && sudo systemctl restart toony'
```

| Step | Manual | Automated |
| :--- | :--- | :--- |
| OS, hardware, UART0, Wi-Fi, optional WireGuard (sections 1–2) | yes | — |
| `mpv` + `mpv.service` (sections 3–4) | yes | — |
| Go on the Pi (section 5) | optional | not needed: `task build` cross-compiles |
| Boot splash (section 6) | optional | `task install-splash` |
| Firmware + `toony.service` (sections 7–8) | — | `task install` |
| Read-only SD card (section 9) | optional, last | — |
| Games from RomM (section 10, experimental) | optional | `task install-games` |

---

## 1. Install Raspberry Pi OS Lite (64-bit)

1. Download and open **Raspberry Pi Imager**.
2. Select the target hardware and image:
   * **Raspberry Pi Device:** `Raspberry Pi 5`
   * **Operating System:** `Raspberry Pi OS (other)` → `Raspberry Pi OS Lite (64-bit)`
   * **Storage:** Your microSD card (or NVMe SSD)
3. Click **Next** → **Edit Settings** (OS Customisation) before flashing:
   * Set **hostname**, **username**, and **password**.
   * Configure **Wi-Fi** (if not using Ethernet) and **locale/timezone**. To change or add Wi-Fi networks later, see section 2.5.
   * Under **Services**, enable **SSH** (password or public-key authentication).
4. Write the image, insert the media into the Pi 5, power on, and connect via SSH:
   ```bash
   ssh <user>@<hostname>.local
   ```
5. Update the base system and confirm 64-bit userland:
   ```bash
   sudo apt update && sudo apt full-upgrade -y
   dpkg --print-architecture
   ```
   Confirm `dpkg --print-architecture` prints `arm64`, then reboot if the kernel or firmware updated:
   ```bash
   sudo reboot
   ```

---

## 2. Hardware & Interface Configuration

> **Safety Warning:** Always shut down cleanly and unplug the USB-C power supply before soldering on the board or connecting wires to the 40-pin GPIO header. Never wire an LED directly to the 3.3V rail without a series current-limiting resistor (220 Ω to 330 Ω).

### 2.1 External Power Button (`J2` Header + Connector Soldering)

The Raspberry Pi 5 handles power buttons natively in its onboard Power Management Integrated Circuit (PMIC). Two unpopulated plated through-holes labeled **`J2`** sit wired directly in parallel with the onboard power button (`PSW`), located beside the USB-C power port between the USB-C connector and the white RTC battery socket (`BAT`).

**Parts required:**
* 1× normally open (**NO**) momentary push button *(do not use a latching toggle switch; polarity does not matter)*
* 1× 2-pin **2.54 mm** male pin header (or 2-pin JST-XH connector) and matching 2-pin female jumper cable

**Assembly & test steps:**
1. **Disconnect power:** Shut down the Pi cleanly (`sudo poweroff`) and unplug the USB-C power cable. Confirm the onboard `STAT` LED is completely dark.
2. **Solder the `J2` connector:** Insert the 2-pin 2.54 mm male header into the two `J2` through-holes from the top side of the PCB and solder both pads on the underside (alternatively, solder the switch leads directly into the pads). Inspect both joints to ensure clean fillets with no solder bridge between the two pads.
3. **Connect the push button:** Attach the 2-pin female connector from your momentary switch onto the soldered `J2` pins (either orientation works).
4. **Verify button behavior:** Reconnect USB-C power and let the Pi boot. Test the external button—it mirrors the onboard `PSW` switch with zero OS configuration:
   * **Single press (running on OS Lite):** Triggers a clean OS shutdown.
   * **Single press (halted):** Wakes and boots the Pi 5 back up.
   * **Long press (5 seconds):** Forces a hard power-off.

### 2.2 Power Manager (PMIC / EEPROM) Configuration for 3.3V Power LED

By default, the Raspberry Pi 5 PMIC keeps the 3.3V GPIO rail powered even after a clean shutdown (`POWER_OFF_ON_HALT=0`), which would leave an LED wired to 3.3V illuminated permanently. Setting `POWER_OFF_ON_HALT=1` in the bootloader EEPROM instructs the PMIC to cut the 3.3V rail completely on halt while keeping the `J2` / `PSW` power button active for wake-up.

Configure this using **either** `raspi-config` or `rpi-eeprom-config`:

* **Option A — Using `raspi-config`:**
  ```bash
  sudo raspi-config
  ```
  Navigate to **Advanced Options** → **Shutdown Behaviour** → **Full power off**, confirm, and reboot when prompted.

* **Option B — Directly editing the EEPROM config:**
  ```bash
  sudo rpi-eeprom-config --edit
  ```
  Add or update the following lines (`WAKE_ON_GPIO=0` is required for `POWER_OFF_ON_HALT` to take effect; the `J2` / `PSW` button still wakes the Pi):
  ```ini
  POWER_OFF_ON_HALT=1
  WAKE_ON_GPIO=0
  ```
  Save, exit, and reboot:
  ```bash
  sudo reboot
  ```

**Verification:** After rebooting, run:
```bash
rpi-eeprom-config
```
Confirm `POWER_OFF_ON_HALT=1` and `WAKE_ON_GPIO=0` appear in the active configuration output. The edit only takes effect after the reboot that writes it to the EEPROM; if the LED stays on after shutdown, re-check this output first.

### 2.3 Wiring the External Power LED on 3.3V

With the PMIC configured to cut 3.3V on halt, wire the external power LED directly across the 3.3V rail and ground in series with a **220 Ω to 330 Ω** resistor.

**Parts required:**
* 1× standard LED
* 1× **220 Ω to 330 Ω** resistor (1/4 W)

| LED Leg | Series Component | Raspberry Pi 5 Header |
| :--- | :--- | :--- |
| **Anode (`+` / longer leg)** | **220 Ω – 330 Ω resistor** in series | **Pin 17 (`3.3V`)** *(or Pin 1)* |
| **Cathode (`-` / shorter leg / flat edge)** | Direct wire | **Pin 9 (`GND`)** *(or Pin 6, 14, 20, 25, 30, 34, 39)* |

*(Using **Pin 17** and **Pin 9** for the LED keeps **Pin 1** and **Pin 6** free right next to UART0 for the PN532 NFC module below.)*

**Steps & verification:**
1. Shut down and unplug USB-C power from the Pi 5.
2. Connect the resistor in series with the LED anode to **Pin 17 (`3.3V`)** and the LED cathode to **Pin 9 (`GND`)**.
3. Reconnect USB-C power—the power LED illuminates immediately as the Pi boots.
4. Press the `J2` power button to trigger a clean shutdown. Once the OS finishes halting, confirm the external power LED turns completely off; press `J2` again to confirm both the Pi and the LED power back on.

### 2.4 Enable `UART0` for PN532 NFC Module V3 (HSU Mode)

Set the PN532 V3 DIP switches to **HSU mode** (`SEL0 = OFF (0)`, `SEL1 = OFF (0)`) and wire it to **3.3V** (never 5V):

| PN532 V3 (Front / Back) | Raspberry Pi 5 Header | Signal |
| :--- | :--- | :--- |
| **GND** | **Pin 6** *(or any GND)* | Common Ground |
| **VCC** | **Pin 1** *(or Pin 17)* — **3.3V** | Power & Logic Reference |
| **SDA / TXD** | **Pin 10** (`GPIO 15` / `RXD0`) | Module TX → Pi RX |
| **SCL / RXD** | **Pin 8** (`GPIO 14` / `TXD0`) | Module RX ← Pi TX |

1. Enable `UART0` in `/boot/firmware/config.txt` under `[all]` (do **not** set `enable_uart=1` unless you want boot console output on pins 8/10):
   ```ini
   dtparam=uart0=on
   ```
2. Add your user to the `dialout` group and reboot:
   ```bash
   sudo usermod -aG dialout "$USER"
   sudo reboot
   ```
3. Verify the device node and RP1 pin muxing:
   ```bash
   ls -l /dev/ttyAMA0
   pinctrl get 14,15
   ```
   Confirm `/dev/ttyAMA0` exists (`root:dialout`) and both GPIO 14 (`TXD0`) and GPIO 15 (`RXD0`) report mode `a4`.

### 2.5 Wi-Fi Network

Raspberry Pi OS manages Wi-Fi with **NetworkManager**. The network entered in Raspberry Pi Imager (section 1) is set up already; use the steps below to change it or add more networks (e.g. moving the box to another home). The Pi connects at boot to the saved network in range with the highest priority, so several networks can be stored.

> **Over SSH via Wi-Fi:** switching networks drops your SSH session. Add the new network while the old one still works (it is saved even if it is not in range), or connect over Ethernet or with a keyboard on the Pi.

**Option A — `raspi-config`** (one network, menu-driven):
```bash
sudo raspi-config
```
Set the Wi-Fi country under **Localisation Options** → **WLAN Country** (Wi-Fi stays blocked until it is set), then enter SSID and passphrase under **System Options** → **Wireless LAN**.

**Option B — `nmcli`:**
1. Check the Wi-Fi radio and list the networks in range:
   ```bash
   nmcli radio wifi            # must print "enabled"; otherwise: sudo nmcli radio wifi on
   nmcli device wifi list
   ```
2. Connect and save the network (`--ask` prompts for the password, so it does not end up in the shell history). Append `hidden yes` for a hidden SSID:
   ```bash
   sudo nmcli --ask device wifi connect "<SSID>"
   ```
3. Optional: with several saved networks, prefer one (higher wins, default `0`), and turn off Wi-Fi power saving, which can make video streams stutter:
   ```bash
   nmcli connection show                    # profile names (Imager-created ones may start with "netplan-")
   sudo nmcli connection modify "<profile>" connection.autoconnect-priority 10
   sudo nmcli connection modify "<profile>" 802-11-wireless.powersave 2
   sudo nmcli connection up "<profile>"
   ```
4. Remove a network that is no longer needed:
   ```bash
   sudo nmcli connection delete "<profile>"
   ```

**Verification:**
```bash
nmcli connection show --active
ip -4 addr show wlan0
curl -fsS "$JELLYFIN_URL/System/Info/Public"   # the Jellyfin URL from /etc/toony/toony.env
```
Confirm the Wi-Fi profile is active, `wlan0` has an IPv4 address, and the Jellyfin server answers with a short JSON document. Then reboot once (`sudo reboot`) and check that the Pi reconnects by itself.

NetworkManager stores the profiles, including the Wi-Fi password in plain text, in `/etc/NetworkManager/system-connections/` (readable by root only).

### 2.6 Optional: WireGuard VPN Client

Use a WireGuard tunnel when the Jellyfin server is not on the same network as the Pi (e.g. the box is at a relative's home and Jellyfin runs at yours), or to reach the Pi over SSH from elsewhere. You need a WireGuard server (on your router or a server) that accepts this Pi as a peer. The tunnel is set up with NetworkManager, like Wi-Fi (section 2.5), so it comes up by itself at boot.

> If the read-only file system is on (section 9), turn it off first, or the tunnel profile is lost at the next reboot.

1. Install the WireGuard tools (the kernel module is part of the Raspberry Pi kernel):
   ```bash
   sudo apt install -y wireguard-tools
   ```
2. Create a key pair on the Pi, so the private key never leaves it, and register the **public** key as a new peer on the server (the server gives the Pi its tunnel address, e.g. `10.8.0.5`):
   ```bash
   umask 077
   wg genkey | tee wg-private.key | wg pubkey > wg-public.key
   cat wg-public.key
   ```
   *(If your server generates complete client configurations instead, copy its file to the Pi as `wg0.conf` and continue with step 4.)*
3. Create `wg0.conf` in your home directory (the file name becomes the interface name, so keep `wg0`):
   ```ini
   [Interface]
   PrivateKey = <contents of wg-private.key>
   Address = 10.8.0.5/32
   # Optional: DNS server reachable through the tunnel, e.g. to resolve jellyfin.home
   # DNS = 10.8.0.1

   [Peer]
   PublicKey = <public key of the server>
   # PresharedKey = <optional, if the server uses one>
   Endpoint = vpn.example.org:51820
   # Only the tunnel and the remote network go through the VPN (split tunnel).
   # 0.0.0.0/0 would send all traffic through it.
   AllowedIPs = 10.8.0.0/24, 192.168.10.0/24
   # Keeps the tunnel open through NAT routers, so the Pi stays reachable
   PersistentKeepalive = 25
   ```
   The remote network in `AllowedIPs` (here `192.168.10.0/24`) must not overlap with the local network the Pi is in. NetworkManager ignores `PreUp` / `PostUp` / `PreDown` / `PostDown` lines.
4. Import the configuration as a NetworkManager profile, make it start at boot and bring it up, then delete the key files (the profile holds the key now):
   ```bash
   sudo nmcli connection import type wireguard file wg0.conf
   sudo nmcli connection modify wg0 connection.autoconnect yes
   sudo nmcli connection up wg0
   shred -u wg0.conf wg-private.key wg-public.key
   ```
5. Point Toony at Jellyfin through the tunnel: set `JELLYFIN_URL` in `/etc/toony/toony.env` to the address on the remote network (e.g. `http://192.168.10.20:8096`) and run `sudo systemctl restart toony`. If the tunnel is not up yet at boot, the firmware fails to reach Jellyfin, exits, and `systemd` restarts it every 3 seconds until it connects.

**Verification:**
```bash
nmcli connection show --active      # wg0 is listed
sudo wg show wg0                    # "latest handshake" is recent; transfer counters grow
ping -c 3 10.8.0.1                  # the server's tunnel address
curl -fsS http://192.168.10.20:8096/System/Info/Public
```
Reboot once and check that `wg0` comes up by itself. No handshake usually means a wrong public key on either side, a wrong `Endpoint`, or the server's UDP port not being forwarded.

To change the configuration, edit it with `sudo nmcli connection edit wg0` or delete the profile (`sudo nmcli connection delete wg0`) and import a new `wg0.conf`. The private key is stored in the profile under `/etc/NetworkManager/system-connections/` (readable by root only).

---

## 3. Install `mpv` and `socat`

Install `mpv` along with `socat` for testing the JSON IPC socket from the shell:

```bash
sudo apt update
sudo apt install -y mpv socat
```

Verify the installation:

```bash
mpv --version
```

---

## 4. Start `mpv` at Boot Using `systemd` (DRM/KMS + IPC Standby)

This configuration runs `mpv` headless directly on the display via DRM/KMS, holds a black standby screen (`--force-window=immediate`), and exposes a group-accessible JSON IPC socket at `/run/mpv/mpv.sock`.

### 4.1 Create the `mpv` System User and Grant Socket Access

```bash
sudo useradd -r -s /usr/sbin/nologin mpv
sudo usermod -aG mpv "$USER"
newgrp mpv
```

*(Reconnect your SSH session later so all new shells inherit the `mpv` group automatically.)*

### 4.2 Create `/etc/systemd/system/mpv.service`

```bash
sudo nano /etc/systemd/system/mpv.service
```

Paste the following unit file:

```ini
[Unit]
Description=Headless mpv Media Player (DRM/KMS + IPC Standby)
After=systemd-user-sessions.service sound.target plymouth-quit.service
Conflicts=getty@tty1.service

[Service]
Type=simple
User=mpv
Group=mpv
SupplementaryGroups=video render audio input

# Claim tty1 cleanly so the console login prompt does not fight DRM/KMS
StandardInput=tty
TTYPath=/dev/tty1
TTYReset=yes
TTYVHangup=yes
TTYVTDisallocate=yes

# Send logs to journald instead of drawing text over the display
StandardOutput=journal
StandardError=journal

# Auto-create /run/mpv with group traversal permissions
RuntimeDirectory=mpv
RuntimeDirectoryMode=0770

# The mpv system user has no home directory. The GPU driver (Mesa) and mpv
# put their shader caches under $XDG_CACHE_HOME, so point it at a directory
# systemd creates for the service (/var/cache/mpv, owned by mpv)
CacheDirectory=mpv
Environment=XDG_CACHE_HOME=/var/cache/mpv

ExecStartPre=/usr/bin/rm -f /run/mpv/mpv.sock
ExecStart=/usr/bin/mpv \
    --idle=yes \
    --no-terminal \
    --force-window=immediate \
    --vo=gpu \
    --gpu-context=drm \
    --hwdec=drm \
    --ao=alsa \
    --no-osc \
    --osd-level=0 \
    --input-ipc-server=/run/mpv/mpv.sock

# mpv hardcodes socket mode 0600; widen to 0660 for the mpv group once created
ExecStartPost=/bin/sh -c 'until [ -S /run/mpv/mpv.sock ]; do sleep 0.1; done; chmod 0660 /run/mpv/mpv.sock'
TimeoutStartSec=15

Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
```

### 4.3 Enable, Start, and Verify

```bash
sudo systemd-analyze verify /etc/systemd/system/mpv.service
sudo systemctl daemon-reload
sudo systemctl enable --now mpv.service
```

Verify the service status, socket permissions, and IPC response:

```bash
sudo systemctl status mpv.service
sudo ls -ld /run/mpv /run/mpv/mpv.sock
printf '%s\n' '{"command": ["get_property", "idle-active"]}' | socat - /run/mpv/mpv.sock
```

Expected results:
* `/run/mpv` is `drwxrwx--- mpv mpv` and `/run/mpv/mpv.sock` is `srw-rw---- mpv mpv`.
* `socat` returns `{"data":true,"request_id":0,"error":"success"}`.

Optional on-screen IPC overlay test (displays centered text for 5 seconds while keeping `--osd-level=0`):

```bash
{
  printf '%s\n' '{"command": {"name": "osd-overlay", "id": 1, "format": "ass-events", "data": "{\\an5\\fs55\\c&HFFFFFF&}Ready"}}'
  sleep 5
} | socat - /run/mpv/mpv.sock
```

### 4.4 Troubleshooting: `permission denied` on `/run/mpv/mpv.sock`

The firmware logs `connect mpv (/run/mpv/mpv.sock): ... connect: permission denied` when the user it runs as may not open the socket. Connecting needs **both** write permission for the `mpv` group on the socket (`srw-rw----`) **and** membership in the `mpv` group in the running process. Check the four usual causes in this order (`<user>` is the user Toony runs as):

```bash
sudo ls -ld /run/mpv /run/mpv/mpv.sock                       # 1 + 2
getent group mpv                                             # 3
systemctl show toony -p User -p SupplementaryGroups          # 3
sudo cat /proc/$(systemctl show -p MainPID --value toony)/status | grep Groups   # 4 (while it runs)
```

1. **Socket is `srw-------` (mode 0600):** the `ExecStartPost` line that widens it to 0660 is missing or failed, e.g. an older `mpv.service`. Compare `/etc/systemd/system/mpv.service` with section 4.2, especially the `ExecStartPost=` line, then:
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl restart mpv.service
   sudo systemctl status mpv.service        # ExecStartPost must show status=0/SUCCESS
   sudo systemctl restart toony.service
   ```
2. **`/run/mpv` is not `drwxrwx--- mpv mpv`:** `RuntimeDirectory=mpv` and `RuntimeDirectoryMode=0770` are missing in `mpv.service`, or the service does not run as `User=mpv` / `Group=mpv`. Fix the unit as in section 4.2 and restart both services as in 1.
3. **The `mpv` group is missing, or the service does not get it:** `getent group mpv` must print a line (otherwise create the user and group as in section 4.1). `toony.service` must show `SupplementaryGroups=dialout mpv video` and the right `User=`; if not, run `task install -- <user>@<host>` again, which rewrites the unit.
4. **Firmware started by hand from an SSH shell:** a group added with `usermod -aG mpv` only applies to new logins, so a shell opened before that lacks it (check with `id -nG`; `mpv` must be listed). Log out and in again, or start it with the group for this one command: `sg mpv -c '/usr/local/bin/toony ...'`. Usually it is simpler to stop the manual run and use the service (`sudo systemctl restart toony`, logs with `journalctl -u toony -f`), which gets the group from `SupplementaryGroups=` regardless of logins.

Test the socket as the firmware user, with the same groups the service gets:
```bash
sudo systemd-run --pty --uid=<user> -p SupplementaryGroups=mpv \
  sh -c 'printf "%s\n" "{\"command\": [\"get_property\", \"idle-active\"]}" | socat - /run/mpv/mpv.sock'
```
`{"data":true,...,"error":"success"}` means the permissions are right; Toony will connect after `sudo systemctl restart toony`.

---

## 5. Optional: Install Go 1.27 on the Pi

> **Not needed for `task install`:** the firmware is cross-compiled on the development machine (`GOOS=linux GOARCH=arm64`, no cgo). Install Go on the Pi only if you want to build or run the tests there.

Install the official 64-bit ARM binary distribution directly into `/usr/local/go` (avoid the outdated `apt` `golang-go` package):

```bash
sudo apt remove -y golang-go golang 2>/dev/null || true

GO_VER=$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1)
curl -fLO "https://go.dev/dl/${GO_VER}.linux-arm64.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "${GO_VER}.linux-arm64.tar.gz"
rm -f "${GO_VER}.linux-arm64.tar.gz"
```

Expose `/usr/local/go/bin` system-wide and for interactive shells:

```bash
echo 'export PATH="/usr/local/go/bin:$PATH"' | sudo tee /etc/profile.d/go.sh
echo 'export PATH="/usr/local/go/bin:$HOME/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

Verify the installation:

```bash
which go && go version
```

Expected output: `/usr/local/go/bin/go` and `go version go1.27.x linux/arm64`.

---

## 6. Optional: Custom Boot Splash Screen (Plymouth)

> **Automated:** `task install-splash -- user@toony.local` (see section 8) does all the steps below and can be run again to update the image. The manual steps are kept for reference.

1. Install Plymouth and create the `toony-splash` theme folder containing `Firmware/ui/SplashScreen.png` (run from your repository root, or adjust the source path accordingly):
   ```bash
   sudo apt install -y plymouth plymouth-themes
   sudo mkdir -p /usr/share/plymouth/themes/toony-splash
   sudo cp Firmware/ui/SplashScreen.png /usr/share/plymouth/themes/toony-splash/SplashScreen.png
   ```
2. Create `/usr/share/plymouth/themes/toony-splash/toony-splash.plymouth`:
   ```ini
   [Plymouth Theme]
   Name=Toony Splash
   Description=Static PNG boot splash
   ModuleName=script

   [script]
   ImageDir=/usr/share/plymouth/themes/toony-splash
   ScriptFile=/usr/share/plymouth/themes/toony-splash/toony-splash.script
   ```
3. Create `/usr/share/plymouth/themes/toony-splash/toony-splash.script`:
   ```c
   Window.SetBackgroundTopColor(0, 0, 0);
   Window.SetBackgroundBottomColor(0, 0, 0);

   img = Image("SplashScreen.png");
   scale_x = Window.GetWidth() / img.GetWidth();
   scale_y = Window.GetHeight() / img.GetHeight();
   if (scale_x < scale_y)
       scale = scale_x;
   else
       scale = scale_y;

   scaled = img.Scale(img.GetWidth() * scale, img.GetHeight() * scale);
   sprite = Sprite(scaled);
   sprite.SetX(Window.GetWidth() / 2 - scaled.GetWidth() / 2);
   sprite.SetY(Window.GetHeight() / 2 - scaled.GetHeight() / 2);
   sprite.SetZ(-100);
   ```
4. Activate the theme and rebuild the initramfs:
   ```bash
   sudo plymouth-set-default-theme -R toony-splash
   ```
5. Edit `/boot/firmware/cmdline.txt` (keep everything on a **single line**), change `console=tty1` to `console=tty3`, and append:
   ```text
   quiet splash plymouth.ignore-serial-consoles logo.nologo loglevel=3 vt.global_cursor_default=0
   ```
   Verify `wc -l /boot/firmware/cmdline.txt` outputs `1`, then reboot (`sudo reboot`). Because `mpv.service` already includes `After=... plymouth-quit.service`, `mpv` waits for Plymouth to release DRM master before taking over the display.

---

## 7. Firmware Configuration (NFC → Jellyfin → mpv)

The firmware waits for an NFC tag, finds the Jellyfin **series** tagged `rfid:<uid>` (or, if no series has that tag, the **movie** with it) (UID as lowercase hex, e.g. `rfid:04a1b2c3d4e5f6`; the UID is logged on every scan), and plays it in `mpv` over IPC: it resumes the most recently watched episode if that was left unfinished, otherwise plays the one after it. While the tag stays on the reader, episodes continue one after another; after the last episode it starts over at the first. A movie resumes where it was stopped; when it has played to the end, the "Remove card" screen is shown until the card is taken out. Removing the tag for longer than `-removal-grace` (default `2s`; shorter read dropouts of a tag still on the reader are ignored) stops playback and saves the resume point, so placing it back continues where it left off. Resume points are also saved every 30 s and on shutdown, and an episode played to the end is marked as watched.

| Setting | Flag | Environment |
| :--- | :--- | :--- |
| Jellyfin server URL | `-jellyfin-url` | `JELLYFIN_URL` |
| Jellyfin user (name or ID) | `-jellyfin-user` | `JELLYFIN_USER` |
| Jellyfin API token (Dashboard → API Keys) | — | `JELLYFIN_TOKEN` |
| PN532 serial device | `-serial` | — (default `/dev/ttyAMA0`) |
| mpv IPC socket | `-mpv` | — (default `/run/mpv/mpv.sock`) |
| Tag-removal grace period | `-removal-grace` | — (default `2s`) |
| HDMI CEC adapter (empty disables) | `-cec` | — (default `/dev/cec0`) |
| Seek step for fast-forward / rewind | `-cec-seek` | — (default `30s`) |

Set `PN532_DEBUG=1` to log every reader poll when diagnosing tag detection.

### 7.1 Screens and TV Icon

| Image | Shown |
| :--- | :--- |
| `ui/InsertCard.png` | Full screen while no tag is on the reader |
| `ui/RemoveCard.png` | Full screen after a movie has played to its end, until the card is removed |
| `ui/TVIcon.png` | Small logo in the top-right corner while a video plays (6.75 % of the screen width, 75 % opacity) |
| `ui/SplashScreen.png` | Boot splash only; not part of the firmware, installed by `task install-splash` (section 6) |

When an episode starts, "Season n · Episode m" and the episode title are shown as text at the bottom centre for 5 seconds (constant `infoDuration` in `player.go`). Movies get no caption.

When a tag is scanned that no series or movie in Jellyfin is tagged with, the screen goes black and shows the tag UID as a QR code in the centre (45 % of the screen height), with "Unknown Tag" above it, until the card is removed. A video that was still playing is stopped and its resume point saved. Scan the code with a phone, then add the tag `rfid:<uid>` to the series or movie in Jellyfin.

The first three images are compiled into the executable (`go:embed`), so only the binary has to be deployed. After changing one, run `task install` again; after changing the splash image, run `task install-splash` again.

At startup the firmware reads the screen size from `mpv` (`osd-width` × `osd-height`), scales the images (screens to fit, aspect ratio kept and centred; the icon to its corner size; high-quality Catmull-Rom filter) and writes them as raw BGRA bitmaps with premultiplied alpha to `/run/mpv/toony-*.bgra`. They are shown with `mpv`'s `overlay-add` command, the screens on top of the idle black window (transparent parts show black). `/run/mpv` is used because the `mpv` user can read it and the firmware user can write to it through the `mpv` group (see section 4.1). Each 4K bitmap takes about 33 MB in `/run` (RAM).

### 7.2 TV Remote Control (HDMI CEC)

The firmware registers on the HDMI CEC bus as a playback device named **Toony** and maps the TV remote's keys:

| Remote key | Action |
| :--- | :--- |
| Play | Resume |
| Pause, Play/Pause (combined key) | Toggle pause; the progress bar is shown while paused |
| Fast forward / Forward | Seek forward by `-cec-seek`; the progress bar is shown for 5 s |
| Rewind / Backward | Seek backward by `-cec-seek`; the progress bar is shown for 5 s |

**Progress bar:** a rounded bar at the bottom centre (60 % of the screen width, at 87 % of the screen height) with a white outline on a translucent dark track; the part already watched is filled white. Left of the bar is the current position (`12:34`), right of it the remaining and total time (`-32:10 / 44:44`); videos of an hour or more use `h:mm:ss`. Below the bar, centred, is the title: `Series · Season 2 · Episode 7 · Episode title` for an episode, the film title for a movie. It appears while the video is paused, and after fast forward / rewind it stays for 5 seconds after the last key press, moving with the video. It replaces the season/episode caption if both would show. Size, position and timing are constants at the top of `progress.go`; it is drawn as an ASS vector drawing through `osd-overlay`, so it is sharp at any resolution.

At startup the firmware sends *Active Source*, so a TV that is on switches to the Pi's input (a TV in standby stays off). Whenever a video starts, it sends *Image View On* (wakes the TV from standby) and *Active Source* again.

It uses the kernel CEC device `/dev/cec0` (`/dev/cec1` for the second HDMI port). If the adapter cannot be opened, the firmware runs without remote control. Requirements:

* CEC enabled on the TV (often branded, e.g. Samsung *Anynet+*, LG *SimpLink*, Sony *Bravia Sync*).
* The firmware user can open the device: check the group with `ls -l /dev/cec*` (usually `video`) and add the user to it, e.g. `sudo usermod -aG video "$USER"`.
* No other program uses CEC at the same time (`cec-client`, `cec-ctl --playback`, …).

To see which keys your TV forwards, stop the firmware and run `cec-ctl -d /dev/cec0 --playback` followed by `cec-ctl -d /dev/cec0 --monitor` (package `v4l-utils`) while pressing keys.

---

## 8. Build and Install (Taskfile)

Requires [Task](https://taskfile.dev) and Go on the development machine; the Pi needs SSH access and `sudo`, and `mpv.service` with the `mpv` group (section 4) must already be set up, otherwise `toony.service` cannot start. Run `task` without arguments to list all tasks.

```bash
task build                      # cross-compile for linux/arm64 -> build/toony
task test                       # run the tests locally
task install -- user@toony.local
task install-splash -- user@toony.local   # optional boot splash (section 6)
task install-games -- user@toony.local    # experimental: RetroArch for RomM games (section 10)
```

`task install` builds the binary, copies it to the Pi and runs `deploy/install.sh` there (asks for the `sudo` password):

* `/usr/local/bin/toony`: the firmware (images are embedded).
* `/etc/toony/toony.env`: the Jellyfin settings and optional flags (`TOONY_ARGS`). It is created from `deploy/toony.env.example` on the first install only and readable by root only; edit it on the Pi.
* `/etc/systemd/system/toony.service`: runs the firmware at boot as `user` with the groups `dialout` (NFC reader), `mpv` (mpv socket) and `video` (HDMI CEC), after `mpv.service`. It is enabled, and restarted if a token is configured.

Run `task install` again to update the firmware: the binary and the unit file are replaced, `/etc/toony/toony.env` is kept. The staging directory `/tmp/toony-install` on the Pi is removed afterwards.

`task install-splash` copies `ui/SplashScreen.png` and the Plymouth theme from `deploy/splash/` to the Pi and runs `deploy/install-splash.sh` there (asks for the `sudo` password). The script installs Plymouth if it is missing, installs or updates the `toony-splash` theme, rebuilds the initramfs and applies the `cmdline.txt` changes from section 6 (only those still missing, with a backup in `cmdline.txt.bak`). Run it again after changing the image; it takes effect at the next reboot.

```bash
sudo nano /etc/toony/toony.env && sudo systemctl restart toony
journalctl -u toony -f
```

> **Read-only SD card:** while the overlay file system (section 9) is on, `task install`, `task install-splash` and edits to `/etc/toony/toony.env` seem to work but are lost at the next reboot. Turn it off first.

---

## 9. Optional: Read-Only File System (Overlay)

Do this last, once everything works. With the overlay file system on, the SD card is mounted read-only and all writes go to a RAM layer that is discarded at every reboot. Pulling the power plug can then no longer corrupt the card, and the card wears less.

Toony works unchanged on a read-only card: resume points and watched state are stored in Jellyfin, and the screen bitmaps go to `/run/mpv` (RAM). Side effects:

* **Every change is lost at reboot:** firmware updates (`task install`), the splash screen (`task install-splash`), `/etc/toony/toony.env`, Wi-Fi networks and the WireGuard tunnel (sections 2.5–2.6), `apt` upgrades. Turn the overlay off first, make the change, then turn it on again.
* **Logs** (`journalctl`) only cover the current boot.
* **Shader cache** (`/var/cache/mpv`) is rebuilt at every boot, so the first video after a boot may start slightly slower.
* Writes use RAM, which is no concern for the little Toony writes.

### 9.1 Turn On

```bash
sudo raspi-config
```
Go to **Performance Options** → **Overlay File System** (on some versions under **Advanced Options**), answer **Yes** to enable the overlay and **Yes** to make the boot partition write-protected, then reboot. Enabling it rebuilds the initramfs, which takes a minute.

Non-interactive alternative:
```bash
sudo raspi-config nonint enable_overlayfs
sudo raspi-config nonint enable_bootro
sudo reboot
```

### 9.2 Verify

```bash
findmnt -n -o FSTYPE /                  # "overlay" = read-only overlay active
findmnt -n -o OPTIONS /boot/firmware    # starts with "ro" = boot partition write-protected
```

As a test, create a file (`sudo touch /etc/overlay-test`), reboot and confirm it is gone.

### 9.3 Turn Off (for Updates and Configuration Changes)

Use the same `raspi-config` menu, answer **No** to both questions and reboot. Check with `findmnt -n -o FSTYPE /` that `/` is no longer `overlay` (e.g. `ext4`) before you change anything, then make the changes, test them and turn the overlay on again (section 9.1).

```bash
sudo raspi-config nonint disable_overlayfs
sudo raspi-config nonint disable_bootro
sudo reboot
```

If the non-interactive commands do not take effect on your Raspberry Pi OS version, use the menu; it is the documented way.

---

## 10. Experimental: Games from RomM (RetroArch)

A card can also stand for a NES or SNES game in a [RomM](https://github.com/rommapp/romm) library. When the card is put on the reader, Toony downloads the game to `/tmp/toony-game`, stops `mpv` and starts [RetroArch](https://www.retroarch.com) full screen (directly on the display, no desktop). When the card is removed (after the same grace period as videos), RetroArch saves the game state and quits, the state and the in-game save are uploaded to RomM, the downloaded files are deleted and `mpv` comes back with the "Insert card" screen. Putting the card back continues where it was left.

> **Experimental:** the RetroArch part was tested on the Pi (display, sound, quitting); the complete flow with a real RomM server and a gamepad still has to be tried.

### 10.1 How It Works

* **Card → game:** if no Jellyfin series or movie is tagged for a card, Toony looks for a RomM **collection** named `rfid:<uid>` (same UID format as for Jellyfin, e.g. `rfid:04a1b2c3d4e5f6`). The collection must contain exactly **one** game. If neither exists, the "Unknown Tag" QR code is shown as before.
* **Platforms and cores:** NES → **Nestopia**, SNES → **Snes9x** (Debian packages `libretro-nestopia`, `libretro-snes9x`). Other platforms show "Game error … not supported"; the table is `retroarchCores` in `romm.go`.
* **Start:** the ROM, the newest in-game save (`<rom>.srm`, any emulator) and Toony's last save state (`<rom>.state.auto`) are downloaded to `/tmp/toony-game`; RetroArch loads both automatically. The screen shows "Starting game…" meanwhile.
* **Card removed:** Toony sends `QUIT` to RetroArch's network command port (UDP `127.0.0.1:55355`). RetroArch writes the save state and the in-game save as it exits; Toony uploads the state to RomM as `toony-resume.state` (emulator `retroarch-<core>`, updated in place) and the save if it changed (it updates the save that was loaded, or adds `<rom>.srm`). If RetroArch does not quit within 10 s, it gets `SIGTERM`, then `SIGKILL`.
* **Quit in RetroArch itself** (its menu, or a crash) while the card is on the reader: the state is uploaded as above, video comes back and the "Remove card" screen is shown until the card is removed.
* **RetroArch settings:** a complete config is written per game (`/tmp/toony-game/retroarch.cfg`): KMS full screen at **1920×1080, 60 Hz** (a 4K TV's preferred mode is often 2160p at 30 Hz, where the emulation stalls on the Pi 5: no picture updates and no sound), ALSA sound (HDMI, like mpv), udev gamepads, no on-screen notifications, no "press again to quit". The user's own `~/.config/retroarch` is not used.
* **Display switch:** the firmware runs `sudo systemctl stop mpv.service` / `start mpv.service`, allowed by `/etc/sudoers.d/toony-games`. While a game runs, the TV remote does nothing.
* **Controls:** USB or Bluetooth gamepads (udev).

### 10.2 Install

1. In RomM, create an **API token** for the user whose games and saves Toony should use (user profile → API tokens). It needs read access to ROMs and collections and read/write access to saves and states.
2. Install the firmware and RetroArch (turn off the read-only file system first, section 9):
   ```bash
   task install       -- user@toony.local
   task install-games -- user@toony.local   # RetroArch, Nestopia, Snes9x, sudo rule
   ```
3. On the Pi, fill in the RomM settings in `/etc/toony/toony.env` (the install adds empty lines) and restart:
   ```ini
   ROMM_URL=https://romm.example.org
   ROMM_TOKEN=rmm_...
   ```
   ```bash
   sudo nano /etc/toony/toony.env && sudo systemctl restart toony
   journalctl -u toony -f        # shows "games enabled (RomM …, RetroArch)"
   ```
4. In RomM, create a collection named `rfid:<uid>` with the game in it. The UID is in the log when the card is scanned (or in the "Unknown Tag" QR code).

| Setting | Flag | Environment |
| :--- | :--- | :--- |
| RomM server URL (games only with URL **and** token; either empty disables them) | `-romm-url` | `ROMM_URL` |
| RomM API token (see URL) | — | `ROMM_TOKEN` |
| RetroArch binary | `-retroarch` | — (default `/usr/bin/retroarch`) |
| RetroArch cores directory | `-retroarch-cores` | — (default `/usr/lib/aarch64-linux-gnu/libretro`) |
| Game files while a game runs | `-game-dir` | — (default `/tmp/toony-game`, deleted after each game) |

### 10.3 Limitations and Known Issues

* **Gamepad mapping:** Debian's RetroArch has no gamepad profiles, so `task install-games` downloads RetroArch's [official collection](https://github.com/libretro/retroarch-joypad-autoconfig) (udev profiles) to `/usr/share/libretro/autoconfig/udev`. Without a profile a pad is detected but no button does anything. A pad that is not in the collection needs its own `.cfg` file there (same format; button numbers e.g. from `evtest`). Run `task install-games` again to update the collection.
* **Save states fit one core:** states from RomM's web player (EmulatorJS) are not loaded, only Toony's own `toony-resume.state`. In-game saves (`.srm`) are shared.
* **No state on power loss:** the state is only stored when the card is removed or RetroArch quits.
* **Switching** takes a few seconds in each direction (download, mpv stops, RetroArch starts; on return the screen images are prepared again).
* RomM's save API in setups with save sync across devices may refuse an update (`409`); the error is logged.

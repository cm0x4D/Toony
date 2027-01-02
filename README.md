![Toony](Title.png)

# What is Toony?

Toony is a small box that sits next to your TV and turns cartridges into TV shows, movies and games. Insert a cartridge and it starts playing. Pull it out and it stops. Insert it again later and it picks up exactly where it left off. No menus, no apps, no remote needed: if you can insert a cartridge, you can use Toony.

Under the hood, Toony is a Raspberry Pi 5 with an NFC reader in a 3D-printed case. It streams TV shows and movies from your own [Jellyfin](https://jellyfin.org) media server and plays NES and SNES games from your own [RomM](https://romm.app) server. Each cartridge has an RFID/NFC sticker on its back. The sticker's ID is linked to a show, a movie or a game on your server.

## See it in action

[![Toony in action](https://img.youtube.com/vi/X_oiW1US6eo/maxresdefault.jpg)](https://youtu.be/X_oiW1US6eo)

The video shows:

1. Starting a TV show
2. Continuing the TV show
3. Starting a movie
4. Continuing the movie
5. Starting a NES game
6. Continuing the NES game

## How it works

- **Insert a cartridge** and the TV show, movie or game linked to it starts.
- **Pull the cartridge out** and Toony stops 5 seconds later. Insert it again within those 5 seconds and it just keeps going.
- **Insert the cartridge again later** and playback continues at exactly the same position. Games continue at exactly the same moment.

That's it. It is that simple.

## Features

**TV shows and movies from Jellyfin**

- Plays TV shows and movies straight from your Jellyfin server.
- A TV show cartridge continues with the episode you were watching, or with the next one if you finished it. When an episode ends, the next one starts automatically, and after the last episode the show starts over.
- The position is saved to Jellyfin when the cartridge is pulled out, every 30 seconds and when Toony shuts down, so the watch state is the same in all your other Jellyfin apps. An episode played to the end is marked as watched.
- When an episode starts, the season, the episode number and the title are shown for 5 seconds.
- When a movie has played to the end, Toony asks you to take out the cartridge.
- Linking a cartridge is done in Jellyfin itself by adding the sticker's ID as a tag to the show or movie: no extra app or database needed.

**NES and SNES games from RomM**

- Plays NES and SNES games from your RomM server with RetroArch and a gamepad.
- When the cartridge is pulled out, the game state and in-game saves are uploaded to RomM, and the game continues at exactly the same moment the next time the cartridge is inserted.

> **Experimental:** RetroArch was tested on Toony (picture, sound, quitting), but the complete flow with a real RomM server and a gamepad still has to be tried.

**Living-room friendly**

- Turns on the TV when playback starts, and switches the TV to Toony when Toony starts (HDMI CEC).
- Use your TV remote to pause, resume, fast-forward and rewind (HDMI CEC).
- A progress bar with the title, the elapsed and the remaining time is shown while paused and when seeking.
- Clear on-screen messages tell you what to do, for example to insert a cartridge.
- Power button and power LED to switch Toony on and off cleanly.

# Parts to Buy

Prices are indicative, in €, and were taken when this list was made. Farnell prices are without VAT. Many parts only come in packs, so the table shows both the pack you buy and how many pieces Toony needs. AliExpress shows prices in the currency set in your account.

### Electronics

| Qty | Part | Where to buy | Price |
| ---: | :--- | :--- | ---: |
| 1 | Raspberry Pi 5, 2 GB | [Farnell](https://de.farnell.com/raspberry-pi/raspberry-pi-5-2g/rpi-5-board-2-4ghz-2gb-arm-cortex/dp/4531087) | 51.76 € |
| 1 | Raspberry Pi 5 Active Cooler (SC1148) | [Farnell](https://de.farnell.com/raspberry-pi/sc1148/l-fter-f-k-hlung-raspberry-pi/dp/4263049) | 4.31 € |
| 1 | Raspberry Pi 27W USB-C Power Supply, EU (SC1152) | [Raspberry Pi](https://www.raspberrypi.com/products/27w-power-supply/) | 12.40 € |
| 1 | Raspberry Pi microSD card, 32 GB (SC1628) | [Raspberry Pi](https://www.raspberrypi.com/products/sd-cards/) | 14.96 € |
| 1 | PN532 NFC/RFID module V3 | [AliExpress](https://de.aliexpress.com/item/1005009007315353.html) | 3.33 € |
| 1 | PBS-110 push button, black | [AliExpress](https://de.aliexpress.com/item/1005008777027854.html) | 0.75 € |
| 1 | Yellow LED, 3 mm (pack of 100) | [AliExpress](https://de.aliexpress.com/item/1005003344548231.html) | 4.77 € |
| 1 | Resistor 220 Ω, 1/4 W, for the LED (pack of 100) | [AliExpress](https://de.aliexpress.com/item/1005008460201784.html) | 0.55 € |
| 8 | Jumper wires (pack of 40) | [AliExpress](https://de.aliexpress.com/item/1005003219096948.html) | 4.00 € |

### Cartridges

| Qty | Part | Where to buy | Price |
| ---: | :--- | :--- | ---: |
| 1 per cartridge | NFC sticker NTAG213, 25 mm, 10 pcs | [AliExpress](https://de.aliexpress.com/item/1005013730173494.html) | 1.83 € |
| 2 | High-gloss sticker sheets for laser printers | any office supplies store | 0.50 € |

### Hardware

| Qty | Part | Where to buy | Price |
| ---: | :--- | :--- | ---: |
| 6 | Heat-set inserts M2.5 × 3 mm (pack of 100) | [AliExpress](https://de.aliexpress.com/item/1005006472702418.html) | 2.70 € |
| 4 | Heat-set inserts M4 × 4 mm (pack of 50) | [AliExpress](https://de.aliexpress.com/item/1005006472702418.html) | 2.70 € |
| 6 | Screws M2.5 × 5 mm | any hardware store | – |
| 4 | Screws M4 × 65 mm | any hardware store | – |

### Filament

| Amount | Filament | Where to buy | Price |
| ---: | :--- | :--- | ---: |
| 160 g | Elegoo Rapid PETG, black, 1.75 mm | Elegoo | 2.24 € |
| 40 g | Polymaker PolyLite PETG, gold, 1.75 mm | 3DJake | 0.82 € |
| 40 g | Elegoo PLA, grey, 1.75 mm | Elegoo | 0.52 € |

The filament prices are the share of a 1 kg spool (14.00 €, 20.50 € and 13.00 €) used by the parts.

**Total: 108.14 €** without the screws. This counts whole packs, but only the filament the parts use.

Got a Raspberry Pi 5 lying around in a drawer? Then Toony is the perfect project for it:

- **56.38 €** if you already have a Raspberry Pi 5.
- **29.02 €** if you also have its power supply and a microSD card.

Toony needs a Raspberry Pi 5. Other models are not tested and may not fit the case.

# 3D Printing the Case

All files are in the [Mechanics](Mechanics) folder. The easiest way to start is the ready-made project [Toony.3mf](Mechanics/Toony.3mf). It holds three build plates with all parts placed and the settings below. Every plate is printed in a single color, so no multi-color printer is needed.

| Plate | Parts | Filament I used |
| :--- | :--- | :--- |
| Color 1 | `Front.stl`, `TV Screen.stl`, 2 × `Knob.stl` | PETG, gold |
| Color 2 | `Back.stl`, `Screen.stl` | PETG, black |
| Cartridges | 6 × `Card.stl` | PLA, grey |

Print as many cartridges as you like: you need one for every TV show, movie or game.

**Material:** I printed Toony in PETG, but PLA works as well.

**Colors:** The case is designed for two colors. The ones I used are in the [shopping list](#parts-to-buy), but you can pick any other filament and colors you like.

**Settings:** Toony.3mf was made in OrcaSlicer for an Elegoo Centauri Carbon. The settings are standard ones and should work on most printers:

| Setting | Value |
| :--- | :--- |
| Nozzle | 0.4 mm |
| Layer height | 0.2 mm |
| Walls | 2 |
| Infill | 15 %, rectilinear |
| Supports | Tree (auto) |
| Build plate | Textured PEI |

If you use a different slicer or printer, import the STL files and use the same settings.

## Printing and Finishing the Parts

[![Printing and finishing the parts](https://img.youtube.com/vi/DvBMMVoIIJY/maxresdefault.jpg)](https://youtu.be/DvBMMVoIIJY)

The video shows a timelapse of the printing and the sanding. Removing the supports and breaking the edges are not shown.

After printing, finish the parts before assembling Toony:

1. **Remove the supports** from all parts.
2. **Break the sharp edges**, for example with a deburring tool or a file.
3. **Sand the Screen and the Front** (`Screen.stl` and `Front.stl`) until a cartridge slides easily into the slot.

If you like, you can also sand the other parts for a smoother finish, or even paint them. I have not done this myself, so I can't give any tips on it.

# Assembling Toony

## Mount Raspberry Pi into Case

### Required Parts

- 1x Back of the case (Back.stl)
- 1x Raspberry Pi 5
- 1x Raspberry Pi 5 cooler (optional)
- 4x Heat Insert M2.5 x 3mm
- 4x Screw M2.5 x 5mm

Press the four M2.5 heat-set inserts into the holes in the bottom of the back part with a soldering iron:

1. Set the soldering iron a little above the printing temperature of your filament. A special tip for heat-set inserts helps, but a normal conical tip works too.
2. Put an insert on a hole, with the narrow end down, and press it in slowly and straight, without force, until it is flush with the surface.
3. Let it cool for a few seconds before you take the iron away completely.

![Pressing in the inserts](Video/Step1.1.webp)

The two inserts next to the back wall are the hard ones: the wall is in the way of the iron. Hold the iron as upright as the wall allows and take your time, so the insert doesn't go in at an angle. 
A long, thin tip makes it easier. If an insert sits crooked, reheat it and straighten it while it is still warm.

Then put in the Raspberry Pi 5, with the cooler already mounted if you use one. 

![Mount the Raspberry Pi 5](Video/Step1.2.webp)

The USB and network ports face the openings in the side wall, the power and HDMI ports the slots in the back wall. Fasten it to the inserts with the four M2.5 × 5 mm screws. Tighten them gently: 
the inserts sit in plastic.

There is little space for a screwdriver at the two screws next to the back wall. If you have trouble reaching them, use a loose screwdriver bit instead and turn it with your fingers.

Before you tighten the screws completely, check that the ports line up with the case. At the side, the network port and the four USB ports must sit centred in their openings, without touching the 
edges, so that plugs go in easily:

![Check aligment of Ethernet and USB Ports at the side](Video/Step1.3.jpeg)

At the back, the USB-C power port and the two Micro-HDMI ports must line up with their holes. The wall is thick there and the fit is tight: push the Raspberry Pi firmly towards the back wall until 
the Micro-HDMI ports go through the holes and sit flush with the outside, as in the picture. Then tighten the screws.

![Check alignment of USB-C and Micro HDMI Ports on the back](Video/Step1.4.jpeg)


## Back site of the Screen

### Required Parts

- 1x Screen (Screen.stl)
- 2x Heat Insert M2.5 x 3mm
- 4x Heat Insert M4 x 4mm
- 1x Yellow LED 3mm
- 1x Push Button (PBS-110)
- 1x PN532 NFC/RFID module V3
- 2x M2.5 x 5mm Screw

Press the two M2.5 heat-set inserts into the two bosses in the middle of the screen part, the same way as in Step 1. They will hold the NFC reader later.

![Heat Inserts, LED and Power switch](Video/Step2.1.webp)

Then press the four M4 heat-set inserts into the four corners. The screws that hold the case together go in there at the end.

Push the LED into its small hole next to the button hole, from the inside. It should hold by itself; if it is loose, fix it with a drop of glue.

Finally, screw the push button into its threaded hole. If the printed thread is too tight or not clean enough, cut it first with an M7 tap, so the button goes in easily and sits firmly.

![RFID Reader and screws](Video/Step2.2.webp)

Now mount the PN532 NFC reader on the two M2.5 inserts in the middle and fasten it with the two M2.5 × 5 mm screws, as in the animation. The red board lies flat on the bosses with the antenna side facing you. Place it with the 4-pin connector (GND, VCC, SDA, SCL) towards the push button, like in the picture.

Set both DIP switches on the module to **off** (HSU mode) before you mount it. Don't tighten the screws too much: the board is thin and the inserts sit in plastic.

## Front of the Screen

### Required Parts

- 1x Screen (Screen.stl)
- 1x Sticker (Inlay.png)
- 1x TV Screen (TV Screen.stl)
- 2x Knob (Knob.stl)
- Glue

First insert the sticker through the cartridge slot on top and slide it all the way down. Only then peel off the backing and press it in place, so it sits straight. Tweezers help to position it.

![Sticker, TV Screen and Knobs](Video/Step3.webp)

Then glue the TV Screen border and the two knobs onto the front of the screen.

> **Note:** the knobs were meant to turn, but the mechanism for that doesn't work yet, so I glued them. If you find a way to make them turn, I'd be happy to add it: open an issue or a pull request.

Before you can screw the screen, the front and the back together, you have to wire the electronics. That comes next.

## Wiring the Electronics

### Required Parts

- The assembled back and screen from Steps 1 and 2 (Raspberry Pi, push button, LED and PN532 NFC reader)
- 1x Resistor 220 Ω (220–330 Ω works too)
- 8x Female jumper wire: 2 for the push button, 2 for the LED and 4 for the NFC reader
- 1x 2-pin 2.54 mm pin header for J2 (or solder the button's wires directly)
- Soldering iron and solder
- Heat-shrink tubing or insulating tape, to cover the resistor and the soldered LED and button legs

> **Safety:** always shut Toony down and unplug the power supply before soldering or connecting wires to the Raspberry Pi. Never connect the LED to 3.3 V without its resistor.

### Power Button

The Raspberry Pi 5 has two unused solder holes labelled **J2** between the USB-C power connector and the battery connector (`BAT`). They are connected to the Pi's own power button, so the external button needs no setup.

1. Solder a 2-pin 2.54 mm header into the J2 holes from the top and check both joints for a solder bridge. You can also solder the button's wires directly into the holes.

![Wiring the Power Button](Video/WiringPowerButton.png)

2. Connect the push button (a normally open, momentary button) to the header. The orientation doesn't matter.
3. Test it:
   - **Short press while running:** Toony shuts down cleanly.
   - **Short press while off:** Toony starts.
   - **Long press (5 seconds):** hard power off.

### Power LED

The LED is connected to the 3.3 V pin, with a 220–330 Ω resistor in series. With **Full power off** set (see [Change the System Settings](#2-change-the-system-settings)), the LED goes out when Toony shuts down.

![Wiring the Power LED](Video/WiringLED.png)

| LED leg | In between | Raspberry Pi pin |
| :--- | :--- | :--- |
| Anode (+, longer leg) | 220–330 Ω resistor | Pin 1 (3.3 V) |
| Cathode (−, shorter leg, flat side) | – | Pin 6 (GND) |

The LED uses pins 1 and 6, so pins 9 and 17 stay free for the NFC reader.

### NFC Reader (PN532)

Set both DIP switches on the PN532 module to **off** (HSU mode, the serial interface) and connect it to **3.3 V**, never 5 V:

![Wiring the RFID Reader](Video/WiringRFID.png)

| PN532 | Raspberry Pi pin | Signal |
| :--- | :--- | :--- |
| GND | Pin 9 | Ground |
| VCC | Pin 17 (3.3 V) | Power |
| SDA / TXD | Pin 10 (GPIO 15, RXD0) | Module sends → Pi receives |
| SCL / RXD | Pin 8 (GPIO 14, TXD0) | Module receives ← Pi sends |

### Control Wiring

> **Warning:** wrong wiring can destroy the Raspberry Pi, the NFC reader or the LED. A wire on 5 V instead of 3.3 V, or a short between power and ground, is enough. Check every wire again before you power Toony on for the first time.

The picture below shows all the wires Toony needs. Compare it with your wiring, wire by wire:

![Control Wiring](Video/Wiring.png)

- **Push button:** two wires to the J2 header.
- **LED:** pin 1 (3.3 V) through the resistor to the longer leg, and pin 6 (GND) to the shorter leg.
- **NFC reader:** VCC to pin 17 (3.3 V), GND to pin 9, TXD to pin 10 and RXD to pin 8. TX and RX are crossed.
- No wire goes to a 5 V pin (pins 2 and 4).

# Installing the Firmware

Installing the firmware takes three steps: put Raspberry Pi OS Lite on the microSD card, change a few settings, and install the Toony package. You need a computer with a microSD card reader and a network that Toony can reach your Jellyfin (and RomM) server from.

## 1. Install Raspberry Pi OS Lite (64-bit)

1. Download and open [Raspberry Pi Imager](https://www.raspberrypi.com/software/) on your computer.
2. Choose:
   - **Device:** Raspberry Pi 5
   - **Operating system:** Raspberry Pi OS (other) → **Raspberry Pi OS Lite (64-bit)**
   - **Storage:** your microSD card
3. When asked, edit the OS customisation settings before writing:
   - Set a **hostname** (for example `toony`), a **username** and a **password**.
   - Enter your **Wi-Fi** name and password and the **Wi-Fi country**, unless you use a network cable.
   - Set your **time zone** and **keyboard layout**.
   - Under **Services**, turn on **SSH**.
4. Write the card, put it into Toony and switch it on. After a minute or two, connect from your computer:
   ```bash
   ssh <username>@toony.local
   ```
5. Bring the system up to date and restart:
   ```bash
   sudo apt update && sudo apt full-upgrade -y
   sudo reboot
   ```

## 2. Change the System Settings

**Power button and power LED.** Toony's power button works without any setup: press it to shut down, press it again to start. By default, the Raspberry Pi keeps the power LED on even after shutting down. To turn it off together with Toony:

```bash
sudo raspi-config
```

Choose **Advanced Options** → **Shutdown Behaviour** → **Full power off**, confirm and restart when asked.

Instead of the menu, you can also change the setting directly with `sudo rpi-eeprom-config --edit`. Add or change these two lines (`WAKE_ON_GPIO=0` is needed for the first one to work; the power button still starts Toony), save and restart:

```ini
POWER_OFF_ON_HALT=1
WAKE_ON_GPIO=0
```

After the restart, `rpi-eeprom-config` must show both lines. If the LED still stays on after shutting down, check this first.

**Wi-Fi.** The Wi-Fi network you entered in Raspberry Pi Imager is already set up. To change it later or add another network, for example when Toony moves to a new home, use one of these:

- **`sudo raspi-config`:** set the Wi-Fi country under **Localisation Options** → **WLAN Country** (Wi-Fi stays off until it is set), then enter the network under **System Options** → **Wireless LAN**.
- **`nmcli`:** check that Wi-Fi is on and list the networks in range, then connect. `--ask` asks for the password, so it doesn't end up in the shell history. Add `hidden yes` for a hidden network.
  ```bash
  nmcli radio wifi                  # must print "enabled", otherwise: sudo nmcli radio wifi on
  nmcli device wifi list
  sudo nmcli --ask device wifi connect "<Wi-Fi name>"
  ```

> **Over SSH:** switching networks ends your SSH session. Add the new network while the old one still works (it is saved even if it is out of range), or use a network cable or a keyboard.

Toony connects at startup to the saved network in range with the highest priority, so several networks can be saved. Wi-Fi power saving can also make videos stutter. To change both, look up the name of the network profile:

```bash
nmcli connection show                                                  # profile names
sudo nmcli connection modify "<profile>" connection.autoconnect-priority 10   # higher wins, default 0
sudo nmcli connection modify "<profile>" 802-11-wireless.powersave 2          # power saving off
sudo nmcli connection up "<profile>"
sudo nmcli connection delete "<profile>"                              # remove a network
```

To check the connection, `nmcli connection show --active` must list the Wi-Fi profile and `ip -4 addr show wlan0` must show an address. Restart once to check that Toony connects by itself. The Wi-Fi passwords are stored in plain text in `/etc/NetworkManager/system-connections/`, readable by root only.

**Serial port, boot screen and everything else.** You don't need to set these up yourself: the Toony package turns on the serial port for the NFC reader and installs the Toony boot screen, the video player and the game emulator.

## 3. Install the Toony Package

1. Open the [Releases](https://github.com/cm0x4D/Toony/releases) page and download the newest `toony_<version>_arm64.deb` file. You can also copy its link and download it straight on Toony:
   ```bash
   wget <link to the .deb file>
   ```
   If you downloaded it on your computer, copy it to Toony:
   ```bash
   scp toony_*_arm64.deb <username>@toony.local:
   ```
2. On Toony, install the package. This also installs everything it needs:
   ```bash
   sudo apt install ./toony_*_arm64.deb
   ```
3. Restart Toony so the serial port and the boot screen are turned on:
   ```bash
   sudo reboot
   ```

Toony doesn't start playing yet: it first needs to know your Jellyfin (and RomM) server. This is explained in the next chapter, [Configuration](#configuration).

To update Toony later, download the newest release and install it the same way. Your settings are kept.

To set Toony up by hand or build the firmware yourself, see [Building and Modifying the Firmware](#building-and-modifying-the-firmware).

If Jellyfin is not in the same network as Toony, see [Reaching Jellyfin Through a VPN (WireGuard)](#reaching-jellyfin-through-a-vpn-wireguard).

## Closing the case

### Required Parts

- 1x Back with the Raspberry Pi (Step 1)
- 1x Front (Front.stl)
- 1x Screen with the NFC reader, push button and LED (Steps 2 and 3)
- 1x microSD card with Raspberry Pi OS and Toony installed
- 4x Screw M4 × 65 mm
- 1x Cartridge, to test the slot

Before you close the case, put the microSD card into the Raspberry Pi. Once the case is closed, the slot is hard to reach.

![Closing the case](Video/Step4.webp)

Put the front onto the back, then place the screen on the front. Make sure no wire gets pinched between the parts.

Before you screw everything together, insert a cartridge to check that it slides into the slot easily and all the way down. If it sticks, take the screen off and sand the slot a little more (see [Printing and Finishing the Parts](#printing-and-finishing-the-parts)).

Finally, close the case with the four M4 × 65 mm screws, which go into the M4 inserts in the corners of the screen. Tighten them evenly and gently: the inserts sit in plastic.

# Configuration

Toony reads its settings from one file. Open it on Toony:

```bash
sudo nano /etc/toony/toony.env
```

Fill in the values described below, save with `Ctrl+O` and `Enter`, close with `Ctrl+X`, and restart Toony:

```bash
sudo systemctl restart toony
```

Jellyfin is required. RomM is optional: without it, Toony plays TV shows and movies only.

## Jellyfin

### Creating a User and an API Token

Toony plays with the watch state of one Jellyfin user. You can use your own user, but a separate user (for example `Toony`) keeps the kids' shows apart from your own "Continue Watching" list.

1. In Jellyfin, open **Dashboard** → **Users** and add a new user. Give it access to the libraries with the TV shows and movies for Toony.
2. Open **Dashboard** → **API Keys**, add a new key (for example with the name `Toony`) and copy it.
3. Enter both in `/etc/toony/toony.env`:
   ```ini
   JELLYFIN_URL=http://<your Jellyfin server>:8096
   JELLYFIN_USER=Toony
   JELLYFIN_TOKEN=<the API key>
   ```
4. Restart Toony. It now waits for a cartridge.

If it doesn't, check that Toony can reach the server (it answers with a short JSON text) and look at Toony's log:

```bash
curl http://<your Jellyfin server>:8096/System/Info/Public
journalctl -u toony -f
```

### Linking a TV Show or Movie to a Cartridge

Insert a cartridge that is not linked to anything yet. The screen turns black and shows "Unknown Tag" with the cartridge's ID as a QR code until you take the cartridge out:

![Toony showing the ID of an unknown cartridge](Screenshots/UnknownTag.png)

Scan the QR code with your phone's camera or a QR code scanner app and copy the ID. Then, in Jellyfin:

1. Open the TV show or the movie and choose **Edit metadata**.
2. Under **Tags**, add a tag made of `rfid:` followed by the ID, for example `rfid:04a1b2c3d4e5f6`.
3. Save.

<!-- TODO: Screenshot of the tag in Jellyfin. -->
![Adding the tag in Jellyfin](Screenshots/JellyfinLink.png)

Add the tag to the TV show itself, not to a season or an episode. Take the cartridge out and insert it again: Toony starts playing.

It works the same way for movies: just add the tag to the movie.

## RomM

### Creating a User and an API Token

Toony loads the games, the in-game saves and its save states with one RomM user.

1. In RomM, create a user for Toony, or use your own.
2. Logged in as that user, create a **Client API Token** (under **Administration** → **Client API Tokens** in RomM 4.9; the place can differ in other versions). It needs to read ROMs and collections, and to read and write saves and states.
3. Enter the server and the token in `/etc/toony/toony.env`:
   ```ini
   ROMM_URL=http://<your RomM server>
   ROMM_TOKEN=rmm_...
   ```
4. Restart Toony. The log (`journalctl -u toony -f`) now shows `games enabled`.

Games are only turned on when both values are set. Leave one of them empty to turn games off.

### Linking a Game to a Cartridge

Insert a cartridge that is not linked to anything yet and copy its ID from the QR code with your phone, as described [for Jellyfin](#linking-a-tv-show-or-movie-to-a-cartridge). Then, in RomM:

1. Create a new **collection** and name it `rfid:` followed by the ID, for example `rfid:04a1b2c3d4e5f6`.
2. Add the game to the collection. The collection must contain exactly one game, a NES or a SNES game.

![Creating the collection in RomM](Screenshots/RommCollection.png)

Take the cartridge out and insert it again: the game starts.

### Gamepads

Connect a USB or Bluetooth gamepad to Toony. Toony comes with RetroArch's collection of gamepad profiles, so most common gamepads work right away. A gamepad that is not in the collection is detected, but its buttons do nothing.

## TV Remote

Toony works with your TV remote over HDMI CEC: **Play**, **Pause**, **Fast forward** and **Rewind** control the video, and Toony turns the TV on and switches to its input when a video starts. The remote does nothing while a game runs.

CEC is usually turned off on the TV and has a different name for every brand, for example *Anynet+* (Samsung), *SimpLink* (LG) or *Bravia Sync* (Sony). Turn it on in the TV's settings.

## Optional Settings

More settings can be added to the `TOONY_ARGS` line in `/etc/toony/toony.env`, for example:

```ini
TOONY_ARGS=-removal-grace=3s -cec-seek=15s
```

| Setting | Default | What it does |
| :--- | :--- | :--- |
| `-removal-grace` | `5s` | How long a cartridge must be out before Toony stops |
| `-cec-seek` | `30s` | How far Fast forward and Rewind on the TV remote jump |
| `-cec` | `/dev/cec0` | The HDMI port for the TV remote: `/dev/cec1` for the second port, empty to turn it off |
| `-serial` | `/dev/ttyAMA0` | The serial port of the NFC reader |
| `-retroarch` | `/usr/bin/retroarch` | The RetroArch program for games |
| `-retroarch-cores` | `/usr/lib/aarch64-linux-gnu/libretro` | The folder of RetroArch's emulators (cores) |
| `-game-dir` | `/tmp/toony-game` | Where a game, its save and its state are kept while it runs; deleted after each game |

`toony -h` lists all settings.

## Protecting the SD Card (Optional)

Once everything works, you can make the SD card read-only. Then pulling the plug can no longer damage it. Toony keeps working, because the watch state is stored in Jellyfin and the game states in RomM.

```bash
sudo raspi-config
```

Choose **Performance Options** → **Overlay File System** (on some versions under **Advanced Options**), answer **Yes** to both questions and restart. Turning it on takes a minute. Without the menu:

```bash
sudo raspi-config nonint enable_overlayfs
sudo raspi-config nonint enable_bootro
sudo reboot
```

To check that it is on:

```bash
findmnt -n -o FSTYPE /                  # "overlay" = read-only
findmnt -n -o OPTIONS /boot/firmware    # starts with "ro" = boot partition read-only
```

All changes made afterwards are lost at the next restart, also changes to the settings, Wi-Fi networks, the VPN and Toony updates. Toony's log only covers the time since the last restart, and the first video after a restart may start a little slower.

To change something, turn the overlay off in the same menu (answer **No** to both questions) and restart. Check that `findmnt -n -o FSTYPE /` no longer shows `overlay`, make the change and turn the overlay on again. Without the menu:

```bash
sudo raspi-config nonint disable_overlayfs
sudo raspi-config nonint disable_bootro
sudo reboot
```

If these commands have no effect on your Raspberry Pi OS version, use the menu.

# Building and Modifying the Firmware

The firmware is written in Go and lives in the [Firmware](Firmware) folder. You build it on your computer and copy it to Toony; nothing needs to be compiled on the Raspberry Pi itself.

## What's Inside

| File or folder | What it does |
| :--- | :--- |
| `main.go` | Starts everything and reads the settings |
| `app.go` | Decides what a cartridge does: video, game or "Unknown Tag" |
| `jellyfin.go` | Finds the TV show or movie for a cartridge and picks the episode |
| `player.go`, `progress.go` | Plays videos in mpv, saves the position, shows the progress bar |
| `romm.go`, `game.go` | Loads games, saves and save states from RomM and runs them in RetroArch |
| `cec.go` | TV remote and switching the TV on over HDMI CEC |
| `screens.go`, `ui/` | The screens ("Insert card", "Remove card", the TV icon, the QR code) and the boot screen |
| `deploy/` | Scripts for the manual installation |
| `packaging/deb/` | The Debian package: services, settings file and setup scripts |
| `Taskfile.yml` | All build and install commands |

## Requirements

On your computer you need:

- [Go](https://go.dev/dl/) 1.27 or newer
- [Task](https://taskfile.dev/installation/), which runs the build commands
- SSH access to Toony

Run `task` in the `Firmware` folder to list all commands.

## Building and Testing

```bash
cd Firmware
task test     # run the tests on your computer
task build    # build the firmware for the Raspberry Pi 5: build/toony
```

## Changing the Screens

The screens are PNG images in [`Firmware/ui`](Firmware/ui):

| Image | Shown |
| :--- | :--- |
| `InsertCard.png` | While no cartridge is inserted |
| `RemoveCard.png` | After a movie has played to the end, until the cartridge is taken out |
| `TVIcon.png` | Small logo in the top right corner while a video plays |
| `SplashScreen.png` | While Toony starts up (boot screen) |

The first three are built into the firmware, so replace the image and build again. Toony scales all images to the screen size of your TV.

## Building Your Own Package

The easiest way to install your own version is to build the same Debian package as on the Releases page:

```bash
cd Firmware
task deb VERSION=0.1.0
```

This creates `build/toony_0.1.0_arm64.deb`. Copy it to Toony and install it as described in [Installing the Toony Package](#3-install-the-toony-package). Your settings are kept.

The package is also built and tested by GitHub Actions on every change to the firmware. Pushing a tag such as `v0.2.0` publishes it as a new release.

## Installing Without the Package

You can also install the firmware by hand, for example to try out changes quickly. Don't mix both ways: the manual installation and the package use different services. If the package is installed, remove it first (`sudo apt purge toony`).

Start with a Raspberry Pi OS Lite as described in [Installing the Firmware](#installing-the-firmware), then do the following steps on Toony.

**1. Turn on the serial port for the NFC reader.** Add this line under `[all]` in `/boot/firmware/config.txt`:

```ini
dtparam=uart0=on
```

Then give your user access to the serial port and restart:

```bash
sudo usermod -aG dialout "$USER"
sudo reboot
```

After the restart, check the serial port:

```bash
ls -l /dev/ttyAMA0     # must exist, owned by root:dialout
pinctrl get 14,15      # GPIO 14 (TXD0) and GPIO 15 (RXD0) must show mode a4
```

**2. Install the video player.** Toony plays videos with [mpv](https://mpv.io), which runs as a service directly on the display and waits for commands from the firmware:

```bash
sudo apt install -y mpv socat
sudo useradd -r -s /usr/sbin/nologin mpv
sudo usermod -aG mpv "$USER"
```

Create the service file `/etc/systemd/system/mpv.service`:

<details>
<summary>mpv.service</summary>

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

# Shader caches of the GPU driver and mpv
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

</details>

Start it and check that it answers:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now mpv.service
printf '%s\n' '{"command": ["get_property", "idle-active"]}' | sudo socat - /run/mpv/mpv.sock
```

The answer must be `{"data":true,"request_id":0,"error":"success"}`.

**3. Install the firmware.** On your computer, in the `Firmware` folder:

```bash
task install -- <username>@toony.local          # the firmware as a service
task install-splash -- <username>@toony.local   # optional: the boot screen
task install-games -- <username>@toony.local    # optional: RetroArch for the games
```

- **`task install`** builds the firmware, copies it to Toony and installs it there (it asks for your password on Toony):
  - `/usr/local/bin/toony`: the firmware, with the screens built in.
  - `/etc/toony/toony.env`: the settings, created on the first installation only and readable by root only. Fill it in as described in [Configuration](#configuration).
  - `/etc/systemd/system/toony.service`: starts the firmware at startup as your user, after `mpv.service`, with the groups `dialout` (NFC reader), `mpv` (video player), `video` (HDMI CEC), `render`, `input` and `audio` (games).

  Run it again to update the firmware: the program and the service are replaced, the settings are kept.
- **`task install-splash`** installs Plymouth if needed, installs or updates the Toony boot screen from `ui/SplashScreen.png`, and changes `/boot/firmware/cmdline.txt` so the boot messages are hidden (with a backup in `cmdline.txt.bak`). Run it again after changing the image; it takes effect at the next restart.
- **`task install-games`** installs RetroArch with the NES and SNES emulators, RetroArch's gamepad profiles and a `sudo` rule that lets Toony stop and start the video player while a game runs.

If the SD card is read-only (see [Protecting the SD Card](#protecting-the-sd-card-optional)), turn that off before installing, or all changes are lost at the next restart.

**Logs.** Toony's log shows every cartridge it reads, including its ID, and all errors:

```bash
journalctl -u toony -f
```

## Debugging with GoLand

You can run and debug the firmware on Toony directly from [GoLand](https://www.jetbrains.com/go/), with breakpoints, while the video player keeps running as a service.

**1. Prepare Toony.** Stop the Toony service, so it does not use the NFC reader at the same time:

```bash
sudo systemctl stop toony
```

Your own user needs the same rights as the service: the serial port, the video player's socket and HDMI CEC. Add it to the groups and log in again:

```bash
sudo usermod -aG dialout,video,toony-mpv "$USER"   # with the package
sudo usermod -aG dialout,video,mpv "$USER"         # with the manual installation
```

The easiest way is to let GoLand build the firmware on Toony itself, so install Go there too. Don't use the outdated `golang-go` package from `apt`; install the official version instead:

```bash
sudo apt remove -y golang-go golang 2>/dev/null || true
GO_VER=$(curl -fsSL 'https://go.dev/VERSION?m=text' | head -n1)
curl -fLO "https://go.dev/dl/${GO_VER}.linux-arm64.tar.gz"
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "${GO_VER}.linux-arm64.tar.gz"
rm -f "${GO_VER}.linux-arm64.tar.gz"
echo 'export PATH="/usr/local/go/bin:$PATH"' | sudo tee /etc/profile.d/go.sh
echo 'export PATH="/usr/local/go/bin:$HOME/go/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
go version          # go1.27 or newer, linux/arm64
```

**2. Connect GoLand to Toony.** Open the `Firmware` folder in GoLand, then:

1. Open **Settings** → **Tools** → **SSH Configurations**, add Toony's address (for example `toony.local`), your username and your password or SSH key, and click **Test Connection**.
2. Open **Run** → **Edit Configurations**, add a **Go Build** configuration and set **Run kind** to **Directory** (the `Firmware` folder).
3. Under **Run on**, choose **Manage targets…**, add an **SSH** target and pick the SSH configuration from step 1. GoLand finds Go on Toony and copies the project there.
4. Select **Build on remote target**.
5. Under **Environment**, add the settings from `/etc/toony/toony.env`: `JELLYFIN_URL`, `JELLYFIN_USER`, `JELLYFIN_TOKEN` and, for games, `ROMM_URL` and `ROMM_TOKEN`.
6. Under **Program arguments**, add the same arguments the service uses:
   - With the package: `-mpv=/run/toony-mpv/mpv.sock -mpv-service=toony-mpv.service -joypad-profiles=/usr/share/toony/joypad-autoconfig`
   - With the manual installation: nothing, `/run/mpv/mpv.sock` is the default.

**3. Debug.** Set your breakpoints and click **Debug**. GoLand builds the firmware on Toony, starts it there and stops at your breakpoints. Insert and remove cartridges as usual; the log appears in GoLand's console.

When you are done, start the service again (or simply restart Toony):

```bash
sudo systemctl start toony
```

Debugging games needs one more step: while a game runs, the firmware stops and starts the video player with `sudo`, without a password. The package only allows this for the `toony` service user (in `/etc/sudoers.d/toony`). To debug games as your own user, add the same rule for your user with `sudo visudo -f /etc/sudoers.d/toony-debug`:

```text
<username> ALL=(root) NOPASSWD: /usr/bin/systemctl stop toony-mpv.service, /usr/bin/systemctl start toony-mpv.service
```

# Troubleshooting

Almost every problem shows up in Toony's log. Start there:

```bash
journalctl -u toony -f          # Toony's log, live
systemctl status toony          # is the service running?
```

### Nothing happens when I insert a cartridge

- **Is Toony running?** `systemctl status toony`. Toony only starts once `JELLYFIN_USER` and `JELLYFIN_TOKEN` are set in `/etc/toony/toony.env` (see [Configuration](#configuration)).
- **Does the NFC reader see the cartridge?** The log shows a line with the ID for every cartridge that is read. If nothing appears:
  - Check that the DIP switches on the PN532 module are set to **HSU** (both switches **off**).
  - Check the wiring: TX of the module goes to RX of the Pi (pin 10) and RX to TX (pin 8), and the module is powered with **3.3 V**, not 5 V.
  - Check that the serial port exists: `ls -l /dev/ttyAMA0`. If not, reinstall the package or add `dtparam=uart0=on` to `/boot/firmware/config.txt` and restart.
  - Check that the NFC sticker sits on the back of the cartridge, facing the reader.
  - For every single read attempt in the log, add `PN532_DEBUG=1` to `/etc/toony/toony.env` and restart Toony.

### The TV stays black

The video player runs as its own service. Check it with `systemctl status toony-mpv` (or `systemctl status mpv` for the manual installation) and restart it with `sudo systemctl restart toony-mpv toony`.

### "permission denied" on the mpv socket (manual installation)

The log shows `connect mpv (/run/mpv/mpv.sock): ... connect: permission denied` when Toony may not talk to the video player. This needs **both** write access for the `mpv` group on the socket (`srw-rw----`) **and** the `mpv` group in the running Toony process. Check the usual causes in this order:

```bash
sudo ls -ld /run/mpv /run/mpv/mpv.sock                       # 1 + 2
getent group mpv                                             # 3
systemctl show toony -p User -p SupplementaryGroups          # 3
sudo cat /proc/$(systemctl show -p MainPID --value toony)/status | grep Groups   # 4 (while it runs)
```

1. **The socket is `srw-------`:** the `ExecStartPost=` line that opens it for the `mpv` group is missing or failed, for example in an older `mpv.service`. Compare `/etc/systemd/system/mpv.service` with the one in [Installing Without the Package](#installing-without-the-package), then:
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl restart mpv.service
   sudo systemctl status mpv.service        # ExecStartPost must show status=0/SUCCESS
   sudo systemctl restart toony.service
   ```
2. **`/run/mpv` is not `drwxrwx--- mpv mpv`:** `RuntimeDirectory=mpv` and `RuntimeDirectoryMode=0770` are missing in `mpv.service`, or it doesn't run as `User=mpv` and `Group=mpv`. Fix the service file and restart both services as in 1.
3. **The `mpv` group is missing, or Toony doesn't get it:** `getent group mpv` must print a line; otherwise create the user and the group as in [Installing Without the Package](#installing-without-the-package). `toony.service` must list `mpv` under `SupplementaryGroups` and show the right `User`. If not, run `task install -- <username>@toony.local` again, which rewrites the service.
4. **Toony was started by hand from an SSH session** (or from GoLand): a group added with `usermod -aG mpv` only applies to new logins. Check with `id -nG` that `mpv` is listed; if not, log out and in again. For a single command you can also use `sg mpv -c '/usr/local/bin/toony ...'`.

To test the socket as Toony's user, with the same groups the service gets (`<user>` is the user Toony runs as):

```bash
sudo systemd-run --pty --uid=<user> -p SupplementaryGroups=mpv \
  sh -c 'printf "%s\n" "{\"command\": [\"get_property\", \"idle-active\"]}" | socat - /run/mpv/mpv.sock'
```

If the answer is `{"data":true,...,"error":"success"}`, the rights are correct and Toony connects after `sudo systemctl restart toony`.

### "Jellyfin error"

Toony can't reach Jellyfin or isn't allowed to. Check `JELLYFIN_URL`, `JELLYFIN_USER` and `JELLYFIN_TOKEN` in `/etc/toony/toony.env`, and test the connection from Toony with `curl <JELLYFIN_URL>/System/Info/Public`.

If the message says that more than one item is tagged, the same `rfid:` tag is on two TV shows or two movies. Remove it from one of them.

### "Unknown Tag" for a linked cartridge

- The tag must be `rfid:` followed by the ID, without spaces, for example `rfid:04a1b2c3d4e5f6`.
- For a TV show, the tag must be on the show itself, not on a season or an episode.
- The Jellyfin user in `JELLYFIN_USER` must have access to the library with the show or movie.
- For a game, the RomM collection must be named exactly like the tag, and games must be turned on (see below).

### "No episodes available"

The TV show has no playable episodes in Jellyfin yet. Let Jellyfin scan the library and try again.

### Videos stutter

Usually the Wi-Fi is too slow. Turn off Wi-Fi power saving (see [Change the System Settings](#2-change-the-system-settings)), move Toony closer to the router, or use a network cable.

### The TV remote doesn't work

- Turn on HDMI CEC in the TV's settings (*Anynet+*, *SimpLink*, *Bravia Sync*, …).
- If the TV is connected to Toony's other HDMI port, set `TOONY_ARGS=-cec=/dev/cec1`.
- Only one program can use CEC at a time: close `cec-client` or `cec-ctl` if they are running.
- The remote does nothing while a game runs.
- To see which keys your TV sends, stop Toony and watch the CEC messages while pressing keys (the tools are in the `v4l-utils` package):
  ```bash
  sudo systemctl stop toony
  cec-ctl -d /dev/cec0 --playback
  cec-ctl -d /dev/cec0 --monitor
  ```

### Games don't start

- Check that the log shows `games enabled` after a restart. If not, `ROMM_URL` or `ROMM_TOKEN` is missing.
- "Game error … not supported": only NES and SNES games are supported.
- The collection must contain exactly one game.
- Switching between video and game takes a few seconds in each direction: Toony downloads the game, stops the video player and starts RetroArch.
- Games always run at 1920 × 1080 and 60 Hz, also on a 4K TV. Many 4K TVs prefer 30 Hz at 4K, where the emulation stalls on the Raspberry Pi.
- If RomM syncs saves across devices, it can refuse Toony's save update (error `409` in the log).

### The gamepad does nothing

Toony uses RetroArch's collection of gamepad profiles. A gamepad that is not in the [collection](https://github.com/libretro/retroarch-joypad-autoconfig) is detected, but its buttons do nothing. Try another gamepad, or add a profile for yours.

### The game doesn't continue where I left it

The game state is only saved when the cartridge is taken out or the game is quit. If Toony loses power while a game runs, the state since the last save is lost. Toony also only loads its own save states, not those from RomM's web player. In-game saves are shared.

### The power LED stays on after shutting down

Set **Advanced Options** → **Shutdown Behaviour** → **Full power off** in `sudo raspi-config` (see [Change the System Settings](#2-change-the-system-settings)).

### The VPN doesn't connect

If `sudo wg show wg0` shows no recent handshake, the public key is wrong on one side, the `Endpoint` is wrong, or the server's UDP port is not forwarded.

### My changes are gone after a restart

The SD card is read-only (see [Protecting the SD Card](#protecting-the-sd-card-optional)). Turn that off, make the change and turn it on again.

# Further Resources

### Hardware

- [Raspberry Pi 5 documentation](https://www.raspberrypi.com/documentation/computers/raspberry-pi.html): GPIO pins, the power button and the power settings
- [Raspberry Pi 5 Active Cooler](https://www.raspberrypi.com/products/active-cooler/)
- [Raspberry Pi 27W USB-C Power Supply](https://www.raspberrypi.com/products/27w-power-supply/)
- [PN532 NFC module manual (Elechouse)](https://www.elechouse.com/elechouse/images/product/PN532%20NFC%20Module/PN532%20NFC%20RFID%20Module%20Manual.pdf): DIP switches, pins and interfaces of the NFC module
- [PN532 chip documents (nfc-tools)](https://nfc-tools.github.io/resources/chips/pn53x): links to NXP's data sheet and user manual of the PN532 chip

### Software

- [Raspberry Pi OS documentation](https://www.raspberrypi.com/documentation/computers/os.html)
- [Jellyfin documentation](https://jellyfin.org/docs/)
- [RomM documentation](https://docs.romm.app/)
- [RetroArch documentation](https://docs.libretro.com/) and its [gamepad profiles](https://github.com/libretro/retroarch-joypad-autoconfig)
- [mpv manual](https://mpv.io/manual/stable/)
- [Linux HDMI CEC interface](https://www.kernel.org/doc/html/latest/userspace-api/media/cec/cec-api.html)

### Libraries and Tools Used by the Firmware

- [go-pn532](https://github.com/ZaparooProject/go-pn532): the PN532 NFC reader
- [jellyfin-go](https://github.com/sj14/jellyfin-go): the Jellyfin API
- [mpvipc](https://github.com/dexterlb/mpvipc): controlling mpv
- [znkr.io/cec](https://pkg.go.dev/znkr.io/cec): HDMI CEC
- [go-qrcode](https://github.com/skip2/go-qrcode): the QR code for unknown cartridges
- [Task](https://taskfile.dev): build commands
- [nFPM](https://nfpm.goreleaser.com): the Debian package

# Reaching Jellyfin Through a VPN (WireGuard)

This is optional.

Use a WireGuard tunnel when Jellyfin is not in the same network as Toony, for example when Toony is at a relative's home and Jellyfin runs at yours. It also lets you reach Toony over SSH from elsewhere. You need a WireGuard server (on your router or a server) that accepts Toony as a peer. The tunnel is set up with NetworkManager, like Wi-Fi, so it comes up by itself at startup.

1. Install the WireGuard tools:
   ```bash
   sudo apt install -y wireguard-tools
   ```
2. Create a key pair on Toony, so the private key never leaves it, and register the **public** key as a new peer on the server. The server gives Toony its tunnel address, for example `10.8.0.5`:
   ```bash
   umask 077
   wg genkey | tee wg-private.key | wg pubkey > wg-public.key
   cat wg-public.key
   ```
   If your server creates complete client configurations instead, copy its file to Toony as `wg0.conf` and continue with step 4.
3. Create `wg0.conf` in your home folder. The file name becomes the name of the connection, so keep `wg0`:
   ```ini
   [Interface]
   PrivateKey = <contents of wg-private.key>
   Address = 10.8.0.5/32
   # Optional: a DNS server reachable through the tunnel, for example to resolve jellyfin.home
   # DNS = 10.8.0.1

   [Peer]
   PublicKey = <public key of the server>
   # PresharedKey = <optional, if the server uses one>
   Endpoint = vpn.example.org:51820
   # Only the tunnel and the remote network go through the VPN.
   # 0.0.0.0/0 would send all traffic through it.
   AllowedIPs = 10.8.0.0/24, 192.168.10.0/24
   # Keeps the tunnel open through routers, so Toony stays reachable
   PersistentKeepalive = 25
   ```
   The remote network in `AllowedIPs` (here `192.168.10.0/24`) must not overlap with Toony's local network. NetworkManager ignores `PreUp`, `PostUp`, `PreDown` and `PostDown` lines.
4. Import the configuration, make it start at startup, bring it up and delete the key files (the connection now holds the key):
   ```bash
   sudo nmcli connection import type wireguard file wg0.conf
   sudo nmcli connection modify wg0 connection.autoconnect yes
   sudo nmcli connection up wg0
   shred -u wg0.conf wg-private.key wg-public.key
   ```
5. In [Configuration](#configuration), set `JELLYFIN_URL` to Jellyfin's address in the remote network, for example `http://192.168.10.20:8096`. If the tunnel is not up yet at startup, Toony retries every few seconds until it reaches Jellyfin.

To check the tunnel:

```bash
nmcli connection show --active      # wg0 is listed
sudo wg show wg0                    # "latest handshake" is recent, the transfer counters grow
ping -c 3 10.8.0.1                  # the server's tunnel address
curl http://192.168.10.20:8096/System/Info/Public
```

Restart once and check that `wg0` comes up by itself. To change the configuration, use `sudo nmcli connection edit wg0`, or delete the connection (`sudo nmcli connection delete wg0`) and import a new `wg0.conf`. The private key is stored in `/etc/NetworkManager/system-connections/`, readable by root only.

If the SD card is read-only (see [Protecting the SD Card](#protecting-the-sd-card-optional)), turn that off first, or the tunnel is lost at the next restart.

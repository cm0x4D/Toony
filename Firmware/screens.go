package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/skip2/go-qrcode"
	"golang.org/x/image/draw"
)

// The full-screen "Insert card" / "Remove card" images and the TV icon shown
// while a video plays are compiled into the executable, so only the binary
// has to be deployed.
//
//go:embed ui/InsertCard.png ui/RemoveCard.png ui/TVIcon.png
var screenFS embed.FS

// Image names; the embedded image is ui/<name>.png.
const (
	screenInsertCard = "InsertCard"
	screenRemoveCard = "RemoveCard"
	imageTVIcon      = "TVIcon"
)

// overlay-add slots (0..63), independent of the osd-overlay IDs used for
// text messages.
const (
	screenOverlayID = 0
	logoOverlayID   = 1
)

// Channel logo ("TV icon") placement while a video plays, relative to the
// screen size: about the size and position broadcasters use, inside the
// title-safe area, slightly transparent.
const (
	logoWidth   = 0.0675 // fraction of the screen width
	logoMarginX = 0.04   // gap to the right edge, fraction of the screen width
	logoMarginY = 0.045  // gap to the top edge, fraction of the screen height
	logoOpacity = 0.75
)

// screenBitmap is an image converted for mpv's overlay-add: raw BGRA with
// premultiplied alpha, scaled for the screen, stored in a file mpv can read,
// and its position on screen.
type screenBitmap struct {
	path       string
	x, y, w, h int
}

// prepareScreens decodes the embedded images, scales them for a
// screenW×screenH display (screens full size and centred, the TV icon in the
// top-right corner) and writes them as raw BGRA files into dir. dir must be readable by the mpv user; the mpv
// runtime directory (/run/mpv, group mpv) is used for that.
func prepareScreens(dir string, screenW, screenH int) (map[string]screenBitmap, error) {
	out := make(map[string]screenBitmap)
	for _, name := range []string{screenInsertCard, screenRemoveCard, imageTVIcon} {
		start := time.Now()
		var bm screenBitmap
		var err error
		if name == imageTVIcon {
			// Top-right corner, logoWidth of the screen width.
			bm, err = prepareBitmap(dir, name, int(float64(screenW)*logoWidth), screenH, logoOpacity)
			bm.x = screenW - int(float64(screenW)*logoMarginX) - bm.w
			bm.y = int(float64(screenH) * logoMarginY)
		} else {
			// Full screen, centred.
			bm, err = prepareBitmap(dir, name, screenW, screenH, 1)
			bm.x, bm.y = (screenW-bm.w)/2, (screenH-bm.h)/2
		}
		if err != nil {
			return nil, fmt.Errorf("image %s: %w", name, err)
		}
		log.Printf("image %s: %dx%d at %d,%d (%s)", name, bm.w, bm.h, bm.x, bm.y, time.Since(start).Round(time.Millisecond))
		out[name] = bm
	}
	return out, nil
}

// prepareBitmap scales the embedded image to fit a boxW×boxH box (keeping the
// aspect ratio), applies opacity and writes it to dir. Position is left to the
// caller.
func prepareBitmap(dir, name string, boxW, boxH int, opacity float64) (screenBitmap, error) {
	data, err := screenFS.ReadFile("ui/" + name + ".png")
	if err != nil {
		return screenBitmap{}, err
	}
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return screenBitmap{}, err
	}

	// Fit into the box, keeping the aspect ratio.
	sb := src.Bounds()
	w, h := boxW, sb.Dy()*boxW/sb.Dx()
	if h > boxH {
		w, h = sb.Dx()*boxH/sb.Dy(), boxH
	}

	// image.RGBA stores premultiplied alpha, as overlay-add requires.
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, sb, draw.Src, nil)

	// RGBA -> BGRA byte order. With premultiplied alpha, opacity scales all
	// four components.
	pix := dst.Pix
	for i := 0; i+3 < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
		if opacity < 1 {
			for c := 0; c < 4; c++ {
				pix[i+c] = uint8(float64(pix[i+c])*opacity + 0.5)
			}
		}
	}

	path := filepath.Join(dir, "toony-"+name+".bgra")
	if err := writeFileAtomic(path, pix, 0o644); err != nil {
		return screenBitmap{}, err
	}
	return screenBitmap{path: path, w: w, h: h}, nil
}

// writeFileAtomic replaces path so mpv never reads a half-written file.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".toony-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// QR code shown for an unknown tag: black modules on a white square (with the
// quiet zone the QR standard requires), centred, qrHeight of the screen height.
const qrHeight = 0.45

// prepareQR renders content as a QR code bitmap centred on a screenW×screenH
// screen and writes it to dir. Modules are whole pixels (nearest neighbour), so
// the code stays sharp and easy to scan.
func prepareQR(dir, content string, screenW, screenH int) (screenBitmap, error) {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return screenBitmap{}, err
	}
	modules := q.Bitmap() // includes the quiet zone
	n := len(modules)
	scale := int(float64(screenH)*qrHeight) / n
	if scale < 1 {
		scale = 1
	}
	side := n * scale

	pix := make([]byte, side*side*4) // BGRA, opaque: premultiplied = plain
	for y := 0; y < side; y++ {
		row := modules[y/scale]
		for x := 0; x < side; x++ {
			v := byte(0xff)
			if row[x/scale] {
				v = 0
			}
			i := (y*side + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, 0xff
		}
	}

	path := filepath.Join(dir, "toony-UnknownTag.bgra")
	if err := writeFileAtomic(path, pix, 0o644); err != nil {
		return screenBitmap{}, err
	}
	return screenBitmap{path: path, x: (screenW - side) / 2, y: (screenH - side) / 2, w: side, h: side}, nil
}

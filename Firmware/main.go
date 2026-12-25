package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	pn532 "github.com/ZaparooProject/go-pn532"
	"github.com/ZaparooProject/go-pn532/polling"
	"github.com/ZaparooProject/go-pn532/transport/uart"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err) // non-zero exit so systemd restarts the service
	}
}

func run() error {
	serialDev := flag.String("serial", "/dev/ttyAMA0", "PN532 HSU serial device")
	mpvSock := flag.String("mpv", "/run/mpv/mpv.sock", "mpv IPC Unix socket")
	removalGrace := flag.Duration("removal-grace", 5*time.Second, "how long a tag must be gone before playback stops")
	cecDev := flag.String("cec", "/dev/cec0", "HDMI CEC adapter for TV remote control (empty disables)")
	cecSeek := flag.Duration("cec-seek", 30*time.Second, "seek step for the remote's fast-forward and rewind keys")
	jfURL := flag.String("jellyfin-url", os.Getenv("JELLYFIN_URL"), "Jellyfin server URL (env JELLYFIN_URL)")
	jfUser := flag.String("jellyfin-user", os.Getenv("JELLYFIN_USER"), "Jellyfin user name or ID whose watch state is used (env JELLYFIN_USER)")
	rommURL := flag.String("romm-url", os.Getenv("ROMM_URL"), "experimental: RomM server URL for games (env ROMM_URL; empty disables games)")
	retroarch := flag.String("retroarch", "/usr/bin/retroarch", "experimental: RetroArch binary for games")
	coreDir := flag.String("retroarch-cores", defaultCoreDir, "experimental: directory of the RetroArch cores")
	gameDir := flag.String("game-dir", "/tmp/toony-game", "experimental: where a game's ROM, save and state are kept while it runs")
	flag.StringVar(&mpvService, "mpv-service", mpvService, "experimental: systemd unit of mpv, stopped (with sudo) while a game runs")
	flag.StringVar(&joypadAutoconfigDir, "joypad-profiles", joypadAutoconfigDir, "experimental: directory of RetroArch's gamepad profiles")
	flag.Parse()

	// The token is only read from the environment so it does not show up in `ps`.
	jfToken := os.Getenv("JELLYFIN_TOKEN")
	if *jfURL == "" || *jfUser == "" || jfToken == "" {
		return errors.New("JELLYFIN_URL, JELLYFIN_USER and JELLYFIN_TOKEN must be set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	initCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	lib, err := NewLibrary(initCtx, *jfURL, jfToken, *jfUser)
	cancel()
	if err != nil {
		return fmt.Errorf("connect jellyfin (%s): %v", *jfURL, err)
	}

	// Experimental: games from RomM in RetroArch, only with both the URL and
	// the token; otherwise the firmware runs without games. The token is only
	// read from the environment, like the Jellyfin token.
	var romm *RomM
	var games *GameRunner
	rommToken := os.Getenv("ROMM_TOKEN")
	switch {
	case *rommURL != "" && rommToken != "":
		romm = NewRomM(*rommURL, rommToken)
		games = NewGameRunner(romm, *retroarch, *coreDir, *gameDir)
		log.Printf("games enabled (RomM %s, RetroArch)", *rommURL)
	case *rommURL != "":
		log.Printf("games disabled: ROMM_URL is set but ROMM_TOKEN is not")
	case rommToken != "":
		log.Printf("games disabled: ROMM_TOKEN is set but ROMM_URL is not")
	default:
		log.Printf("games disabled (no ROMM_URL and ROMM_TOKEN)")
	}

	app, err := NewApp(ctx, *mpvSock, lib, jfToken, *removalGrace, romm, games)
	if err != nil {
		return err
	}
	defer app.Shutdown()

	transport, err := uart.New(*serialDev)
	if err != nil {
		return fmt.Errorf("open UART (%s): %v", *serialDev, err)
	}
	device, err := pn532.New(transport)
	if err != nil {
		_ = transport.Close()
		return fmt.Errorf("create PN532 device: %v", err)
	}
	defer func() { _ = device.Close() }()

	if err := device.Init(ctx); err != nil {
		return fmt.Errorf("init PN532: %v", err)
	}
	if fw, err := device.GetFirmwareVersion(ctx); err == nil {
		log.Printf("PN532 ready: %+v", fw)
	}

	app.currentPlayer().ShowIdle()

	if *cecDev != "" {
		// CEC is optional: not every TV supports it.
		if stopCEC, err := RunCEC(*cecDev, app, *cecSeek); err != nil {
			log.Printf("cec disabled (%s): %v", *cecDev, err)
		} else {
			defer stopCEC()
		}
	}

	session := polling.NewSession(device, polling.DefaultConfig())
	defer func() { _ = session.Close() }()

	session.SetOnCardDetected(func(cbCtx context.Context, tag *pn532.DetectedTag) error {
		uid := strings.ToLower(tag.UID)
		log.Printf("tag detected: UID=%s type=%s", uid, tag.Type)
		app.TagDetected(uid) // returns at once; lookups run in the background
		return nil
	})
	session.SetOnCardRemoved(func() {
		log.Println("tag removed")
		app.TagRemoved()
	})

	sessionDone := make(chan error, 1)
	go func() { sessionDone <- session.Start(ctx) }()

	var runErr error
	select {
	case err := <-sessionDone:
		if err != nil && ctx.Err() == nil {
			runErr = fmt.Errorf("polling session exited: %w", err)
		}
	case err := <-app.Fatal(): // mpv went away: exit so systemd restarts us
		return err
	case <-ctx.Done():
	}
	stop()
	// The deferred app.Shutdown stores a running game's state and lets the
	// player save the resume point before exit.
	return runErr
}

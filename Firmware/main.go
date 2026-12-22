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

	player, err := NewPlayer(*mpvSock, lib, jfToken, *removalGrace)
	if err != nil {
		return fmt.Errorf("connect mpv (%s): %v", *mpvSock, err)
	}
	defer func() { _ = player.Close() }()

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

	player.ShowIdle()

	if *cecDev != "" {
		// CEC is optional: not every TV supports it.
		if stopCEC, err := RunCEC(*cecDev, player, *cecSeek); err != nil {
			log.Printf("cec disabled (%s): %v", *cecDev, err)
		} else {
			defer stopCEC()
		}
	}

	// Player event loop; if mpv goes away, shut down so systemd can restart us.
	playerDone := make(chan error, 1)
	go func() { playerDone <- player.Run(ctx) }()

	session := polling.NewSession(device, polling.DefaultConfig())
	defer func() { _ = session.Close() }()

	session.SetOnCardDetected(func(cbCtx context.Context, tag *pn532.DetectedTag) error {
		uid := strings.ToLower(tag.UID)
		log.Printf("tag detected: UID=%s type=%s", uid, tag.Type)
		go player.PlayTag(ctx, uid) // don't block NFC polling on network I/O
		return nil
	})
	session.SetOnCardRemoved(func() {
		log.Println("tag removed")
		player.TagRemoved()
	})

	sessionDone := make(chan error, 1)
	go func() { sessionDone <- session.Start(ctx) }()

	var runErr error
	select {
	case err := <-sessionDone:
		if err != nil && ctx.Err() == nil {
			runErr = fmt.Errorf("polling session exited: %w", err)
		}
	case err := <-playerDone:
		return err
	case <-ctx.Done():
	}
	stop()
	<-playerDone // lets the player save the resume point before exit
	return runErr
}

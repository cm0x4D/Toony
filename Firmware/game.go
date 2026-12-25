package main

// Experimental RomM games in RetroArch.
//
// A game is prepared in workDir (/tmp/toony-game): the ROM, the newest
// in-game save as <rom>.srm and Toony's last save state as <rom>.state.auto.
// RetroArch runs full screen on the display (KMS, no desktop) with its own
// config that loads that state automatically, writes the state and the save
// back when it quits, and accepts the QUIT network command. When the card is
// removed, Toony sends QUIT, waits for RetroArch to exit and uploads the
// state and the save to RomM.

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	stateFileName   = "toony-resume.state" // Toony's save state in RomM, updated in place
	retroarchPort   = 55355                // RetroArch network commands (localhost)
	quitWaitDefault = 10 * time.Second     // time RetroArch gets to save and exit after QUIT
	defaultCoreDir  = "/usr/lib/aarch64-linux-gnu/libretro"
)

// Set by flags (-mpv-service, -joypad-profiles); the defaults fit the
// manual setup and install-games.sh, the Debian package passes its own.
var (
	// mpvService is the systemd unit of mpv, stopped while a game runs.
	mpvService = "mpv.service"
	// joypadAutoconfigDir holds RetroArch's gamepad profiles (per input
	// driver, e.g. udev/).
	joypadAutoconfigDir = "/usr/share/libretro/autoconfig"
)

// quitWait is how long RetroArch gets to save and exit after QUIT (and after
// each signal); a variable for tests.
var quitWait = quitWaitDefault

// GameRunner runs one RomM game at a time in RetroArch.
type GameRunner struct {
	romm      *RomM
	retroarch string // RetroArch binary
	coreDir   string // directory of the *_libretro.so cores
	workDir   string // per-game files; removed after each game

	mu  sync.Mutex
	cur *gameRun
}

// gameRun is a prepared or running game.
type gameRun struct {
	game     *Game
	rom      string // path of the ROM in workDir
	srm      string // in-game save RetroArch reads and writes
	state    string // save state RetroArch loads at start and writes at exit
	saveData []byte // save as downloaded (unchanged saves are not uploaded)
	saveID   int    // RomM save to update; 0: add a new one
	stateID  int    // Toony's RomM state to update; 0: add a new one

	cmd  *exec.Cmd
	done chan struct{} // closed when RetroArch has exited
}

func NewGameRunner(romm *RomM, retroarch, coreDir, workDir string) *GameRunner {
	return &GameRunner{romm: romm, retroarch: retroarch, coreDir: coreDir, workDir: workDir}
}

// Prepare downloads the ROM, the newest save and Toony's last state of g
// into workDir and writes RetroArch's config. mpv still shows the screen.
func (r *GameRunner) Prepare(ctx context.Context, g *Game) error {
	core := filepath.Join(r.coreDir, g.Core+"_libretro.so")
	if _, err := os.Stat(core); err != nil {
		return fmt.Errorf("RetroArch core %s missing (run task install-games)", core)
	}
	if err := os.RemoveAll(r.workDir); err != nil {
		return err
	}
	if err := os.MkdirAll(r.workDir, 0o700); err != nil {
		return err
	}
	rom, err := r.romm.Download(ctx, g, r.workDir)
	if err != nil {
		return err
	}
	// RetroArch names saves after the content file without its extension.
	base := strings.TrimSuffix(filepath.Base(rom), filepath.Ext(rom))
	run := &gameRun{
		game:  g,
		rom:   rom,
		srm:   filepath.Join(r.workDir, base+".srm"),
		state: filepath.Join(r.workDir, base+".state.auto"),
		done:  make(chan struct{}),
	}

	// In-game saves are plain battery RAM, so any core's save works.
	if a, data, err := r.romm.LatestAsset(ctx, assetSave, g.RomID, nil); err != nil {
		log.Printf("game: %v", err)
	} else if a != nil {
		if err := os.WriteFile(run.srm, data, 0o600); err != nil {
			return err
		}
		run.saveData, run.saveID = data, a.ID
		log.Printf("game: save %q (%d bytes)", a.FileName, len(data))
	}
	// A save state only fits the core that wrote it: Toony's own.
	if a, data, err := r.romm.LatestAsset(ctx, assetState, g.RomID, func(a rommAsset) bool {
		return a.FileName == stateFileName && a.Emulator == g.Emulator()
	}); err != nil {
		log.Printf("game: %v", err)
	} else if a != nil {
		if err := os.WriteFile(run.state, data, 0o600); err != nil {
			return err
		}
		run.stateID = a.ID
		log.Printf("game: resume state (%d bytes)", len(data))
	}

	if err := os.WriteFile(filepath.Join(r.workDir, "retroarch.cfg"), []byte(retroarchConfig(r.workDir, r.coreDir)), 0o600); err != nil {
		return err
	}
	run.cmd = exec.Command(r.retroarch, "--config", filepath.Join(r.workDir, "retroarch.cfg"), "-L", core, rom)
	run.cmd.Dir = r.workDir

	r.mu.Lock()
	r.cur = run
	r.mu.Unlock()
	return nil
}

// retroarchConfig is a complete RetroArch config for one game: full screen
// on the display without a desktop, gamepads via udev, the save and state
// files in dir, the state loaded at start and written at exit, and the QUIT
// network command (without "press again to quit") on localhost.
//
// libretro_directory must be the cores' directory: RetroArch only matches
// a loaded core to its info file (which says it supports save states) for
// cores there. Without it, it refuses to save states ("core does not
// support save states") although the core can.
func retroarchConfig(dir, coreDir string) string {
	q := func(s string) string { return `"` + s + `"` }
	lines := [][2]string{
		{"video_driver", q("gl")},
		{"video_context_driver", q("kms")},
		{"video_fullscreen", q("true")},
		// 1080p60, not the TV's preferred mode: on a 4K TV that is often
		// 3840x2160 at 30 Hz, where emulation with vsync stalls on the Pi 5
		// (no frames, so no sound either). NES and SNES gain nothing from 4K.
		{"video_fullscreen_x", q("1920")},
		{"video_fullscreen_y", q("1080")},
		{"video_refresh_rate", q("60")},
		{"video_vsync", q("true")},
		{"video_font_enable", q("false")}, // no on-screen notifications
		{"audio_driver", q("alsa")},
		{"input_driver", q("udev")},
		{"input_joypad_driver", q("udev")},
		{"menu_driver", q("rgui")},
		{"config_save_on_exit", q("false")},
		{"quit_press_twice", q("false")},
		{"pause_nonactive", q("false")},
		{"network_cmd_enable", q("true")},
		{"network_cmd_port", q(fmt.Sprint(retroarchPort))},
		{"savefile_directory", q(dir)},
		{"savestate_directory", q(dir)},
		{"system_directory", q(dir)},
		{"sort_savefiles_enable", q("false")},
		{"sort_savestates_enable", q("false")},
		{"sort_savefiles_by_content_enable", q("false")},
		{"sort_savestates_by_content_enable", q("false")},
		{"savestate_auto_load", q("true")},
		{"savestate_auto_save", q("true")},
		{"history_list_enable", q("false")},
		{"libretro_directory", q(coreDir)},
		{"libretro_info_path", q("/usr/share/libretro/info")},
		// Gamepad button layouts (installed by install-games.sh); without
		// one a pad is detected but has no buttons assigned.
		{"input_autodetect_enable", q("true")},
		{"joypad_autoconfig_dir", q(joypadAutoconfigDir)},
		{"assets_directory", q("/usr/share/libretro/assets")},
	}
	var b strings.Builder
	for _, l := range lines {
		fmt.Fprintf(&b, "%s = %s\n", l[0], l[1])
	}
	return b.String()
}

// Launch starts RetroArch for the prepared game. mpv must be stopped: only
// one program can drive the display. The returned channel is closed when
// RetroArch exits (also on its own, e.g. a crash).
func (r *GameRunner) Launch() (<-chan struct{}, error) {
	r.mu.Lock()
	run := r.cur
	r.mu.Unlock()
	if run == nil {
		return nil, errors.New("no game prepared")
	}
	out, err := run.cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	run.cmd.Stdout = run.cmd.Stderr // both into the log pipe
	if err := run.cmd.Start(); err != nil {
		return nil, fmt.Errorf("start RetroArch: %w", err)
	}
	log.Printf("game: RetroArch started (pid %d, core %s)", run.cmd.Process.Pid, run.game.Core)
	go logLines("retroarch", out)
	go func() {
		err := run.cmd.Wait()
		log.Printf("game: RetroArch exited: %v", exitText(err))
		close(run.done)
	}()
	return run.done, nil
}

// Stop makes RetroArch save and quit (killing it if it does not), uploads
// the state and the save to RomM and removes the game's files.
func (r *GameRunner) Stop(ctx context.Context) {
	r.mu.Lock()
	run := r.cur
	r.cur = nil
	r.mu.Unlock()
	if run == nil {
		return
	}
	defer os.RemoveAll(r.workDir)
	if run.cmd.Process != nil {
		r.quit(run)
		r.upload(ctx, run)
	}
}

// quit sends QUIT over RetroArch's network command interface, which saves
// the state and the in-game save as it exits, and falls back to signals.
func (r *GameRunner) quit(run *gameRun) {
	select {
	case <-run.done:
		return // exited already
	default:
	}
	if err := sendRetroArch("QUIT"); err != nil {
		log.Printf("game: %v", err)
	}
	for _, sig := range []os.Signal{nil, syscall.SIGTERM, os.Kill} {
		if sig != nil {
			log.Printf("game: RetroArch did not quit, sending %v", sig)
			_ = run.cmd.Process.Signal(sig)
		}
		select {
		case <-run.done:
			return
		case <-time.After(quitWait):
		}
	}
}

// upload stores the state and a changed save in RomM.
func (r *GameRunner) upload(ctx context.Context, run *gameRun) {
	if data, err := os.ReadFile(run.state); err == nil && len(data) > 0 {
		if _, err := r.romm.UploadAsset(ctx, assetState, run.stateID, run.game, stateFileName, data); err != nil {
			log.Printf("game: %v", err)
		} else {
			log.Printf("game: resume state stored (%d bytes)", len(data))
		}
	} else {
		log.Printf("game: no save state written")
	}
	if data, err := os.ReadFile(run.srm); err == nil && len(data) > 0 && !bytes.Equal(data, run.saveData) {
		if _, err := r.romm.UploadAsset(ctx, assetSave, run.saveID, run.game, filepath.Base(run.srm), data); err != nil {
			log.Printf("game: %v", err)
		} else {
			log.Printf("game: save stored (%d bytes)", len(data))
		}
	}
}

// sendRetroArch sends a network command to RetroArch on localhost.
func sendRetroArch(cmd string) error {
	conn, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", retroarchPort))
	if err != nil {
		return fmt.Errorf("RetroArch command %s: %w", cmd, err)
	}
	defer conn.Close()
	_, err = conn.Write([]byte(cmd))
	return err
}

// logLines copies a program's output into the log, line by line.
func logLines(prefix string, r io.Reader) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			log.Printf("%s: %s", prefix, line)
		}
	}
}

func exitText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}

// systemctl runs "sudo -n systemctl <verb> <unit>"; the sudoers rule from
// deploy/install-games.sh allows starting and stopping mpv.service without
// a password.
func systemctl(verb, unit string) error {
	out, err := exec.Command("sudo", "-n", "systemctl", verb, unit).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s %s: %v: %s", verb, unit, err, strings.TrimSpace(string(out)))
	}
	return nil
}

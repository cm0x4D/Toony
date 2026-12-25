package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeRomM serves the RomM endpoints Toony uses and records uploads.
type fakeRomM struct {
	mu      sync.Mutex
	uploads []string // "METHOD path field:filename=content"
}

func (f *fakeRomM) handler(t *testing.T) http.Handler {
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer rmm_test" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET /api/collections", auth(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":1,"name":"Favourites","rom_ids":[1,2]},{"id":2,"name":"RFID:04AABB","rom_ids":[7]},{"id":3,"name":"rfid:0bad","rom_ids":[8]}]`)
	}))
	mux.HandleFunc("GET /api/roms/7", auth(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":7,"name":"Super Game","fs_name":"Super Game (E).sfc","platform_slug":"snes","files":[{"id":70,"file_name":"Super Game (E).sfc"}]}`)
	}))
	mux.HandleFunc("GET /api/roms/8", auth(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":8,"name":"Racer","fs_name":"Racer.n64","platform_slug":"n64","files":[{"id":80,"file_name":"Racer.n64"}]}`)
	}))
	mux.HandleFunc("GET /api/roms/7/content/{name}", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("name") != "Super Game (E).sfc" || r.URL.Query().Get("purpose") != "play" {
			t.Errorf("content request %s", r.URL)
		}
		fmt.Fprint(w, "ROMDATA")
	}))
	mux.HandleFunc("GET /api/saves", auth(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":3,"file_name":"old.srm","updated_at":"2026-01-01T00:00:00Z"},{"id":5,"file_name":"Super Game (E).srm","emulator":"snes9x","updated_at":"2026-06-01T00:00:00Z"}]`)
	}))
	mux.HandleFunc("GET /api/saves/5/content", auth(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "SAVE1") }))
	mux.HandleFunc("GET /api/states", auth(func(w http.ResponseWriter, r *http.Request) {
		// The newest state is from RomM's web player (other core): skipped.
		fmt.Fprint(w, `[{"id":11,"file_name":"web.state","emulator":"snes9x","updated_at":"2026-07-01T00:00:00Z"},{"id":12,"file_name":"toony-resume.state","emulator":"retroarch-snes9x","updated_at":"2026-06-01T00:00:00Z"}]`)
	}))
	mux.HandleFunc("GET /api/states/12/content", auth(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "STATE1") }))
	upload := func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("upload: %v", err)
		}
		for field, files := range r.MultipartForm.File {
			fh, _ := files[0].Open()
			data, _ := io.ReadAll(fh)
			f.mu.Lock()
			f.uploads = append(f.uploads, fmt.Sprintf("%s %s %s:%s=%s", r.Method, r.URL.Path, field, files[0].Filename, data))
			f.mu.Unlock()
		}
		fmt.Fprint(w, `{"id":9,"file_name":"x"}`)
	}
	mux.HandleFunc("PUT /api/saves/5", auth(upload))
	mux.HandleFunc("PUT /api/states/12", auth(upload))
	return mux
}

// fakeRetroArch is a script standing in for RetroArch: it checks its
// arguments, and when asked to quit (SIGTERM; the QUIT network command has
// no listener here) writes a new state and save like RetroArch does.
const fakeRetroArch = `#!/bin/sh
dir=$(dirname "$2")
[ "$1" = --config ] && [ "$3" = -L ] || { echo "bad args: $*" >&2; exit 2; }
echo "started with $(cat "$dir/Super Game (E).state.auto") $(cat "$dir/Super Game (E).srm")"
trap 'printf STATE2 > "$dir/Super Game (E).state.auto"; printf SAVE2 > "$dir/Super Game (E).srm"; exit 0' TERM
while :; do sleep 0.05; done
`

func TestGameRunner(t *testing.T) {
	fake := &fakeRomM{}
	rs := httptest.NewServer(fake.handler(t))
	defer rs.Close()
	romm := NewRomM(rs.URL, "rmm_test")
	ctx := context.Background()

	if _, err := romm.GameForTag(ctx, "ffff"); err != ErrNoGame {
		t.Fatalf("unknown tag: err = %v, want ErrNoGame", err)
	}
	if _, err := romm.GameForTag(ctx, "0bad"); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("n64 game: err = %v, want not supported", err)
	}
	g, err := romm.GameForTag(ctx, "04aabb")
	if err != nil {
		t.Fatal(err)
	}
	if g.RomID != 7 || g.Core != "snes9x" || g.fileName != "Super Game (E).sfc" {
		t.Fatalf("game = %+v", g)
	}

	tmp := t.TempDir()
	bin := filepath.Join(tmp, "retroarch")
	if err := os.WriteFile(bin, []byte(fakeRetroArch), 0o755); err != nil {
		t.Fatal(err)
	}
	coreDir := filepath.Join(tmp, "cores")
	os.Mkdir(coreDir, 0o755)
	os.WriteFile(filepath.Join(coreDir, "snes9x_libretro.so"), nil, 0o644)
	work := filepath.Join(tmp, "game")

	old := quitWait
	quitWait = 200 * time.Millisecond
	defer func() { quitWait = old }()

	r := NewGameRunner(romm, bin, coreDir, work)
	if err := r.Prepare(ctx, g); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"Super Game (E).sfc":        "ROMDATA",
		"Super Game (E).srm":        "SAVE1",
		"Super Game (E).state.auto": "STATE1",
	} {
		if data, _ := os.ReadFile(filepath.Join(work, name)); string(data) != want {
			t.Errorf("%s = %q, want %q", name, data, want)
		}
	}
	cfg, _ := os.ReadFile(filepath.Join(work, "retroarch.cfg"))
	for _, want := range []string{`video_context_driver = "kms"`, `savestate_auto_load = "true"`, `savestate_auto_save = "true"`,
		`quit_press_twice = "false"`, `network_cmd_enable = "true"`, `savestate_directory = "` + work + `"`,
		`libretro_directory = "` + coreDir + `"`, `video_fullscreen_x = "1920"`, `video_fullscreen_y = "1080"`,
		`joypad_autoconfig_dir = "/usr/share/libretro/autoconfig"`} {
		if !strings.Contains(string(cfg), want) {
			t.Errorf("config lacks %s", want)
		}
	}

	done, err := r.Launch()
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond) // let the script install its trap
	select {
	case <-done:
		t.Fatal("RetroArch exited early")
	default:
	}
	r.Stop(ctx)

	want := []string{
		"PUT /api/states/12 stateFile:toony-resume.state=STATE2",
		"PUT /api/saves/5 saveFile:Super Game (E).srm=SAVE2",
	}
	fake.mu.Lock()
	got := strings.Join(fake.uploads, "\n")
	fake.mu.Unlock()
	if got != strings.Join(want, "\n") {
		t.Errorf("uploads:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
	if _, err := os.Stat(work); !os.IsNotExist(err) {
		t.Errorf("work dir not removed: %v", err)
	}
}

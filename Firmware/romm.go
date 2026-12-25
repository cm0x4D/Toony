package main

// Experimental: games from a RomM library (https://github.com/rommapp/romm).
// A card plays a game when a RomM collection named "rfid:<uid>" contains it.
// The game runs in RetroArch (game.go); saves and save states are loaded
// from and stored back to RomM.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// RomM is a minimal client for the RomM REST API, authenticated with an API
// token ("rmm_…", created in RomM under the user's profile).
type RomM struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewRomM(baseURL, token string) *RomM {
	return &RomM{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// Game is a ROM resolved for playing.
type Game struct {
	RomID    int
	Name     string
	Platform string // RomM platform slug, e.g. "snes"
	Core     string // RetroArch core, e.g. "snes9x" (snes9x_libretro.so)

	contentName string // file name in RomM's content URL
	fileName    string // local file name; a zip for ROMs of several files
}

// Emulator is the name Toony's saves and states carry in RomM, so a state
// is only loaded into the core that wrote it.
func (g *Game) Emulator() string { return "retroarch-" + g.Core }

// retroarchCores maps RomM platform slugs to the RetroArch core used for
// them (installed by deploy/install-games.sh). Platforms not listed cannot
// be played.
var retroarchCores = map[string]string{
	"nes": "nestopia", "famicom": "nestopia", "new-style-nes": "nestopia",
	"snes": "snes9x", "sfam": "snes9x",
	"super-nintendo-original-european-version": "snes9x",
	"super-famicom-shvc-001":                   "snes9x",
	"super-famicom-jr-model-shvc-101":          "snes9x",
	"new-style-super-nes-model-sns-101":        "snes9x",
}

type rommCollection struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	RomIDs []int  `json:"rom_ids"`
}

type rommRom struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	FsName       string `json:"fs_name"`
	PlatformSlug string `json:"platform_slug"`
	Files        []struct {
		ID       int    `json:"id"`
		FileName string `json:"file_name"`
	} `json:"files"`
}

// rommAsset is a save or a save state.
type rommAsset struct {
	ID        int       `json:"id"`
	FileName  string    `json:"file_name"`
	Emulator  string    `json:"emulator"`
	UpdatedAt time.Time `json:"updated_at"`
}

var ErrNoGame = errors.New("no RomM collection for this token")

// GameForTag returns the game in the RomM collection named "rfid:<uid>"
// (the collection must contain exactly one ROM), or ErrNoGame.
func (r *RomM) GameForTag(ctx context.Context, uid string) (*Game, error) {
	var cols []rommCollection
	if err := r.getJSON(ctx, "/api/collections", &cols); err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}
	want := TagPrefix + strings.ToLower(uid)
	for _, c := range cols {
		if !strings.EqualFold(strings.TrimSpace(c.Name), want) {
			continue
		}
		if len(c.RomIDs) != 1 {
			return nil, fmt.Errorf("RomM collection %q must contain exactly one game, has %d", c.Name, len(c.RomIDs))
		}
		return r.game(ctx, c.RomIDs[0])
	}
	return nil, ErrNoGame
}

func (r *RomM) game(ctx context.Context, romID int) (*Game, error) {
	var rom rommRom
	if err := r.getJSON(ctx, fmt.Sprintf("/api/roms/%d", romID), &rom); err != nil {
		return nil, fmt.Errorf("rom %d: %w", romID, err)
	}
	core, ok := retroarchCores[strings.ToLower(rom.PlatformSlug)]
	if !ok {
		return nil, fmt.Errorf("%s: platform %q is not supported (NES and SNES only)", rom.Name, rom.PlatformSlug)
	}
	// Like RomM's player: a ROM of one file is fetched by its file name, a
	// ROM of several files by its folder name, which RomM sends as a zip
	// (RetroArch opens zips).
	g := &Game{RomID: rom.ID, Name: rom.Name, Platform: rom.PlatformSlug, Core: core}
	if len(rom.Files) == 1 {
		g.contentName, g.fileName = rom.Files[0].FileName, rom.Files[0].FileName
	} else {
		g.contentName, g.fileName = rom.FsName, rom.FsName+".zip"
	}
	// Only the base name: a file name from the server must not leave dir.
	g.fileName = filepath.Base(path.Clean("/" + g.fileName))
	return g, nil
}

// Download stores the ROM in dir and returns its path.
func (r *RomM) Download(ctx context.Context, g *Game, dir string) (string, error) {
	q := url.Values{"purpose": {"play"}}
	resp, err := r.do(ctx, http.MethodGet,
		fmt.Sprintf("/api/roms/%d/content/%s?%s", g.RomID, url.PathEscape(g.contentName), q.Encode()), "", nil, 0)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", g.Name, err)
	}
	defer resp.Body.Close()
	dst := filepath.Join(dir, g.fileName)
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return "", fmt.Errorf("download %s: %w", g.Name, err)
	}
	return dst, f.Close()
}

// Asset kinds: in-game saves (battery RAM) and save states.
const (
	assetSave  = "saves"
	assetState = "states"
)

// LatestAsset returns the most recently updated save or state of a ROM that
// keep accepts, with its content, or nil if there is none.
func (r *RomM) LatestAsset(ctx context.Context, kind string, romID int, keep func(rommAsset) bool) (*rommAsset, []byte, error) {
	var list []rommAsset
	if err := r.getJSON(ctx, fmt.Sprintf("/api/%s?rom_id=%d", kind, romID), &list); err != nil {
		return nil, nil, fmt.Errorf("list %s: %w", kind, err)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].UpdatedAt.After(list[j].UpdatedAt) })
	for _, a := range list {
		if keep != nil && !keep(a) {
			continue
		}
		resp, err := r.do(ctx, http.MethodGet, fmt.Sprintf("/api/%s/%d/content", kind, a.ID), "", nil, 0)
		if err != nil {
			return nil, nil, fmt.Errorf("download %s %d: %w", kind, a.ID, err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, nil, err
		}
		return &a, data, nil
	}
	return nil, nil, nil
}

// UploadAsset stores a save or state in RomM: it replaces asset id if it is
// not 0, otherwise it adds a new one named fileName. It returns the asset ID.
func (r *RomM) UploadAsset(ctx context.Context, kind string, id int, g *Game, fileName string, data []byte) (int, error) {
	field := "saveFile"
	if kind == assetState {
		field = "stateFile"
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile(field, fileName)
	if err != nil {
		return 0, err
	}
	if _, err := fw.Write(data); err != nil {
		return 0, err
	}
	if err := mw.Close(); err != nil {
		return 0, err
	}

	method, p := http.MethodPut, fmt.Sprintf("/api/%s/%d", kind, id)
	if id == 0 {
		q := url.Values{"rom_id": {strconv.Itoa(g.RomID)}, "emulator": {g.Emulator()}}
		method, p = http.MethodPost, fmt.Sprintf("/api/%s?%s", kind, q.Encode())
	}
	resp, err := r.do(ctx, method, p, mw.FormDataContentType(), &body, r.http.Timeout)
	if err != nil {
		return 0, fmt.Errorf("upload %s: %w", kind, err)
	}
	defer resp.Body.Close()
	var a rommAsset
	if err := json.NewDecoder(resp.Body).Decode(&a); err != nil {
		return 0, fmt.Errorf("upload %s: %w", kind, err)
	}
	return a.ID, nil
}

func (r *RomM) getJSON(ctx context.Context, p string, v any) error {
	resp, err := r.do(ctx, http.MethodGet, p, "", nil, r.http.Timeout)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(v)
}

// do sends an authenticated request; a non-2xx status is an error. timeout
// 0 means no client timeout (downloads, limited by ctx only).
func (r *RomM) do(ctx context.Context, method, p, contentType string, body io.Reader, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, r.baseURL+p, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+r.token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	client := r.http
	if timeout == 0 {
		client = &http.Client{}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		return nil, fmt.Errorf("%s %s: %s: %s", method, p, resp.Status, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

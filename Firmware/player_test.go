package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	jellyfin "github.com/sj14/jellyfin-go/api"
)

// fakeMPV is a minimal mpv JSON IPC server that records loadfile calls and
// emits start-file / file-loaded / end-file events like mpv does.
type fakeMPV struct {
	t       *testing.T
	ln      net.Listener
	mu      sync.Mutex
	conn    net.Conn
	nextID  int
	curID   int
	loads   []string
	loadsCh chan string
}

func newFakeMPV(t *testing.T) (*fakeMPV, string) {
	dir, err := os.MkdirTemp("/tmp", "mpv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeMPV{t: t, ln: ln, loadsCh: make(chan string, 100)}
	go f.serve()
	return f, sock
}

func (f *fakeMPV) send(v any) {
	b, _ := json.Marshal(v)
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _ = f.conn.Write(append(b, '\n'))
}

func (f *fakeMPV) serve() {
	c, err := f.ln.Accept()
	if err != nil {
		return
	}
	f.mu.Lock()
	f.conn = c
	f.mu.Unlock()
	sc := bufio.NewScanner(c)
	for sc.Scan() {
		var req struct {
			Command []any `json:"command"`
			ID      int64 `json:"request_id"`
		}
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			continue
		}
		var data any
		switch req.Command[0] {
		case "get_property":
			switch req.Command[1] {
			case "osd-width":
				data = 1920.0
			case "osd-height":
				data = 1080.0
			case "time-pos":
				data = 42.0
			case "pause":
				data = false
			}
		case "overlay-add":
			path := req.Command[4].(string)
			if _, err := os.Stat(path); err != nil {
				f.t.Errorf("overlay file missing: %v", err)
			}
			f.loadsCh <- "overlay " + path
		case "overlay-remove":
			f.loadsCh <- "overlay-remove"
		case "osd-overlay":
			if len(req.Command) > 3 {
				f.loadsCh <- fmt.Sprint("osd ", req.Command[3])
			}
		case "stop":
			f.mu.Lock()
			prev := f.curID
			f.curID = 0
			f.mu.Unlock()
			f.send(map[string]any{"error": "success", "request_id": req.ID})
			if prev != 0 {
				f.send(map[string]any{"event": "end-file", "reason": "stop", "playlist_entry_id": prev})
			}
			continue
		case "loadfile":
			path := req.Command[1].(string)
			f.mu.Lock()
			prev := f.curID
			f.nextID++
			id := f.nextID
			f.curID = id
			f.loads = append(f.loads, path)
			f.mu.Unlock()
			f.loadsCh <- path
			data = map[string]any{"playlist_entry_id": id}
			f.send(map[string]any{"error": "success", "request_id": req.ID, "data": data})
			go func() {
				if prev != 0 {
					f.send(map[string]any{"event": "end-file", "reason": "stop", "playlist_entry_id": prev})
				}
				f.send(map[string]any{"event": "start-file", "playlist_entry_id": id})
				f.send(map[string]any{"event": "file-loaded"})
			}()
			continue
		}
		f.send(map[string]any{"error": "success", "request_id": req.ID, "data": data})
	}
}

// eof makes the current file end as if played to its end.
func (f *fakeMPV) eof() {
	f.mu.Lock()
	id := f.curID
	f.curID = 0
	f.mu.Unlock()
	f.send(map[string]any{"event": "end-file", "reason": "eof", "playlist_entry_id": id})
}

func (f *fakeMPV) waitLoad(t *testing.T, contains string) {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case p := <-f.loadsCh:
			t.Logf("mpv loadfile %s", p)
			if strings.Contains(p, contains) {
				return
			}
		case <-timeout:
			t.Fatalf("timed out waiting for loadfile containing %q", contains)
		}
	}
}

func newTestPlayer(t *testing.T) (*Player, *fakeMPV, context.Context) {
	return newTestPlayerWith(t, nil)
}

// newTestPlayerWith uses jellyfin, if not nil, for the fake Jellyfin server.
func newTestPlayerWith(t *testing.T, jellyfinHandler http.HandlerFunc) (*Player, *fakeMPV, context.Context) {
	handler := jellyfinHandler
	if handler == nil {
		handler = defaultJellyfin
	}
	js := httptest.NewServer(handler)
	t.Cleanup(js.Close)

	lib := &Library{
		api: jellyfin.NewAPIClient(&jellyfin.Configuration{
			Servers: jellyfin.ServerConfigurations{{URL: js.URL}},
		}),
		baseURL: js.URL,
		userID:  "u",
	}

	mpv, sock := newFakeMPV(t)
	p, err := NewPlayer(sock, lib, "tok", 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go p.Run(ctx)

	p.ShowIdle()
	mpv.waitLoad(t, "InsertCard")
	return p, mpv, ctx
}

// defaultJellyfin knows one tagged movie, m1.
func defaultJellyfin(w http.ResponseWriter, r *http.Request) {
	{
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/Items" && strings.Contains(r.URL.RawQuery, "Movie"):
			fmt.Fprint(w, `{"Items":[{"Id":"m1","Name":"Movie","Type":"Movie"}],"TotalRecordCount":1}`)
		case r.URL.Path == "/Items":
			fmt.Fprint(w, `{"Items":[],"TotalRecordCount":0}`)
		case strings.HasPrefix(r.URL.Path, "/UserPlayedItems/"):
			fmt.Fprint(w, `{"Key":"k","ItemId":"m1","Played":true}`)
		default:
			fmt.Fprint(w, `{}`)
		}
	}
}

func playMovieToEnd(t *testing.T, p *Player, mpv *fakeMPV, ctx context.Context) {
	p.PlayTag(ctx, "aa")
	mpv.waitLoad(t, "/Videos/m1/")
	mpv.eof()
}

// Tests of the screen flow around a movie ending and the card being removed,
// against a fake mpv IPC server and a fake Jellyfin server.

func TestRemoveAfterMovie(t *testing.T) {
	p, mpv, ctx := newTestPlayer(t)
	playMovieToEnd(t, p, mpv, ctx)
	mpv.waitLoad(t, "RemoveCard")
	p.TagRemoved()
	mpv.waitLoad(t, "InsertCard")
}

func TestDropoutDuringRemoveCardThenRemove(t *testing.T) {
	p, mpv, ctx := newTestPlayer(t)
	playMovieToEnd(t, p, mpv, ctx)
	mpv.waitLoad(t, "RemoveCard")
	p.TagRemoved() // dropout
	p.PlayTag(ctx, "aa")
	time.Sleep(100 * time.Millisecond)
	p.TagRemoved() // real removal
	mpv.waitLoad(t, "InsertCard")
}

func TestRemoveDuringMovieEnd(t *testing.T) {
	p, mpv, ctx := newTestPlayer(t)
	p.PlayTag(ctx, "aa")
	mpv.waitLoad(t, "/Videos/m1/")
	p.TagRemoved()
	mpv.eof()
	mpv.waitLoad(t, "InsertCard")
}

func TestLateDuplicateDetectionDuringRemoveCard(t *testing.T) {
	// main.go runs PlayTag in a goroutine, so a detection can arrive late.
	p, mpv, ctx := newTestPlayer(t)
	playMovieToEnd(t, p, mpv, ctx)
	mpv.waitLoad(t, "RemoveCard")
	p.TagRemoved()
	time.Sleep(10 * time.Millisecond)
	go p.PlayTag(ctx, "aa") // late duplicate detection
	time.Sleep(200 * time.Millisecond)
	p.TagRemoved()
	mpv.waitLoad(t, "InsertCard")
}

func TestFormatClock(t *testing.T) {
	for _, c := range []struct {
		sec   float64
		hours bool
		want  string
	}{
		{0, false, "0:00"},
		{59.9, false, "0:59"},
		{754, false, "12:34"},
		{3599, false, "59:59"},
		{754, true, "0:12:34"},
		{3725, true, "1:02:05"},
		{-3, false, "0:00"},
	} {
		if got := formatClock(c.sec, c.hours); got != c.want {
			t.Errorf("formatClock(%v, %v) = %q, want %q", c.sec, c.hours, got, c.want)
		}
	}
}

func TestProgressTitle(t *testing.T) {
	ep := jellyfin.BaseItemDto{}
	ep.SetType(jellyfin.BASEITEMKIND_EPISODE)
	ep.SetSeriesName("Die Maus")
	ep.SetParentIndexNumber(2)
	ep.SetIndexNumber(7)
	ep.SetName("Der Elefant")
	if got, want := progressTitle(&ep), "Die Maus · Season 2 · Episode 7 · Der Elefant"; got != want {
		t.Errorf("episode: got %q, want %q", got, want)
	}
	mv := jellyfin.BaseItemDto{}
	mv.SetType(jellyfin.BASEITEMKIND_MOVIE)
	mv.SetName("Ronja Räubertochter")
	mv.SetProductionYear(1984)
	if got, want := progressTitle(&mv), "Ronja Räubertochter"; got != want {
		t.Errorf("movie: got %q, want %q", got, want)
	}
}

// Episodes as Jellyfin sends them: series without season folders have no
// season number (null or missing); their captions leave out the
// (meaningless) numbers. Specials (season 0) keep theirs.
func TestEpisodesWithoutSeason(t *testing.T) {
	for _, c := range []struct {
		json                string
		title, label, numOK string
	}{
		{`{"Type":"Episode","SeriesName":"Maulwurf","ParentIndexNumber":null,"IndexNumber":14172619,"Name":"Die Quelle"}`,
			"Maulwurf · Die Quelle", "Maulwurf – Die Quelle", "no"},
		{`{"Type":"Episode","SeriesName":"Maulwurf","Name":"Die Kohle"}`,
			"Maulwurf · Die Kohle", "Maulwurf – Die Kohle", "no"},
		{`{"Type":"Episode","SeriesName":"Die Maus","ParentIndexNumber":0,"IndexNumber":1,"Name":"Weihnachten"}`,
			"Die Maus · Season 0 · Episode 1 · Weihnachten", "Die Maus – S00E01 Weihnachten", "yes"},
		{`{"Type":"Episode","SeriesName":"Die Maus","ParentIndexNumber":2,"IndexNumber":7,"Name":"Der Elefant"}`,
			"Die Maus · Season 2 · Episode 7 · Der Elefant", "Die Maus – S02E07 Der Elefant", "yes"},
	} {
		var ep jellyfin.BaseItemDto
		if err := json.Unmarshal([]byte(c.json), &ep); err != nil {
			t.Fatal(err)
		}
		_, _, ok := seasonEpisode(&ep)
		if got := map[bool]string{true: "yes", false: "no"}[ok]; got != c.numOK {
			t.Errorf("%s: season number ok = %s, want %s", c.json, got, c.numOK)
		}
		if got := progressTitle(&ep); got != c.title {
			t.Errorf("%s: progressTitle = %q, want %q", c.json, got, c.title)
		}
		if got := ItemLabel(&ep); got != c.label {
			t.Errorf("%s: ItemLabel = %q, want %q", c.json, got, c.label)
		}
	}
}

// A tagged series without any episode shows "No episodes available" with the
// series name. The "Insert card" image must go first: mpv draws images above
// OSD text, so the message would be invisible behind it.
func TestSeriesWithoutEpisodes(t *testing.T) {
	p, mpv, ctx := newTestPlayerWith(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/Items" && strings.Contains(r.URL.RawQuery, "Series"):
			fmt.Fprint(w, `{"Items":[{"Id":"s1","Name":"Empty Show","Type":"Series"}],"TotalRecordCount":1}`)
		case r.URL.Path == "/Shows/s1/Episodes":
			fmt.Fprint(w, `{"Items":[],"TotalRecordCount":0}`)
		default:
			fmt.Fprint(w, `{"Items":[],"TotalRecordCount":0}`)
		}
	})
	go p.PlayTag(ctx, "bb")

	removed := false
	timeout := time.After(3 * time.Second)
	for {
		select {
		case ev := <-mpv.loadsCh:
			t.Logf("mpv %s", ev)
			switch {
			case ev == "overlay-remove":
				removed = true
			case strings.HasPrefix(ev, "osd ") && strings.Contains(ev, "No episodes available"):
				if !strings.Contains(ev, "Empty Show") {
					t.Errorf("message lacks the series name: %s", ev)
				}
				if !removed {
					t.Error("message shown while the Insert card image still covers it")
				}
				return
			case strings.HasPrefix(ev, "/Videos/"):
				t.Fatalf("played something: %s", ev)
			}
		case <-timeout:
			t.Fatal("no \"No episodes available\" message")
		}
	}
}

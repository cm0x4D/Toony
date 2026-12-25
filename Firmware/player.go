package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dexterlb/mpvipc"
	jellyfin "github.com/sj14/jellyfin-go/api"
)

const (
	overlayID        = 1
	infoOverlayID    = 2                // season/episode caption at the bottom
	infoDuration     = 5 * time.Second  // how long the caption stays on screen
	positionInterval = 5 * time.Second  // how often time-pos is sampled
	saveInterval     = 30 * time.Second // how often the resume point is pushed to Jellyfin
	apiTimeout       = 10 * time.Second
)

// nowPlaying is the episode or movie handed to mpv. mpv events are matched to it by
// playlist entry ID, so events of the file it replaced (another episode or
// the idle image) are ignored. started flips on its start-file event.
type nowPlaying struct {
	tagUID    string
	item      *jellyfin.BaseItemDto // episode or movie
	resumeSec float64
	entryID   int64 // mpv playlist_entry_id; -1 if this mpv does not report it
	started   bool
	position  float64
	lastSaved time.Time
}

// Player plays Jellyfin episodes and movies in mpv over JSON IPC and writes the watch
// state back to Jellyfin.
type Player struct {
	mpv *mpvipc.Connection
	lib *Library

	playMu sync.Mutex // serialises PlayTag and Stop
	mu     sync.Mutex // guards the fields below
	cur    *nowPlaying

	// pendingUID is the tag whose series is being looked up; cancelPlay aborts
	// that lookup, so a tag removed meanwhile never starts playing.
	pendingUID string
	cancelPlay context.CancelFunc

	// tagUID is the tag on the reader; it is cleared once a removal has
	// outlasted removalGrace. A finished episode is followed by the next one
	// only while its tag is still there.
	tagUID string

	// finishedUID is the tag whose movie has played to its end. While it stays
	// on the reader the "Remove card" screen is shown and re-detections of it
	// (read dropouts) do not restart the movie.
	finishedUID string

	// The PN532 reports a tag as removed after a single missed poll, so a tag
	// lying on the reader can briefly "disappear". A removal only stops
	// playback once it has lasted removalGrace; removalGen invalidates a
	// pending stop when a tag is detected again.
	removalGrace time.Duration
	removalGen   uint64

	lastStarted int64 // playlist_entry_id of the last start-file event

	onPlay func() // called (in a goroutine) whenever a video starts loading

	screens map[string]screenBitmap // prepared InsertCard / RemoveCard / TVIcon overlays; nil = text

	infoTimer *time.Timer // hides the season/episode caption; guarded by mu

	progress progressState // progress bar while paused or after a seek; guarded by mu

	// unknownUID is the unknown tag whose QR code is on screen; re-detections
	// of it (read dropouts) do not look it up again.
	unknownUID string

	// onUnknownTag is asked before the "Unknown Tag" screen is shown; it
	// returns true if it took over the tag (a RomM game).
	onUnknownTag func(ctx context.Context, uid string) (bool, error)

	screenDir        string // where bitmaps for mpv are written (/run/mpv)
	screenW, screenH int    // mpv output size in pixels
}

func NewPlayer(sock string, lib *Library, token string, removalGrace time.Duration) (*Player, error) {
	conn := mpvipc.NewConnection(sock)
	if err := conn.Open(); err != nil {
		return nil, err
	}
	// Authenticate stream requests via a header instead of ?api_key= in the URL.
	if err := conn.Set("http-header-fields", []string{"X-Emby-Token: " + token}); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("set http-header-fields: %w", err)
	}
	p := &Player{mpv: conn, lib: lib, removalGrace: removalGrace}

	// The screen bitmaps go next to the IPC socket (/run/mpv): the mpv user
	// can read files there, and the firmware user can write there through
	// the mpv group.
	w, h := p.screenSize()
	p.screenDir, p.screenW, p.screenH = filepath.Dir(sock), w, h
	screens, err := prepareScreens(p.screenDir, w, h)
	if err != nil {
		log.Printf("screen images unavailable, showing text instead: %v", err)
	} else {
		p.screens = screens
	}
	return p, nil
}

// Run processes mpv events and tracks the playback position until ctx is
// cancelled or the mpv connection drops. Jellyfin requests are kept off this
// loop so a slow server cannot stall event processing.
func (p *Player) Run(ctx context.Context) error {
	events, stop := p.mpv.NewEventListener()
	defer close(stop)

	closed := make(chan struct{})
	go func() { p.mpv.WaitUntilClosed(); close(closed) }()

	// mpv runs with --no-terminal, so its errors (e.g. a file it cannot
	// open) appear nowhere else. Forward warnings and errors to our log.
	if _, err := p.mpv.Call("request_log_messages", "warn"); err != nil {
		log.Printf("mpv request_log_messages: %v", err)
	}

	tick := time.NewTicker(positionInterval)
	defer tick.Stop()
	progressTick := time.NewTicker(progressRefresh)
	defer progressTick.Stop()

	for {
		select {
		case <-ctx.Done():
			p.saveCurrent()
			return nil
		case <-closed:
			return errors.New("mpv IPC connection closed")
		case ev := <-events:
			p.handleEvent(ev)
		case <-tick.C:
			p.samplePosition()
		case <-progressTick.C:
			p.refreshProgress()
		}
	}
}

// PlayTag looks up the series or movie bound to uid and plays the next
// episode of the series, or the movie.
func (p *Player) PlayTag(ctx context.Context, uid string) {
	ctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	p.mu.Lock()
	p.removalGen++ // cancel a pending stop from a short read dropout
	p.tagUID = uid
	if (p.cur != nil && p.cur.tagUID == uid) || p.pendingUID == uid {
		p.mu.Unlock()
		log.Printf("tag %s: already playing, ignoring", uid)
		return
	}
	if p.finishedUID == uid {
		p.mu.Unlock()
		log.Printf("tag %s: movie finished, waiting for the card to be removed", uid)
		return
	}
	if p.unknownUID == uid {
		p.mu.Unlock()
		log.Printf("tag %s: unknown, QR code already shown", uid)
		return
	}
	p.finishedUID = ""
	p.unknownUID = ""
	release := p.claimLocked(uid, cancel)
	p.mu.Unlock()
	defer release()

	p.playMu.Lock()
	defer p.playMu.Unlock()
	if ctx.Err() != nil {
		return // tag already removed again
	}

	p.ShowMessage("Searching…", uid)

	tagged, err := p.lib.ItemForTag(ctx, uid)
	if ctx.Err() != nil {
		return // tag removed during lookup; stop shows the idle screen
	}
	if err != nil {
		log.Printf("tag %s: %v", uid, err)
		if errors.Is(err, ErrNotTagged) {
			p.handleUnknownTag(ctx, uid)
		} else {
			p.ShowMessage("Jellyfin error", err.Error())
		}
		return
	}
	if IsMovie(tagged) {
		p.load(uid, tagged)
		return
	}

	series := tagged
	ep, err := p.lib.NextEpisode(ctx, series.GetId())
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		log.Printf("tag %s (%s): %v", uid, series.GetName(), err)
		p.showEpisodeError(series.GetName(), err)
		return
	}
	p.load(uid, ep)
}

// showEpisodeError shows why no episode of a series can be played: a plain
// "No episodes available" when the series has none, else the error.
func (p *Player) showEpisodeError(seriesName string, err error) {
	if errors.Is(err, ErrNoEpisodes) {
		p.ShowMessage("No episodes available", seriesName)
		return
	}
	p.ShowMessage(seriesName, err.Error())
}

// autoAdvance runs when an episode or movie played to its end: it marks it
// watched and, if its tag is still on the reader, plays the following episode
// (the first one again after the last), or for a movie shows "Remove card".
func (p *Player) autoAdvance(finished *nowPlaying) {
	ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
	defer cancel()

	// Must complete before picking the next episode on a later scan.
	if err := p.lib.MarkPlayed(ctx, finished.item.GetId()); err != nil {
		log.Printf("jellyfin mark played: %v", err)
	}

	uid := finished.tagUID
	p.mu.Lock()
	if p.tagUID != uid || p.cur != nil || p.pendingUID != "" {
		// Tag gone, or another tag has taken over meanwhile.
		idle := p.cur == nil && p.pendingUID == ""
		p.mu.Unlock()
		if idle {
			p.ShowIdle()
		}
		return
	}
	if IsMovie(finished.item) {
		p.finishedUID = uid
		p.mu.Unlock()
		p.playMu.Lock()
		defer p.playMu.Unlock()
		p.mu.Lock()
		// The card may have been removed (stop clears finishedUID) or another
		// tag inserted meanwhile.
		show := p.finishedUID == uid && p.cur == nil && p.pendingUID == ""
		p.mu.Unlock()
		if show {
			p.showScreen(screenRemoveCard, "Remove card")
		}
		return
	}
	release := p.claimLocked(uid, cancel)
	p.mu.Unlock()
	defer release()

	p.playMu.Lock()
	defer p.playMu.Unlock()
	if ctx.Err() != nil {
		return
	}

	ep, err := p.lib.EpisodeAfter(ctx, finished.item.GetSeriesId(), finished.item.GetId())
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		log.Printf("tag %s: next episode: %v", uid, err)
		p.showEpisodeError(finished.item.GetSeriesName(), err)
		return
	}
	p.load(uid, ep)
}

// claimLocked marks uid as being looked up, so duplicate detections are
// ignored and stop can cancel the lookup. Call with mu held; call the returned
// func (without mu) when the lookup is over.
func (p *Player) claimLocked(uid string, cancel context.CancelFunc) (release func()) {
	if p.cancelPlay != nil {
		p.cancelPlay()
	}
	p.cancelPlay = cancel
	p.pendingUID = uid
	return func() {
		p.mu.Lock()
		if p.pendingUID == uid {
			p.pendingUID = ""
		}
		p.mu.Unlock()
	}
}

// load hands ep to mpv, replacing whatever plays. Call with playMu held.
func (p *Player) load(uid string, ep *jellyfin.BaseItemDto) {
	np := &nowPlaying{tagUID: uid, item: ep, resumeSec: ResumeSeconds(ep)}
	log.Printf("tag %s: playing %s (resume at %.0fs)", uid, ItemLabel(ep), np.resumeSec)
	p.ShowMessage(ItemLabel(ep), "")

	// Persist the resume point of whatever is being replaced, then swap.
	p.saveCurrent()

	// Hold mu until the entry ID is known, so the event loop cannot look at
	// events of the new file before it can match them. (Replies are read by
	// mpvipc's reader goroutine, which never takes mu.)
	// mpv's pause state survives loadfile; start the new file playing.
	if err := p.mpv.Set("pause", false); err != nil {
		log.Printf("mpv unpause: %v", err)
	}
	p.resetProgress()

	p.mu.Lock()
	p.cur = np
	res, err := p.mpv.Call("loadfile", p.lib.StreamURL(ep.GetId()), "replace")
	np.entryID = -1
	if m, ok := res.(map[string]interface{}); ok {
		if id, ok := m["playlist_entry_id"].(float64); ok {
			np.entryID = int64(id)
		}
	}
	if err != nil && p.cur == np {
		p.cur = nil
	}
	p.mu.Unlock()

	if err != nil {
		log.Printf("mpv loadfile: %v", err)
		p.ShowMessage("Playback error", err.Error())
		return
	}
	p.mu.Lock()
	onPlay := p.onPlay
	p.mu.Unlock()
	if onPlay != nil {
		go onPlay() // e.g. wake the TV over CEC; must not delay playback
	}
}

// SetUnknownTagHandler registers f, which is asked first when a tag has no
// Jellyfin item (see Player.onUnknownTag).
func (p *Player) SetUnknownTagHandler(f func(ctx context.Context, uid string) (bool, error)) {
	p.mu.Lock()
	p.onUnknownTag = f
	p.mu.Unlock()
}

// handleUnknownTag offers a tag without Jellyfin item to onUnknownTag, and
// shows the "Unknown Tag" screen if it does not take it. Call with playMu
// held.
func (p *Player) handleUnknownTag(ctx context.Context, uid string) {
	p.mu.Lock()
	f := p.onUnknownTag
	p.mu.Unlock()
	if f != nil {
		handled, err := f(ctx, uid)
		if ctx.Err() != nil {
			return // tag removed during the lookup
		}
		if err != nil {
			log.Printf("tag %s: %v", uid, err)
			p.ShowMessage("RomM error", err.Error())
			return
		}
		if handled {
			return
		}
	}
	p.showUnknownTag(uid)
}

// SetOnPlay registers f to be called whenever a video starts loading.
func (p *Player) SetOnPlay(f func()) {
	p.mu.Lock()
	p.onPlay = f
	p.mu.Unlock()
}

// eventEntryID returns the playlist_entry_id of a start-file/end-file event.
func eventEntryID(ev *mpvipc.Event) int64 {
	if id, ok := ev.ExtraData["playlist_entry_id"].(float64); ok {
		return int64(id)
	}
	return -1
}

// ownsEvent reports whether an event of playlist entry id belongs to np.
// Without entry IDs (old mpv) any event is attributed to np.
func (np *nowPlaying) ownsEvent(id int64) bool {
	return np.entryID < 0 || np.entryID == id
}

// playing reports whether an episode or movie is on screen (not the idle or
// "Remove card" image).
func (p *Player) playing() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cur != nil && p.cur.started
}

// SetPaused pauses or resumes the current episode or movie. Nothing is shown
// on screen; the paused frame stays visible.
func (p *Player) SetPaused(paused bool) {
	if !p.playing() {
		return
	}
	if err := p.mpv.Set("pause", paused); err != nil {
		log.Printf("mpv pause: %v", err)
		return
	}
	p.mu.Lock()
	p.progress.paused = paused
	p.mu.Unlock()
	p.refreshProgress()
}

// TogglePause switches between paused and playing.
func (p *Player) TogglePause() {
	v, err := p.mpv.Get("pause")
	if err != nil {
		log.Printf("mpv pause: %v", err)
		return
	}
	paused, _ := v.(bool)
	p.SetPaused(!paused)
}

// Seek jumps by sec seconds (negative = backwards) in the current episode or
// movie.
func (p *Player) Seek(sec float64) {
	if !p.playing() {
		return
	}
	if _, err := p.mpv.Call("seek", sec, "relative"); err != nil {
		log.Printf("mpv seek: %v", err)
		return
	}
	p.mu.Lock()
	p.progress.seekUntil = time.Now().Add(progressAfterSeek)
	p.mu.Unlock()
	p.refreshProgress()
}

// TagRemoved stops playback once the tag has been gone for removalGrace,
// unless a tag is detected again before that.
func (p *Player) TagRemoved() {
	p.mu.Lock()
	p.removalGen++
	gen := p.removalGen
	p.mu.Unlock()
	log.Printf("tag removed; stopping in %s unless it returns", p.removalGrace)

	time.AfterFunc(p.removalGrace, func() { p.stop(gen) })
}

// Stop runs when the tag has left the reader: it aborts a pending lookup,
// saves the resume point, stops mpv and shows the idle screen. It returns only
// after the resume point is stored, so putting the tag back resumes correctly.
// gen is the removal it belongs to; if a tag was detected since, it does nothing.
func (p *Player) stop(gen uint64) {
	p.mu.Lock()
	if gen != p.removalGen {
		p.mu.Unlock()
		log.Printf("tag returned within %s, not stopping", p.removalGrace)
		return
	}
	if p.cancelPlay != nil {
		p.cancelPlay()
		p.cancelPlay = nil
	}
	p.pendingUID = ""
	p.tagUID = ""
	p.finishedUID = ""
	p.unknownUID = ""
	p.mu.Unlock()

	p.playMu.Lock() // wait for a cancelled PlayTag to bail out
	defer p.playMu.Unlock()

	p.mu.Lock()
	if gen != p.removalGen { // a tag came back while we waited
		p.mu.Unlock()
		log.Printf("tag returned while stopping, not stopping")
		return
	}
	np := p.detachCurrentLocked()
	p.mu.Unlock()

	p.recordPosition(np)
	p.showIdleLocked() // replaces the episode in mpv
	if np != nil && np.started {
		p.savePosition(np)
	}
}

// detachCurrentLocked forgets the episode or movie that plays (so the
// end-file event caused by replacing it is ignored) and returns it, or nil.
// Call with mu held, then recordPosition without it; save its resume point
// after replacing it in mpv.
func (p *Player) detachCurrentLocked() *nowPlaying {
	np := p.cur
	p.cur = nil
	return np
}

// recordPosition stores mpv's current position in np (nil: no-op).
func (p *Player) recordPosition(np *nowPlaying) {
	if np == nil {
		return
	}
	if v, err := p.mpv.Get("time-pos"); err == nil {
		if pos, ok := v.(float64); ok {
			p.mu.Lock()
			np.position = pos
			p.mu.Unlock()
		}
	}
	log.Printf("stopping %s at %.0fs", ItemLabel(np.item), np.position)
}

// showUnknownTag replaces whatever plays with a blank screen showing uid as a
// QR code in the centre and "Unknown Tag" above it, until the tag is removed.
// Call with playMu held.
func (p *Player) showUnknownTag(uid string) {
	// Another tag's video may still play if it was swapped within removalGrace.
	p.mu.Lock()
	p.unknownUID = uid
	np := p.detachCurrentLocked()
	p.mu.Unlock()
	p.recordPosition(np)
	defer func() {
		if np != nil && np.started {
			p.savePosition(np)
		}
	}()

	p.ClearOverlay()
	p.hideLogo()
	p.hideEpisodeInfo()
	p.resetProgress()
	if _, err := p.mpv.Call("stop"); err != nil {
		log.Printf("mpv stop: %v", err)
	}

	bm, err := prepareQR(p.screenDir, uid, p.screenW, p.screenH)
	if err != nil {
		log.Printf("tag %s: QR code: %v", uid, err)
		p.hideScreen()
		p.ShowMessage("Unknown Tag", uid)
		return
	}
	// Same slot as the full-screen images, so it replaces them.
	if _, err := p.mpv.Call("overlay-add", screenOverlayID, bm.x, bm.y, bm.path, 0, "bgra",
		bm.w, bm.h, 4*bm.w); err != nil {
		log.Printf("mpv overlay-add %s: %v", bm.path, err)
	}
	// Text above the QR code, in screen pixels (res_x/res_y = screen size).
	fs := p.screenH * 6 / 100
	text := fmt.Sprintf(`{\an2\pos(%d,%d)\fs%d\bord0\shad0\c&HFFFFFF&}Unknown Tag`,
		p.screenW/2, bm.y-p.screenH*3/100, fs)
	if _, err := p.mpv.Call("osd-overlay", overlayID, "ass-events", text, p.screenW, p.screenH); err != nil {
		log.Printf("mpv overlay: %v", err)
	}
}

func (p *Player) handleEvent(ev *mpvipc.Event) {
	switch ev.Name {
	case "log-message":
		log.Printf("mpv [%s] %s: %s", ev.Level, ev.Prefix, strings.TrimRight(ev.Text, "\n"))

	case "start-file":
		id := eventEntryID(ev)
		p.mu.Lock()
		p.lastStarted = id
		if p.cur != nil && p.cur.ownsEvent(id) {
			p.cur.started = true
		}
		p.mu.Unlock()

	case "file-loaded":
		// file-loaded has no entry ID; it belongs to the last started file.
		p.mu.Lock()
		np := p.cur
		mine := np != nil && np.started && np.ownsEvent(p.lastStarted)
		p.mu.Unlock()
		p.ClearOverlay()
		if mine {
			p.hideScreen() // the video is ready; uncover it
			p.showLogo()
			p.showEpisodeInfo(np.item)
		}
		if mine && np.resumeSec > 0 {
			if _, err := p.mpv.Call("seek", np.resumeSec, "absolute"); err != nil {
				log.Printf("mpv seek: %v", err)
			}
		}

	case "end-file":
		p.mu.Lock()
		np := p.cur
		if np == nil || !np.started || !np.ownsEvent(eventEntryID(ev)) {
			// Belongs to a file we already replaced.
			p.mu.Unlock()
			if ev.Reason == "error" {
				log.Printf("mpv could not load a replaced file: %v", ev.ExtraData["file_error"])
			}
			return
		}
		p.cur = nil
		p.mu.Unlock()
		p.hideLogo()
		p.hideEpisodeInfo()
		p.resetProgress()

		switch ev.Reason {
		case "eof":
			log.Printf("finished %s", ItemLabel(np.item))
			go p.autoAdvance(np)
		case "error":
			log.Printf("mpv could not play %s: %v", ItemLabel(np.item), ev.ExtraData["file_error"])
			p.ShowMessage("Playback error", fmt.Sprint(ev.ExtraData["file_error"]))
		default:
			go p.savePosition(np)
			go p.ShowIdle() // takes playMu; keep the event loop running
		}
	}
}

// samplePosition records mpv's time-pos for the current episode and pushes
// it to Jellyfin every saveInterval, so a power cut loses little progress.
func (p *Player) samplePosition() {
	p.mu.Lock()
	np := p.cur
	p.mu.Unlock()
	if np == nil || !np.started {
		return
	}
	v, err := p.mpv.Get("time-pos")
	if err != nil {
		return // not playing yet (or idle)
	}
	pos, ok := v.(float64)
	if !ok {
		return
	}
	p.mu.Lock()
	np.position = pos
	due := time.Since(np.lastSaved) >= saveInterval
	p.mu.Unlock()
	if due {
		go p.savePosition(np)
	}
}

// saveCurrent stores the resume point of the current episode, if any.
func (p *Player) saveCurrent() {
	p.mu.Lock()
	np := p.cur
	p.mu.Unlock()
	if np != nil && np.started {
		p.savePosition(np)
	}
}

func (p *Player) savePosition(np *nowPlaying) {
	p.mu.Lock()
	pos := np.position
	np.lastSaved = time.Now()
	p.mu.Unlock()
	if pos <= 0 {
		return
	}
	id := np.item.GetId()
	p.apiCall("save position", func(ctx context.Context) error { return p.lib.SavePosition(ctx, id, pos) })
}

func (p *Player) apiCall(what string, fn func(context.Context) error) {
	ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
	defer cancel()
	if err := fn(ctx); err != nil {
		log.Printf("jellyfin %s: %v", what, err)
	}
}

// --- OSD overlay ---

// ShowIdle shows the "Insert card" screen unless an episode is playing or
// being looked up.
// ShowRemoveCard shows the "Remove card" screen (after a game was quit).
func (p *Player) ShowRemoveCard() {
	p.playMu.Lock()
	defer p.playMu.Unlock()
	p.showScreen(screenRemoveCard, "Remove card")
}

func (p *Player) ShowIdle() {
	p.playMu.Lock()
	defer p.playMu.Unlock()
	p.showIdleLocked()
}

// showIdleLocked is ShowIdle for callers that hold playMu.
func (p *Player) showIdleLocked() {
	p.mu.Lock()
	busy := p.cur != nil || p.pendingUID != ""
	p.mu.Unlock()
	if busy {
		log.Printf("not showing InsertCard: playback active or pending")
		return
	}
	p.showScreen(screenInsertCard, "Insert card")
}

// showScreen stops whatever plays and shows a full-screen image (or the
// fallback text if the images could not be prepared). Call with playMu held.
func (p *Player) showScreen(name, fallbackText string) {
	p.ClearOverlay()
	p.hideLogo()
	p.resetProgress()
	// Unload a video; with --idle and --force-window mpv then shows an empty
	// black window, which the image (with its transparency) is drawn over.
	if _, err := p.mpv.Call("stop"); err != nil {
		log.Printf("mpv stop: %v", err)
	}

	bm, ok := p.screens[name]
	if !ok {
		p.hideScreen()
		p.setOverlay(`{\an5\fs48\c&HDDDDDD&}` + assEscape(fallbackText))
		return
	}
	log.Printf("showing screen %s", name)
	// Positional arguments: id x y file offset fmt w h stride. Reusing the
	// ID replaces the previous screen in place.
	if _, err := p.mpv.Call("overlay-add", screenOverlayID, bm.x, bm.y, bm.path, 0, "bgra",
		bm.w, bm.h, 4*bm.w); err != nil {
		log.Printf("mpv overlay-add %s: %v", bm.path, err)
	}
}

// showLogo shows the TV icon in the top-right corner over the video.
func (p *Player) showLogo() {
	bm, ok := p.screens[imageTVIcon]
	if !ok {
		return
	}
	if _, err := p.mpv.Call("overlay-add", logoOverlayID, bm.x, bm.y, bm.path, 0, "bgra",
		bm.w, bm.h, 4*bm.w); err != nil {
		log.Printf("mpv overlay-add %s: %v", bm.path, err)
	}
}

// hideLogo removes the TV icon.
func (p *Player) hideLogo() {
	if _, err := p.mpv.Call("overlay-remove", logoOverlayID); err != nil {
		log.Printf("mpv overlay-remove: %v", err)
	}
}

// showEpisodeInfo shows "Season n · Episode m" and the episode title at the
// bottom centre for infoDuration; only the title for an episode without
// season number. Movies get no caption.
func (p *Player) showEpisodeInfo(item *jellyfin.BaseItemDto) {
	if IsMovie(item) {
		return
	}
	const style = `{\an2\fs40\bord2\shad0\c&HFFFFFF&\3c&H000000&}`
	name := item.GetName()
	var text string
	if s, e, ok := seasonEpisode(item); ok {
		text = style + fmt.Sprintf("Season %d · Episode %d", s, e)
		if name != "" {
			text += `\N{\fs30\c&HDDDDDD&}` + assEscape(name)
		}
	} else if name != "" {
		text = style + assEscape(name)
	} else {
		return
	}
	if _, err := p.mpv.Call("osd-overlay", infoOverlayID, "ass-events", text); err != nil {
		log.Printf("mpv overlay: %v", err)
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.infoTimer != nil {
		p.infoTimer.Stop()
	}
	var t *time.Timer
	t = time.AfterFunc(infoDuration, func() {
		// A timer that already fired when the next caption replaced it
		// must not hide that newer caption.
		p.mu.Lock()
		current := p.infoTimer == t
		p.mu.Unlock()
		if current {
			p.hideEpisodeInfo()
		}
	})
	p.infoTimer = t
}

// hideEpisodeInfo removes the season/episode caption.
func (p *Player) hideEpisodeInfo() {
	p.mu.Lock()
	if p.infoTimer != nil {
		p.infoTimer.Stop()
		p.infoTimer = nil
	}
	p.mu.Unlock()
	if _, err := p.mpv.Call("osd-overlay", infoOverlayID, "none", ""); err != nil {
		log.Printf("mpv overlay: %v", err)
	}
}

// hideScreen removes the full-screen image overlay.
func (p *Player) hideScreen() {
	if _, err := p.mpv.Call("overlay-remove", screenOverlayID); err != nil {
		log.Printf("mpv overlay-remove: %v", err)
	}
}

// screenSize returns the size of mpv's output in pixels.
func (p *Player) screenSize() (w, h int) {
	get := func(prop string) int {
		if v, err := p.mpv.Get(prop); err == nil {
			if f, ok := v.(float64); ok && f > 0 {
				return int(f)
			}
		}
		return 0
	}
	w, h = get("osd-width"), get("osd-height")
	if w == 0 || h == 0 {
		log.Printf("screen size unknown, assuming 1920x1080")
		return 1920, 1080
	}
	log.Printf("screen size: %dx%d", w, h)
	return w, h
}

// ShowMessage shows a title and a detail line centred on a black screen. It
// removes a full-screen image (e.g. "Insert card") first: mpv draws image
// overlays above OSD text, so the message would be hidden behind it.
func (p *Player) ShowMessage(title, detail string) {
	p.hideScreen()
	p.setOverlay(fmt.Sprintf(`{\an5\fs48\c&HFFFFFF&}%s\N{\fs30\c&HAAAAAA&}%s`, assEscape(title), assEscape(detail)))
}

func (p *Player) ClearOverlay() {
	if _, err := p.mpv.Call("osd-overlay", overlayID, "none", ""); err != nil {
		log.Printf("mpv overlay: %v", err)
	}
}

func (p *Player) setOverlay(ass string) {
	if _, err := p.mpv.Call("osd-overlay", overlayID, "ass-events", ass); err != nil {
		log.Printf("mpv overlay: %v", err)
	}
}

func (p *Player) Close() error {
	if p.mpv.IsClosed() {
		return nil
	}
	_, _ = p.mpv.Call("osd-overlay", overlayID, "none", "")
	_, _ = p.mpv.Call("osd-overlay", infoOverlayID, "none", "")
	_, _ = p.mpv.Call("osd-overlay", progressOverlayID, "none", "")
	return p.mpv.Close()
}

// assEscape keeps text from being parsed as ASS override tags.
var assEscaper = strings.NewReplacer(`\`, `/`, `{`, `(`, `}`, `)`, "\n", " ")

func assEscape(s string) string { return assEscaper.Replace(s) }

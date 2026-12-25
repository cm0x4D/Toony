package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	jellyfin "github.com/sj14/jellyfin-go/api"
)

// Progress bar: a rounded (pill-shaped) outline at the bottom of the screen
// whose watched part is filled. It is visible while the video is paused and
// for progressAfterSeek after the last fast-forward / rewind, and is redrawn
// every progressRefresh so it follows the position while the video plays.
const (
	progressOverlayID = 3 // osd-overlay ID (text/drawing layer)
	progressAfterSeek = 5 * time.Second
	progressRefresh   = 250 * time.Millisecond

	// Geometry as fractions of the screen size.
	progressWidth  = 0.60  // bar width, of the screen width (centred)
	progressHeight = 0.018 // bar height, of the screen height
	progressY      = 0.87  // vertical centre of the bar, of the screen height (the title line below stays inside the title-safe area)
	progressBorder = 0.002 // outline width, of the screen height
	progressFont   = 0.032 // time label font size, of the screen height
	progressGap    = 0.012 // gap between bar and time labels, of the screen width
	progressTitleY = 0.012 // gap between bar and title line, of the screen height
)

// progressState is guarded by Player.mu.
type progressState struct {
	paused    bool      // paused with SetPaused
	seekUntil time.Time // bar stays visible until then after a seek
	shown     bool      // the overlay is on screen
}

// progressVisibleLocked reports whether the bar should be on screen. Call
// with mu held.
func (p *Player) progressVisibleLocked(now time.Time) bool {
	return p.cur != nil && p.cur.started && (p.progress.paused || now.Before(p.progress.seekUntil))
}

// refreshProgress draws the bar at the current position, or removes it when
// it should no longer be visible. Called every progressRefresh by Run, and
// right after a pause or seek.
func (p *Player) refreshProgress() {
	p.mu.Lock()
	visible := p.progressVisibleLocked(time.Now())
	shown := p.progress.shown
	var title string
	if visible {
		title = progressTitle(p.cur.item)
	}
	p.mu.Unlock()

	if !visible {
		if shown {
			p.hideProgress()
		}
		return
	}

	pos, okPos := p.getFloat("time-pos")
	dur, okDur := p.getFloat("duration")
	if !okPos || !okDur || dur <= 0 {
		return // not known yet (file still loading) or a stream without a length
	}

	// The caption uses the same area at the bottom.
	p.hideEpisodeInfo()

	if _, err := p.mpv.Call("osd-overlay", progressOverlayID, "ass-events",
		progressASS(p.screenW, p.screenH, pos, dur, title), p.screenW, p.screenH); err != nil {
		log.Printf("mpv overlay: %v", err)
		return
	}
	p.mu.Lock()
	p.progress.shown = true
	p.mu.Unlock()
}

// hideProgress removes the bar from the screen.
func (p *Player) hideProgress() {
	p.mu.Lock()
	p.progress.shown = false
	p.mu.Unlock()
	if _, err := p.mpv.Call("osd-overlay", progressOverlayID, "none", ""); err != nil {
		log.Printf("mpv overlay: %v", err)
	}
}

// resetProgress forgets pause and seek state and removes the bar; used when
// playback stops or another file is loaded.
func (p *Player) resetProgress() {
	p.mu.Lock()
	p.progress = progressState{shown: p.progress.shown}
	p.mu.Unlock()
	p.hideProgress()
}

func (p *Player) getFloat(prop string) (float64, bool) {
	v, err := p.mpv.Get(prop)
	if err != nil {
		return 0, false
	}
	f, ok := v.(float64)
	return f, ok
}

// progressASS returns the ASS events for the bar on a w×h screen (the
// overlay uses the screen size as its script resolution, so coordinates are
// pixels) at position pos of a video dur seconds long: a translucent dark pill
// with a white outline, the same pill in white clipped at the position, the
// position to the left, "-remaining / total" to the right and title centred
// below.
func progressASS(w, h int, pos, dur float64, title string) string {
	pos = min(max(pos, 0), dur)
	fraction := 0.0
	if dur > 0 {
		fraction = pos / dur
	}
	bw := int(float64(w) * progressWidth)
	bh := max(int(float64(h)*progressHeight), 4)
	x0 := (w - bw) / 2
	y0 := int(float64(h)*progressY) - bh/2
	x1, y1 := x0+bw, y0+bh
	border := max(int(float64(h)*progressBorder), 1)
	pill := pillPath(x0, y0, x1, y1)

	// The fill reaches the position, but at least the left rounded end, so
	// the start of a video is visible as a dot.
	fillX := x0 + int(float64(bw)*fraction)

	// Colours are &HBBGGRR&, alpha &HAA& (00 = opaque, FF = transparent).
	track := fmt.Sprintf(`{\an7\pos(0,0)\bord%d\shad0\1c&H000000&\1a&H60&\3c&HFFFFFF&\3a&H20&\p1}%s{\p0}`,
		border, pill)
	events := []string{track}
	if fraction > 0 {
		events = append(events, fmt.Sprintf(`{\an7\pos(0,0)\bord0\shad0\1c&HFFFFFF&\1a&H00&\clip(0,0,%d,%d)\p1}%s{\p0}`,
			fillX, h, pill))
	}

	// Time labels, vertically centred on the bar, with a thin dark outline
	// so they stay readable on bright video.
	fs := max(int(float64(h)*progressFont), 8)
	gap := int(float64(w) * progressGap)
	yc := (y0 + y1) / 2
	style := fmt.Sprintf(`\fs%d\bord%d\shad0\1c&HFFFFFF&\3c&H000000&\3a&H40&`, fs, max(fs/16, 1))
	hours := dur >= 3600
	events = append(events,
		fmt.Sprintf(`{\an6\pos(%d,%d)%s}%s`, x0-gap, yc, style, formatClock(pos, hours)),
		fmt.Sprintf(`{\an4\pos(%d,%d)%s}-%s / %s`, x1+gap, yc, style,
			formatClock(dur-pos, hours), formatClock(dur, hours)))
	if title != "" {
		events = append(events, fmt.Sprintf(`{\an8\pos(%d,%d)%s}%s`,
			w/2, y1+int(float64(h)*progressTitleY), style, assEscape(title)))
	}
	return strings.Join(events, "\n")
}

// progressTitle is the line under the bar: "Series · Season 1 · Episode 3 ·
// Episode title" for an episode ("Series · Episode title" without season
// number), the title for a movie.
func progressTitle(item *jellyfin.BaseItemDto) string {
	if item == nil {
		return ""
	}
	if IsMovie(item) {
		return item.GetName()
	}
	parts := []string{}
	if s := item.GetSeriesName(); s != "" {
		parts = append(parts, s)
	}
	if s, e, ok := seasonEpisode(item); ok {
		parts = append(parts, fmt.Sprintf("Season %d", s), fmt.Sprintf("Episode %d", e))
	}
	if n := item.GetName(); n != "" {
		parts = append(parts, n)
	}
	return strings.Join(parts, " · ")
}

// formatClock formats seconds as m:ss, or h:mm:ss when hours is set (videos
// of an hour or more, so all labels have the same format).
func formatClock(sec float64, hours bool) string {
	s := int(max(sec, 0))
	if hours {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// pillPath is an ASS drawing of a rectangle from (x0,y0) to (x1,y1) with
// fully rounded ends (radius = half the height). Each end is one cubic Bézier
// whose control points lie 4/3·r out from the centre, which approximates a
// semicircle closely.
func pillPath(x0, y0, x1, y1 int) string {
	r := (y1 - y0) / 2
	k := r / 3 // control points this far outside the rectangle
	return fmt.Sprintf("m %d %d l %d %d b %d %d %d %d %d %d l %d %d b %d %d %d %d %d %d",
		x0+r, y0,
		x1-r, y0,
		x1+k, y0, x1+k, y1, x1-r, y1,
		x0+r, y1,
		x0-k, y1, x0-k, y0, x0+r, y0)
}

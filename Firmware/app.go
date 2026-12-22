package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

// App routes NFC and remote-control events either to the video player (mpv)
// or, for a card that stands for a RomM game, to the game in RetroArch.
// While a game runs, mpv is stopped (RetroArch needs the display) and there
// is no Player; when the card is removed, RetroArch saves and quits, the
// state is uploaded to RomM and mpv and the Player come back.
type App struct {
	ctx          context.Context
	sock         string
	lib          *Library
	token        string
	removalGrace time.Duration
	romm         *RomM       // nil: games disabled
	games        *GameRunner // nil: games disabled

	mu           sync.Mutex
	player       *Player // nil while a game runs
	playerCancel context.CancelFunc
	playerDone   chan struct{}
	onPlay       func()
	gameUID      string // tag whose game starts or runs; "" none
	gameRunning  bool   // RetroArch has been started for gameUID
	finishedUID  string // tag whose game was quit in RetroArch; ignored until removed
	removalGen   uint64 // invalidates a pending game end when the tag returns

	switching sync.Mutex // serialises starting and ending a game

	fatal chan error
}

func NewApp(ctx context.Context, sock string, lib *Library, token string, removalGrace time.Duration, romm *RomM, games *GameRunner) (*App, error) {
	a := &App{
		ctx: ctx, sock: sock, lib: lib, token: token, removalGrace: removalGrace,
		romm: romm, games: games, fatal: make(chan error, 1),
	}
	if err := a.startPlayer(); err != nil {
		return nil, err
	}
	return a, nil
}

// Fatal delivers an error that should end the program (mpv went away while
// no game was running), so systemd restarts it.
func (a *App) Fatal() <-chan error { return a.fatal }

// startPlayer connects to mpv and runs the Player until stopPlayer.
func (a *App) startPlayer() error {
	var p *Player
	var err error
	for attempt := 0; attempt < 10; attempt++ {
		if p, err = NewPlayer(a.sock, a.lib, a.token, a.removalGrace); err == nil {
			break
		}
		time.Sleep(time.Second) // mpv may still be starting
	}
	if err != nil {
		return fmt.Errorf("connect mpv (%s): %v", a.sock, err)
	}
	if a.romm != nil {
		p.SetUnknownTagHandler(a.tryGame)
	}
	ctx, cancel := context.WithCancel(a.ctx)
	done := make(chan struct{})
	a.mu.Lock()
	a.player, a.playerCancel, a.playerDone = p, cancel, done
	if a.onPlay != nil {
		p.SetOnPlay(a.onPlay)
	}
	a.mu.Unlock()

	go func() {
		defer close(done)
		if err := p.Run(ctx); err != nil && ctx.Err() == nil {
			a.fail(err)
		}
	}()
	return nil
}

// stopPlayer ends the Player (saving the resume point) and closes its mpv
// connection.
func (a *App) stopPlayer() {
	a.mu.Lock()
	p, cancel, done := a.player, a.playerCancel, a.playerDone
	a.player = nil
	a.mu.Unlock()
	if p == nil {
		return
	}
	cancel()
	<-done
	_ = p.Close()
}

func (a *App) currentPlayer() *Player {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.player
}

// TagDetected handles a tag placed on the reader. It returns at once; the
// lookup runs in the background so NFC polling is not blocked.
func (a *App) TagDetected(uid string) {
	a.mu.Lock()
	a.removalGen++ // cancels a pending game end from a read dropout
	gameUID, finished := a.gameUID, a.finishedUID == uid
	a.mu.Unlock()
	if gameUID == uid {
		return // the game of this tag starts or runs already
	}
	if finished {
		log.Printf("tag %s: game was quit, waiting for the card to be removed", uid)
		return
	}
	go func() {
		if gameUID != "" {
			a.endGame() // another card: leave the game first
		}
		if p := a.currentPlayer(); p != nil {
			p.PlayTag(a.ctx, uid)
		}
	}()
}

// TagRemoved handles the tag leaving the reader. A game ends once the tag
// has been gone for removalGrace, like a video.
func (a *App) TagRemoved() {
	a.mu.Lock()
	a.removalGen++
	gen, gameUID, p := a.removalGen, a.gameUID, a.player
	finished := a.finishedUID != ""
	a.mu.Unlock()

	switch {
	case finished:
		// After a game was quit, "Remove card" waits for this.
		time.AfterFunc(a.removalGrace, func() {
			a.mu.Lock()
			current := a.removalGen == gen
			if current {
				a.finishedUID = ""
			}
			p := a.player
			a.mu.Unlock()
			if current && p != nil {
				p.ShowIdle()
			}
		})
	case gameUID != "":
		log.Printf("tag removed; ending the game in %s unless it returns", a.removalGrace)
		time.AfterFunc(a.removalGrace, func() {
			a.mu.Lock()
			current := a.removalGen == gen && a.gameUID == gameUID
			a.mu.Unlock()
			if current {
				a.endGame()
			}
		})
	case p != nil:
		p.TagRemoved()
	}
}

// tryGame is the Player's handler for a tag no Jellyfin item has: it looks
// for a RomM game and, if there is one, starts it in the background.
func (a *App) tryGame(ctx context.Context, uid string) (bool, error) {
	g, err := a.romm.GameForTag(ctx, uid)
	if errors.Is(err, ErrNoGame) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	log.Printf("tag %s: game %q (%s, core %s)", uid, g.Name, g.Platform, g.Core)
	a.mu.Lock()
	a.gameUID = uid
	a.mu.Unlock()
	go a.startGame(uid, g)
	return true, nil
}

// startGame downloads the game, stops mpv and starts RetroArch.
func (a *App) startGame(uid string, g *Game) {
	a.switching.Lock()
	defer a.switching.Unlock()
	a.mu.Lock()
	wanted := a.gameUID == uid && !a.gameRunning
	p := a.player
	a.mu.Unlock()
	if !wanted {
		return // tag removed meanwhile
	}
	if p != nil {
		p.ShowMessage("Starting game…", g.Name)
	}

	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Minute)
	defer cancel()
	if err := a.games.Prepare(ctx, g); err != nil {
		a.games.Stop(ctx) // removes the downloaded files
		a.gameFailed(uid, err)
		return
	}
	a.mu.Lock()
	wanted = a.gameUID == uid
	a.mu.Unlock()
	if !wanted {
		a.games.Stop(ctx)
		return // tag removed during the download
	}

	a.stopPlayer()
	var done <-chan struct{}
	err := systemctl("stop", mpvService)
	if err == nil {
		done, err = a.games.Launch()
	}
	if err != nil {
		a.games.Stop(ctx)
		if err2 := a.restoreVideo(); err2 != nil {
			a.fail(err2)
			return
		}
		a.gameFailed(uid, err)
		return
	}
	a.mu.Lock()
	a.gameRunning = true
	onPlay := a.onPlay
	a.mu.Unlock()
	log.Printf("game %q started", g.Name)
	if onPlay != nil {
		go onPlay() // wake the TV over CEC
	}
	go a.watchGame(uid, done)
}

// watchGame handles RetroArch exiting by itself (quit from its menu, or a
// crash) while the card is still on the reader: the state is stored, the
// video comes back and "Remove card" is shown until the card is removed.
func (a *App) watchGame(uid string, done <-chan struct{}) {
	<-done
	a.mu.Lock()
	byItself := a.gameRunning && a.gameUID == uid
	if byItself {
		a.finishedUID = uid
	}
	a.mu.Unlock()
	if !byItself {
		return // ended by endGame
	}
	log.Printf("game ended in RetroArch while the card is on the reader")
	a.endGame()
	a.mu.Lock()
	show := a.finishedUID == uid
	p := a.player
	a.mu.Unlock()
	if show && p != nil {
		p.ShowRemoveCard()
	}
}

// gameFailed forgets the game of uid and shows err.
func (a *App) gameFailed(uid string, err error) {
	log.Printf("tag %s: game: %v", uid, err)
	a.mu.Lock()
	if a.gameUID == uid {
		a.gameUID = ""
	}
	p := a.player
	a.mu.Unlock()
	if p != nil {
		p.ShowMessage("Game error", err.Error())
	}
}

// endGame makes RetroArch save and quit, uploads the state to RomM and
// brings back mpv with the "Insert card" screen.
func (a *App) endGame() {
	a.switching.Lock()
	defer a.switching.Unlock()
	a.mu.Lock()
	running := a.gameRunning
	a.gameUID, a.gameRunning = "", false
	p := a.player
	a.mu.Unlock()
	if !running {
		// Removed before RetroArch started: only the message to clear.
		if p != nil {
			p.ShowIdle()
		}
		return
	}
	log.Printf("ending game")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	a.games.Stop(ctx)
	cancel()
	if err := a.restoreVideo(); err != nil {
		a.fail(err)
	}
}

// restoreVideo starts mpv and the Player with the "Insert card" screen.
func (a *App) restoreVideo() error {
	if err := systemctl("start", mpvService); err != nil {
		return err
	}
	if a.currentPlayer() != nil {
		return nil
	}
	if err := a.startPlayer(); err != nil {
		return err
	}
	a.currentPlayer().ShowIdle()
	return nil
}

func (a *App) fail(err error) {
	select {
	case a.fatal <- err:
	default:
	}
}

// Shutdown ends a running game (so its state is stored and mpv is back) and
// stops the Player.
func (a *App) Shutdown() {
	a.mu.Lock()
	running := a.gameRunning
	a.mu.Unlock()
	if running {
		a.endGame()
	}
	a.stopPlayer()
}

// --- remote control (HDMI CEC); ignored while a game runs ---

func (a *App) SetPaused(paused bool) {
	if p := a.currentPlayer(); p != nil {
		p.SetPaused(paused)
	}
}

func (a *App) TogglePause() {
	if p := a.currentPlayer(); p != nil {
		p.TogglePause()
	}
}

func (a *App) Seek(sec float64) {
	if p := a.currentPlayer(); p != nil {
		p.Seek(sec)
	}
}

// SetOnPlay registers f to be called whenever a video or a game starts.
func (a *App) SetOnPlay(f func()) {
	a.mu.Lock()
	a.onPlay = f
	p := a.player
	a.mu.Unlock()
	if p != nil {
		p.SetOnPlay(f)
	}
}

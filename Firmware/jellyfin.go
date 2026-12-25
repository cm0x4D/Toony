package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	jellyfin "github.com/sj14/jellyfin-go/api"
)

// TagPrefix is the Jellyfin tag prefix used to bind a series to an NFC token.
// A series tagged "rfid:04a1b2c3d4e5f6" is played when the tag with that UID
// is placed on the reader.
const TagPrefix = "rfid:"

// ticksPerSecond converts between Jellyfin ticks (100 ns) and seconds.
const ticksPerSecond = 10_000_000

var ErrNotTagged = errors.New("no series or movie tagged for this token")

// ErrNoEpisodes means a tagged series has no playable episode (no video
// files, or Jellyfin has not scanned them yet).
var ErrNoEpisodes = errors.New("series has no episodes")

// Library wraps the Jellyfin API with the few calls the firmware needs.
type Library struct {
	api     *jellyfin.APIClient
	baseURL string
	userID  string
}

// NewLibrary connects to Jellyfin with an API token and resolves user (name or
// ID) to the user whose watch state is read and updated.
func NewLibrary(ctx context.Context, baseURL, token, user string) (*Library, error) {
	baseURL = strings.TrimRight(baseURL, "/")
	cfg := &jellyfin.Configuration{
		Servers:       jellyfin.ServerConfigurations{{URL: baseURL}},
		DefaultHeader: map[string]string{"Authorization": fmt.Sprintf(`MediaBrowser Token="%s"`, token)},
		UserAgent:     "Toony-Firmware",
	}
	l := &Library{api: jellyfin.NewAPIClient(cfg), baseURL: baseURL}

	users, _, err := l.api.UserAPI.GetUsers(ctx).Execute()
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	for _, u := range users {
		if strings.EqualFold(u.GetName(), user) || strings.EqualFold(u.GetId(), user) {
			l.userID = u.GetId()
			return l, nil
		}
	}
	return nil, fmt.Errorf("jellyfin user %q not found", user)
}

// ItemForTag returns the series tagged "rfid:<uid>", or if there is none,
// the movie with that tag.
func (l *Library) ItemForTag(ctx context.Context, uid string) (*jellyfin.BaseItemDto, error) {
	for _, kind := range []jellyfin.BaseItemKind{jellyfin.BASEITEMKIND_SERIES, jellyfin.BASEITEMKIND_MOVIE} {
		item, err := l.taggedItem(ctx, uid, kind)
		if err != nil || item != nil {
			return item, err
		}
	}
	return nil, ErrNotTagged
}

// taggedItem returns the item of the given kind tagged "rfid:<uid>", or nil.
func (l *Library) taggedItem(ctx context.Context, uid string, kind jellyfin.BaseItemKind) (*jellyfin.BaseItemDto, error) {
	// Tags are OR-ed by Jellyfin; query both hex spellings so the tag works
	// regardless of how it was typed in the Jellyfin UI.
	tags := []string{TagPrefix + strings.ToLower(uid), TagPrefix + strings.ToUpper(uid)}

	res, _, err := l.api.LibraryAPI.GetItems(ctx).
		UserId(l.userID).
		Recursive(true).
		IncludeItemTypes([]jellyfin.BaseItemKind{kind}).
		Tags(tags).
		EnableUserData(true). // resume point of a movie
		Limit(2).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", kind, err)
	}
	switch len(res.Items) {
	case 0:
		return nil, nil
	case 1:
		return &res.Items[0], nil
	default:
		return nil, fmt.Errorf("more than one %s is tagged %s%s; tag only one", kind, TagPrefix, uid)
	}
}

// IsMovie reports whether item is a movie (as opposed to an episode or series).
func IsMovie(item *jellyfin.BaseItemDto) bool {
	return item.GetType() == jellyfin.BASEITEMKIND_MOVIE
}

// NextEpisode picks the episode to play when the tag is scanned. It continues
// from the most recently watched episode: that episode itself if it was left
// unfinished, otherwise the one after it. After the last episode it starts
// over at the first. A series never watched starts at its first episode.
func (l *Library) NextEpisode(ctx context.Context, seriesID string) (*jellyfin.BaseItemDto, error) {
	eps, err := l.episodes(ctx, seriesID)
	if err != nil {
		return nil, err
	}

	last := -1
	var lastAt time.Time
	for i := range eps {
		ud := eps[i].GetUserData()
		if t := ud.GetLastPlayedDate(); !t.IsZero() && t.After(lastAt) {
			last, lastAt = i, t
		}
	}
	if last < 0 {
		return &eps[0], nil
	}
	// Marking an episode played clears its position, so a position means the
	// episode was stopped part-way, also when re-watching a played episode.
	ud := eps[last].GetUserData()
	if !ud.GetPlayed() || ud.GetPlaybackPositionTicks() > 0 {
		return &eps[last], nil
	}
	return &eps[(last+1)%len(eps)], nil
}

// EpisodeAfter returns the episode following episodeID, wrapping around to
// the first episode after the last one.
func (l *Library) EpisodeAfter(ctx context.Context, seriesID, episodeID string) (*jellyfin.BaseItemDto, error) {
	eps, err := l.episodes(ctx, seriesID)
	if err != nil {
		return nil, err
	}
	for i := range eps {
		if eps[i].GetId() == episodeID {
			return &eps[(i+1)%len(eps)], nil
		}
	}
	return &eps[0], nil
}

// episodes lists all episodes of a series, specials (season 0) included, in
// Jellyfin's season/episode order.
func (l *Library) episodes(ctx context.Context, seriesID string) ([]jellyfin.BaseItemDto, error) {
	res, _, err := l.api.ShowAPI.GetEpisodes(ctx, seriesID).
		UserId(l.userID).
		EnableUserData(true).
		IsMissing(false).
		Execute()
	if err != nil {
		return nil, fmt.Errorf("list episodes: %w", err)
	}
	if len(res.Items) == 0 {
		return nil, ErrNoEpisodes
	}
	return res.Items, nil
}

// StreamURL returns a direct-play URL. Authentication is sent by mpv as an
// HTTP header (see Player), so the token never appears in the URL or in logs.
func (l *Library) StreamURL(itemID string) string {
	return fmt.Sprintf("%s/Videos/%s/stream?static=true", l.baseURL, url.PathEscape(itemID))
}

// MarkPlayed marks an episode as watched (this also clears its resume point).
func (l *Library) MarkPlayed(ctx context.Context, itemID string) error {
	_, _, err := l.api.UserDataAPI.MarkPlayedItem(ctx, itemID).
		UserId(l.userID).
		DatePlayed(time.Now()).
		Execute()
	return err
}

// SavePosition stores the resume point of an episode and makes it the most
// recently played one, so the next scan resumes it.
func (l *Library) SavePosition(ctx context.Context, itemID string, seconds float64) error {
	dto := jellyfin.NewUpdateUserItemDataDto()
	dto.SetPlaybackPositionTicks(int64(seconds * ticksPerSecond))
	dto.SetLastPlayedDate(time.Now())
	_, _, err := l.api.UserDataAPI.UpdateItemUserData(ctx, itemID).
		UserId(l.userID).
		UpdateUserItemDataDto(*dto).
		Execute()
	return err
}

// ResumeSeconds returns the stored resume point of an item in seconds.
func ResumeSeconds(item *jellyfin.BaseItemDto) float64 {
	ud := item.GetUserData()
	return float64(ud.GetPlaybackPositionTicks()) / ticksPerSecond
}

// seasonEpisode returns an episode's season and episode number; ok is false
// when it has no season number. That is the case for series whose files sit
// in the series folder without season/episode numbering ("Series Unknown"
// in Jellyfin); Jellyfin may still guess an episode number from the file
// name (e.g. an ID in brackets), which is meaningless then.
func seasonEpisode(item *jellyfin.BaseItemDto) (season, episode int32, ok bool) {
	s, _ := item.GetParentIndexNumberOk()
	if s == nil {
		return 0, 0, false
	}
	return *s, item.GetIndexNumber(), true
}

// ItemLabel formats "Series – S01E02 Title" for episodes ("Series – Title"
// without season number) and "Title (2004)" for movies.
func ItemLabel(item *jellyfin.BaseItemDto) string {
	if IsMovie(item) {
		if y := item.GetProductionYear(); y > 0 {
			return fmt.Sprintf("%s (%d)", item.GetName(), y)
		}
		return item.GetName()
	}
	if s, e, ok := seasonEpisode(item); ok {
		return fmt.Sprintf("%s – S%02dE%02d %s", item.GetSeriesName(), s, e, item.GetName())
	}
	return fmt.Sprintf("%s – %s", item.GetSeriesName(), item.GetName())
}

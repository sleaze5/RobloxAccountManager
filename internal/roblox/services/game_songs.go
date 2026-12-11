package services

import (
	"context"
	"net/url"
	"strconv"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
)

const (
	// maxGameSongs is how many songs the app reads for a game. Roblox shows
	// 6 on the game page and serves at most 50 in one page.
	maxGameSongs               = 20
	maxGameSongTextLength      = 200
	maxGameSongDurationSeconds = 24 * 60 * 60
)

// TopSongs reads the songs that Roblox ranks highest in the universe, as the
// game page shows them. Roblox lists them without a signed-in request, and
// answers a universe without songs with an empty object. Shape from the
// music-discovery API. Verified on 2026-12-11.
func (service *Games) TopSongs(ctx context.Context, universeID int64) ([]games.Song, error) {
	var payload struct {
		Songs []struct {
			AssetID int64  `json:"assetId"`
			Title   string `json:"title"`
			Artist  string `json:"artist"`
			// Roblox gives the duration in whole seconds.
			DurationSeconds int64 `json:"duration"`
		} `json:"songs"`
	}
	parameters := url.Values{"universeId": {strconv.FormatInt(universeID, 10)}, "limit": {strconv.Itoa(maxGameSongs)}}
	if err := service.get(ctx, "game-songs", "apis.roblox.com", "/music-discovery/v1/experience-songs", parameters, &payload); err != nil {
		return nil, err
	}
	if len(payload.Songs) > maxGameSongs {
		return nil, gameDataError("Could not load the songs. Try again later.")
	}
	songs := []games.Song{}
	seen := make(map[int64]bool, len(payload.Songs))
	for _, listedSong := range payload.Songs {
		title := boundedText(listedSong.Title, maxGameSongTextLength)
		if !games.ValidID(listedSong.AssetID) || seen[listedSong.AssetID] || title == "" {
			continue
		}
		seen[listedSong.AssetID] = true
		songs = append(songs, games.Song{
			AssetID: listedSong.AssetID, Title: title,
			Artist:          boundedText(listedSong.Artist, maxGameSongTextLength),
			DurationSeconds: min(max(listedSong.DurationSeconds, 0), maxGameSongDurationSeconds),
		})
	}
	return songs, nil
}

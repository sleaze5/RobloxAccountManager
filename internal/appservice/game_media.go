package appservice

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

// ListGameMedia reads the images and videos that the game shows on its page.
// An entry whose preview image Roblox cannot render keeps an empty ImageURL.
func (service *Service) ListGameMedia(ctx context.Context, universeID int64) ([]games.Media, error) {
	const operation = "game-media"
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	listedMedia, err := service.games.Media(ctx, universeID)
	if err != nil {
		return nil, service.gamesError(ctx, operation, err)
	}
	targets := make([]robloxservices.ThumbnailTarget, 0, len(listedMedia))
	for _, entry := range listedMedia {
		if entry.ImageID > 0 {
			targets = append(targets, robloxservices.ThumbnailTarget{Type: "GameThumbnail", TargetID: entry.ImageID})
		}
	}
	images := map[robloxservices.ThumbnailTarget]string{}
	if len(targets) > 0 {
		if images, err = service.thumbnails.Images(ctx, targets, robloxservices.WideThumbnailSize); err != nil {
			// The media still lists without its images, which the frontend
			// shows as unavailable.
			service.logs.Module("application.games").WarnContext(ctx, "game media images unavailable", "operation", operation, "universe_id", universeID, "images", len(targets), "error", err)
			images = map[robloxservices.ThumbnailTarget]string{}
		}
	}
	media := make([]games.Media, len(listedMedia))
	for index, entry := range listedMedia {
		media[index] = entry.Media
		if entry.ImageID > 0 {
			media[index].ImageURL = images[robloxservices.ThumbnailTarget{Type: "GameThumbnail", TargetID: entry.ImageID}]
		}
	}
	return media, nil
}

// ListGameSongs reads the songs that Roblox ranks highest in the game, with
// their album art. A song whose art Roblox cannot render keeps an empty
// ImageURL.
func (service *Service) ListGameSongs(ctx context.Context, universeID int64) ([]games.Song, error) {
	const operation = "game-songs"
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	songs, err := service.games.TopSongs(ctx, universeID)
	if err != nil {
		return nil, service.gamesError(ctx, operation, err)
	}
	if len(songs) == 0 {
		return songs, nil
	}
	// Roblox renders the album art of a song as the image of its audio asset.
	targets := make([]robloxservices.ThumbnailTarget, len(songs))
	for index, song := range songs {
		targets[index] = robloxservices.ThumbnailTarget{Type: "Asset", TargetID: song.AssetID}
	}
	images, err := service.thumbnails.Images(ctx, targets, robloxservices.SmallThumbnailSize)
	if err != nil {
		// The songs still list without their art, which the frontend shows
		// with a fallback icon.
		service.logs.Module("application.games").WarnContext(ctx, "game song images unavailable", "operation", operation, "universe_id", universeID, "images", len(targets), "error", err)
		return songs, nil
	}
	for index := range songs {
		songs[index].ImageURL = images[targets[index]]
	}
	return songs, nil
}

// ListGameEvents reads the live, upcoming, and recent ended events of the
// game, with their images. An event whose image Roblox cannot render keeps an
// empty ImageURL.
func (service *Service) ListGameEvents(ctx context.Context, universeID int64) ([]games.Event, error) {
	const operation = "game-events"
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	events, err := service.games.Events(ctx, universeID, time.Now())
	if err != nil {
		return nil, service.gamesError(ctx, operation, err)
	}
	service.addEventImages(ctx, events, operation)
	return events, nil
}

// ListGroupEvents reads the live, upcoming, and recent ended events that the
// group hosts, with their images and games.
func (service *Service) ListGroupEvents(ctx context.Context, groupID int64) ([]games.Event, error) {
	const operation = "group-events"
	if err := validRobloxID(groupID); err != nil {
		return nil, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	events, err := service.games.GroupEvents(ctx, groupID, time.Now())
	if err != nil {
		return nil, service.gamesError(ctx, operation, err)
	}
	service.addEventImages(ctx, events, operation)
	return events, nil
}

// addEventImages renders the images of the events. An event whose image
// Roblox cannot render keeps an empty ImageURL.
func (service *Service) addEventImages(ctx context.Context, events []games.Event, operation string) {
	targets := make([]robloxservices.ThumbnailTarget, 0, len(events))
	for _, event := range events {
		if event.ImageID > 0 {
			targets = append(targets, robloxservices.ThumbnailTarget{Type: "Asset", TargetID: event.ImageID})
		}
	}
	if len(targets) == 0 {
		return
	}
	images, err := service.thumbnails.Images(ctx, targets, robloxservices.WideThumbnailSize)
	if err != nil {
		// The events still list without their images, which the frontend
		// shows with a fallback icon.
		service.logs.Module("application.games").WarnContext(ctx, "game event images unavailable", "operation", operation, "images", len(targets), "error", err)
		return
	}
	for index, event := range events {
		events[index].ImageURL = images[robloxservices.ThumbnailTarget{Type: "Asset", TargetID: event.ImageID}]
	}
}

// GameVideoPath is the address from which the frontend plays a game preview
// video, by its asset ID.
const GameVideoPath = "/game-videos/{videoAssetID}"

// shownGameVideo keeps the file of the last video that the player opened, so
// that each byte range that it seeks to comes from memory. The player shows
// one video at a time.
type shownGameVideo struct {
	mutex        sync.Mutex
	videoAssetID int64
	contents     []byte
}

// ServeGameVideo serves a game preview video to the player from the app's
// own address, with the byte ranges that the player seeks to.
func (service *Service) ServeGameVideo(writer http.ResponseWriter, request *http.Request) {
	const operation = "game-video"
	videoAssetID, err := strconv.ParseInt(request.PathValue("videoAssetID"), 10, 64)
	if err != nil || validRobloxID(videoAssetID) != nil {
		http.Error(writer, "The video ID is invalid.", http.StatusBadRequest)
		return
	}
	ctx, done, err := service.beginGames(request.Context())
	if err != nil {
		http.Error(writer, "Unlock the vault first.", http.StatusForbidden)
		return
	}
	defer done()
	contents, err := service.readGameVideo(ctx, videoAssetID)
	if err != nil {
		service.logs.Module("application.games").WarnContext(ctx, "game video unavailable", "operation", operation, "video_asset_id", videoAssetID, "error", err)
		http.Error(writer, "Roblox has no playable file for this video.", http.StatusBadGateway)
		return
	}
	// Roblox serves game preview videos as WebM, and names them only as
	// binary data.
	writer.Header().Set("Content-Type", "video/webm")
	http.ServeContent(writer, request, "", time.Time{}, bytes.NewReader(contents))
}

// readGameVideo returns the file of the video, which it downloads unless the
// player opened the same video last.
func (service *Service) readGameVideo(ctx context.Context, videoAssetID int64) ([]byte, error) {
	shown := &service.shownGameVideo
	shown.mutex.Lock()
	defer shown.mutex.Unlock()
	if shown.videoAssetID == videoAssetID {
		return shown.contents, nil
	}
	contents, err := service.games.VideoFile(ctx, videoAssetID)
	if err != nil {
		return nil, fmt.Errorf("download game video: %w", err)
	}
	shown.videoAssetID, shown.contents = videoAssetID, contents
	return contents, nil
}

// GameSongPath is the address from which the frontend plays a song of a
// game, by the account that downloads it and the asset ID of the song.
const GameSongPath = "/game-songs/{accountID}/{songAssetID}"

// shownGameSong keeps the file of the last song that the player opened, so
// that each byte range that it seeks to comes from memory. The player plays
// one song at a time. Roblox decides per account whether it serves a song,
// so the file belongs to the account that downloaded it.
type shownGameSong struct {
	mutex       sync.Mutex
	session     roblox.SessionKey
	songAssetID int64
	contents    []byte
	mediaType   string
}

// ServeGameSong serves the audio file of a song to the player from the app's
// own address, with the byte ranges that the player seeks to.
func (service *Service) ServeGameSong(writer http.ResponseWriter, request *http.Request) {
	const operation = "game-song"
	accountID, accountError := strconv.ParseInt(request.PathValue("accountID"), 10, 64)
	songAssetID, songError := strconv.ParseInt(request.PathValue("songAssetID"), 10, 64)
	if accountError != nil || songError != nil || accountID <= 0 || validRobloxID(songAssetID) != nil {
		http.Error(writer, "The song ID is invalid.", http.StatusBadRequest)
		return
	}
	ctx, version, done, err := service.beginAccountSession(request.Context(), accountID, operation)
	if err != nil {
		http.Error(writer, "Unlock the vault first.", http.StatusForbidden)
		return
	}
	defer done()
	contents, mediaType, err := service.readGameSong(ctx, accountID, version, songAssetID)
	if err != nil {
		service.logs.Module("application.games").WarnContext(ctx, "game song unavailable", "operation", operation, "account_id", accountID, "song_asset_id", songAssetID, "error", err)
		http.Error(writer, "Roblox has no playable file for this song.", http.StatusBadGateway)
		return
	}
	writer.Header().Set("Content-Type", mediaType)
	http.ServeContent(writer, request, "", time.Time{}, bytes.NewReader(contents))
}

// readGameSong returns the file of the song and its media type, which it
// downloads unless the player opened the same song for the account last.
func (service *Service) readGameSong(ctx context.Context, accountID, version, songAssetID int64) ([]byte, string, error) {
	shown := &service.shownGameSong
	shown.mutex.Lock()
	defer shown.mutex.Unlock()
	session, isCurrent := service.sessions.SessionKey(accountID, version)
	if !isCurrent || ctx.Err() != nil {
		return nil, "", context.Canceled
	}
	if shown.session == session && shown.songAssetID == songAssetID {
		return shown.contents, shown.mediaType, nil
	}
	contents, mediaType, err := service.users.SongFile(ctx, accountID, version, songAssetID)
	if err != nil {
		return nil, "", fmt.Errorf("download game song: %w", err)
	}
	shown.session, shown.songAssetID, shown.contents, shown.mediaType = session, songAssetID, contents, mediaType
	return contents, mediaType, nil
}

func (service *Service) ReadGameImageFile(ctx context.Context, accountID, imageAssetID int64) (DownloadableFile, error) {
	const operation = "game-image"
	if err := validRobloxID(imageAssetID); err != nil {
		return DownloadableFile{}, err
	}
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return DownloadableFile{}, err
	}
	defer done()
	contents, format, err := service.users.ImageFile(ctx, accountID, version, imageAssetID)
	if err != nil {
		return DownloadableFile{}, service.gamesError(ctx, operation, err)
	}
	return DownloadableFile{Contents: contents, Extension: string(format), FormatName: formatNameByAssetFileFormat[format]}, nil
}

// ReadGameVideoFile downloads the file of a game preview video, which the
// player may already hold.
func (service *Service) ReadGameVideoFile(ctx context.Context, videoAssetID int64) (DownloadableFile, error) {
	const operation = "game-video"
	if err := validRobloxID(videoAssetID); err != nil {
		return DownloadableFile{}, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return DownloadableFile{}, err
	}
	defer done()
	contents, err := service.readGameVideo(ctx, videoAssetID)
	if err != nil {
		return DownloadableFile{}, service.gamesError(ctx, operation, err)
	}
	return DownloadableFile{Contents: contents, Extension: "webm", FormatName: "WebM video"}, nil
}

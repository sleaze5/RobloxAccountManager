package services

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	songFileEndpoint = "game-song-file"
	audioAssetTypeID = 3
	// maxSongFileBytes bounds the file of a song. A song of a few minutes
	// takes a few megabytes.
	maxSongFileBytes = 32 << 20
)

// SongFile downloads the audio file of a song and names its media type.
// Roblox serves audio only to a signed-in account, as MP3 or Ogg files.
// Verified on 2026-12-11.
func (service *Users) SongFile(ctx context.Context, accountID, version, songAssetID int64) ([]byte, string, error) {
	contents, assetTypeID, err := service.downloadAssetFile(ctx, accountID, version, songFileEndpoint, songAssetID, AssetRepresentation{}, maxSongFileBytes)
	if remote, isRefused := assetFileRefusal(err); isRefused {
		return nil, "", &roblox.Error{Kind: remote.Kind, Endpoint: songFileEndpoint, Status: remote.Status, Message: "Roblox does not let this account play this song.", Cause: err}
	}
	if err != nil {
		return nil, "", err
	}
	mediaType := audioMediaTypeOf(contents)
	if assetTypeID != audioAssetTypeID || mediaType == "" {
		return nil, "", &roblox.Error{
			Kind: roblox.KindProtocol, Endpoint: songFileEndpoint, Status: http.StatusNotFound, Message: "Roblox has no playable file for this song.",
			Cause: fmt.Errorf("asset type %d with media type %q", assetTypeID, mediaType),
		}
	}
	return contents, mediaType, nil
}

// audioMediaTypeOf names the media type of an audio file by its signature, or
// returns "" for a file that is not audio that Roblox accepts.
func audioMediaTypeOf(contents []byte) string {
	switch {
	case bytes.HasPrefix(contents, []byte("OggS")):
		return "audio/ogg"
	case bytes.HasPrefix(contents, []byte("ID3")),
		// An MP3 file without a tag starts with a frame sync of 11 set bits.
		len(contents) >= 2 && contents[0] == 0xff && contents[1]&0xe0 == 0xe0:
		return "audio/mpeg"
	case bytes.HasPrefix(contents, []byte("fLaC")):
		return "audio/flac"
	case len(contents) >= 12 && bytes.HasPrefix(contents, []byte("RIFF")) && bytes.Equal(contents[8:12], []byte("WAVE")):
		return "audio/wav"
	}
	return ""
}

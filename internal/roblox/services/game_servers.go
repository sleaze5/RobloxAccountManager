package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	maxServerCursorLength = 2048
	maxServerPlayerImages = 5
)

func (service *Games) Servers(ctx context.Context, query games.ServerQuery, accountID int64) (games.ServerPage, error) {
	parameters := url.Values{
		"orderBy":          {string(query.Order)},
		"excludeFullGames": {strconv.FormatBool(query.ExcludeFull)},
		"limit":            {strconv.Itoa(query.Limit)},
	}
	if query.Cursor != "" {
		parameters.Set("cursor", query.Cursor)
	}
	endpoint := &url.URL{Scheme: "https", Host: "games.roblox.com", Path: "/v2/games/" + strconv.FormatInt(query.PlaceID, 10) + "/servers/Public", RawQuery: parameters.Encode()}
	var payload struct {
		PreviousPageCursor string `json:"previousPageCursor"`
		NextPageCursor     string `json:"nextPageCursor"`
		Data               []struct {
			// Roblox calls the server ID id.
			ServerID           string   `json:"id"`
			MaxPlayers         int64    `json:"maxPlayers"`
			Playing            int64    `json:"playing"`
			PlayerTokens       []string `json:"playerTokens"`
			FPS                float64  `json:"fps"`
			Ping               *int64   `json:"ping"`
			LanguageMatchCount *int64   `json:"languageMatchCount"`
			FriendCount        *int64   `json:"friendCount"`
			PingSignalLevel    string   `json:"pingSignalLevel"`
		} `json:"data"`
	}
	request := roblox.Request{
		Endpoint: "game-servers", Method: http.MethodGet, URL: endpoint,
		MaxResponseSize: 1 << 20,
		Retry:           roblox.RetryPolicy{MaxAttempts: 3, Idempotent: true, RetryServerErrors: true, RetryRateLimit: true},
	}
	if accountID > 0 {
		request.AccountID, request.Authenticated = accountID, true
	}
	response, err := service.client.Do(ctx, request)
	if err != nil {
		return games.ServerPage{}, err
	}
	if err := json.Unmarshal(response.Body, &payload); err != nil {
		return games.ServerPage{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "game-servers", Message: "Could not load the servers. Try again later.", Cause: err}
	}
	if len(payload.Data) > 100 || len(payload.NextPageCursor) > maxServerCursorLength || len(payload.PreviousPageCursor) > maxServerCursorLength {
		return games.ServerPage{}, gameDataError("Roblox returned too many servers.")
	}
	page := games.ServerPage{Servers: make([]games.Server, 0, len(payload.Data)), NextCursor: payload.NextPageCursor, PreviousCursor: payload.PreviousPageCursor}
	tokens := make([][]string, 0, len(payload.Data))
	for _, server := range payload.Data {
		if !games.ValidServerID(server.ServerID) {
			continue
		}
		framesPerSecond := server.FPS
		if math.IsNaN(framesPerSecond) || math.IsInf(framesPerSecond, 0) {
			framesPerSecond = 0
		}
		page.Servers = append(page.Servers, games.Server{
			ServerID: server.ServerID, Playing: max(server.Playing, 0), MaxPlayers: max(server.MaxPlayers, 0),
			FPS: max(framesPerSecond, 0), PingMs: nonNegative(server.Ping), PlayerImages: []string{},
			LanguageMatches: nonNegative(server.LanguageMatchCount),
		})
		if accountID > 0 {
			page.Servers[len(page.Servers)-1].Friends = nonNegative(server.FriendCount)
			page.Servers[len(page.Servers)-1].PingSignal = pingSignal(server.PingSignalLevel)
		}
		tokens = append(tokens, server.PlayerTokens[:min(len(server.PlayerTokens), maxServerPlayerImages)])
	}
	if err := service.loadServerPlayerImages(ctx, tokens, &page); err != nil {
		return games.ServerPage{}, err
	}
	return page, nil
}

func (service *Games) playerImages(ctx context.Context, servers [][]string) (map[string]string, error) {
	type thumbnailRequest struct {
		RequestID string `json:"requestId"`
		Token     string `json:"token"`
		Type      string `json:"type"`
		Size      string `json:"size"`
		Format    string `json:"format"`
	}
	requests := make([]thumbnailRequest, 0)
	for _, tokens := range servers {
		for _, token := range tokens {
			if validPlayerToken(token) {
				requests = append(requests, thumbnailRequest{RequestID: token, Token: token, Type: "AvatarHeadShot", Size: "48x48", Format: "png"})
			}
		}
	}
	headshotURLsByToken := make(map[string]string, len(requests))
	endpoint := &url.URL{Scheme: "https", Host: "thumbnails.roblox.com", Path: "/v1/batch"}
	for start := 0; start < len(requests); start += headshotBatchSize {
		body, err := json.Marshal(requests[start:min(start+headshotBatchSize, len(requests))])
		if err != nil {
			return headshotURLsByToken, fmt.Errorf("encode player thumbnail request: %w", err)
		}
		var payload struct {
			Data []struct {
				RequestID string `json:"requestId"`
				State     string `json:"state"`
				ImageURL  string `json:"imageUrl"`
			} `json:"data"`
		}
		if err := service.do(ctx, "game-server-players", http.MethodPost, endpoint, body, &payload); err != nil {
			return headshotURLsByToken, err
		}
		for _, image := range payload.Data {
			if image.State == "Completed" && isRobloxCDNURL(image.ImageURL) {
				headshotURLsByToken[image.RequestID] = image.ImageURL
			}
		}
	}
	return headshotURLsByToken, nil
}

func pingSignal(level string) games.PingSignal {
	switch signal := games.PingSignal(level); signal {
	case games.PingSignalLow, games.PingSignalMedium, games.PingSignalHigh:
		return signal
	default:
		return games.PingSignalUnknown
	}
}

func nonNegative(value *int64) *int64 {
	if value == nil {
		return nil
	}
	nonNegative := max(*value, 0)
	return &nonNegative
}

func validPlayerToken(token string) bool {
	if token == "" || len(token) > 64 {
		return false
	}
	for _, character := range token {
		if !isHexadecimalDigit(character) {
			return false
		}
	}
	return true
}

func isHexadecimalDigit(character rune) bool {
	return '0' <= character && character <= '9' || 'a' <= character && character <= 'f' || 'A' <= character && character <= 'F'
}

func (service *Games) loadServerPlayerImages(ctx context.Context, tokens [][]string, page *games.ServerPage) error {
	images, err := service.playerImages(ctx, tokens)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		service.logger.WarnContext(ctx, "server player images unavailable", "operation", "game-server-players", "error", err)
	}
	for index, server := range tokens {
		for _, token := range server {
			if image := images[token]; image != "" {
				page.Servers[index].PlayerImages = append(page.Servers[index].PlayerImages, image)
			}
		}
	}
	return nil
}

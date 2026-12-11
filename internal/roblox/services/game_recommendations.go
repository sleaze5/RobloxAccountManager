package services

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
)

// maxRecommendedGames bounds one page of recommendations. Roblox answers with
// 6 games, as the game page shows them, whatever the page asks for.
const maxRecommendedGames = 24

// RecommendedGames reads the games that Roblox recommends to the players of
// the universe, as People also join on the game page lists them. Roblox
// answers a request without a signed-in account with no games. Sponsored
// games are advertisements, so they are left out. Shape from the games API.
// Verified on 2026-12-11.
func (service *Games) RecommendedGames(ctx context.Context, accountID, universeID int64) ([]games.RecommendedGame, error) {
	var payload struct {
		Games *[]struct {
			UniverseID      int64  `json:"universeId"`
			PlaceID         int64  `json:"placeId"`
			Name            string `json:"name"`
			CreatorID       int64  `json:"creatorId"`
			CreatorName     string `json:"creatorName"`
			CreatorType     string `json:"creatorType"`
			CreatorVerified bool   `json:"creatorHasVerifiedBadge"`
			PlayerCount     int64  `json:"playerCount"`
			TotalUpVotes    int64  `json:"totalUpVotes"`
			TotalDownVotes  int64  `json:"totalDownVotes"`
			IsSponsored     bool   `json:"isSponsored"`
		} `json:"games"`
	}
	endpoint := &url.URL{
		Scheme: "https", Host: "games.roblox.com",
		Path:     "/v1/games/recommendations/game/" + strconv.FormatInt(universeID, 10),
		RawQuery: url.Values{"MaxRows": {strconv.Itoa(maxRecommendedGames)}}.Encode(),
	}
	if err := service.account(ctx, "game-recommendations", accountID, http.MethodGet, endpoint, nil, &payload); err != nil {
		return nil, err
	}
	if payload.Games == nil || len(*payload.Games) > maxRecommendedGames {
		return nil, gameDataError("Could not load the recommended games. Try again later.")
	}
	recommendations := []games.RecommendedGame{}
	seen := make(map[int64]bool, len(*payload.Games))
	universeIDs := make([]int64, 0, len(*payload.Games))
	for _, listedGame := range *payload.Games {
		if listedGame.IsSponsored || listedGame.UniverseID == universeID || seen[listedGame.UniverseID] ||
			!games.ValidID(listedGame.UniverseID) || !games.ValidID(listedGame.PlaceID) || strings.TrimSpace(listedGame.Name) == "" {
			continue
		}
		seen[listedGame.UniverseID] = true
		place := games.Place{PlaceID: listedGame.PlaceID, UniverseID: listedGame.UniverseID, Name: listedGame.Name, CreatorName: listedGame.CreatorName, CreatorVerified: listedGame.CreatorVerified}
		if validGameCreator(listedGame.CreatorID, listedGame.CreatorType) {
			place.CreatorID, place.CreatorType = listedGame.CreatorID, listedGame.CreatorType
		}
		recommendations = append(recommendations, games.RecommendedGame{
			Place: place, Playing: max(listedGame.PlayerCount, 0),
			UpVotes: max(listedGame.TotalUpVotes, 0), DownVotes: max(listedGame.TotalDownVotes, 0),
		})
		universeIDs = append(universeIDs, listedGame.UniverseID)
	}
	if len(recommendations) == 0 {
		return recommendations, nil
	}
	return recommendations, service.addRecommendedGameIcons(ctx, recommendations, universeIDs)
}

// addRecommendedGameIcons adds the icons of the games and saves their places
// in the cache. A failed read leaves the icons empty, and only a canceled
// context returns an error.
func (service *Games) addRecommendedGameIcons(ctx context.Context, recommendations []games.RecommendedGame, universeIDs []int64) error {
	icons, err := service.icons(ctx, "/v1/games/icons", url.Values{"universeIds": {gameIDs(universeIDs)}})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		// The games still list without their icons, which the frontend shows
		// with a fallback icon.
		service.logger.WarnContext(ctx, "game icons unavailable", "operation", "game-recommendations", "error", err)
	}
	for index := range recommendations {
		recommendations[index].Place.IconURL = icons[recommendations[index].Place.UniverseID]
		service.cache.SavePlace(ctx, recommendations[index].Place)
	}
	return nil
}

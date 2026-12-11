package services

import (
	"context"
	"net/url"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
)

// CreatorStats sums the visits and the players of the public games of a user
// or a group, as RoValra shows them on a profile. creatorType is "User" or
// "Group". It counts up to maxCreatorGamesSearched games.
func (service *Games) CreatorStats(ctx context.Context, creatorType string, creatorID int64) (games.CreatorStats, error) {
	createdGames, err := service.creatorGames(ctx, creatorType, creatorID)
	if err != nil {
		return games.CreatorStats{}, err
	}
	stats := games.CreatorStats{GameCount: len(createdGames), HasMoreGames: len(createdGames) >= maxCreatorGamesSearched}
	universeIDs := make([]int64, len(createdGames))
	for index, game := range createdGames {
		stats.Visits += max(game.visits, 0)
		universeIDs[index] = game.universeID
	}
	for start := 0; start < len(universeIDs); start += gameBatchSize {
		playing, err := service.playingCount(ctx, universeIDs[start:min(start+gameBatchSize, len(universeIDs))])
		if err != nil {
			return games.CreatorStats{}, err
		}
		stats.Playing += playing
	}
	return stats, nil
}

// playingCount sums the players who are in the games now.
func (service *Games) playingCount(ctx context.Context, universeIDs []int64) (int64, error) {
	var payload struct {
		Data []struct {
			Playing int64 `json:"playing"`
		} `json:"data"`
	}
	if err := service.get(ctx, "creator-stats", "games.roblox.com", "/v1/games", url.Values{"universeIds": {gameIDs(universeIDs)}}, &payload); err != nil {
		return 0, err
	}
	var playing int64
	for _, game := range payload.Data {
		playing += max(game.Playing, 0)
	}
	return playing, nil
}

package appservice

import (
	"context"

	"github.com/sleaze5/RobloxAccountManager/internal/games"
)

func (service *Service) ListUserGames(ctx context.Context, userID int64, list games.UserGameList) ([]games.Place, error) {
	operation := "user-games-" + string(list)
	if userID <= 0 {
		return nil, gamesInputError("The user is invalid.")
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	places, err := service.games.UserGames(ctx, userID, list)
	if err != nil {
		return nil, service.gamesError(ctx, operation, err)
	}
	return places, nil
}

// GetCreatorStats sums the visits and the players of the public games of a
// user or a group.
func (service *Service) GetCreatorStats(ctx context.Context, creatorType string, creatorID int64) (games.CreatorStats, error) {
	const operation = "creator-stats"
	if creatorType != "User" && creatorType != "Group" {
		return games.CreatorStats{}, gamesInputError("The creator is invalid.")
	}
	if err := validRobloxID(creatorID); err != nil {
		return games.CreatorStats{}, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.CreatorStats{}, err
	}
	defer done()
	stats, err := service.games.CreatorStats(ctx, creatorType, creatorID)
	return stats, service.gamesError(ctx, operation, err)
}

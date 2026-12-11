package bindings

import (
	"context"

	"github.com/sleaze5/RobloxAccountManager/internal/appservice"
	"github.com/sleaze5/RobloxAccountManager/internal/games"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

func (service *Service) SearchGames(ctx context.Context, query games.SearchQuery) (games.SearchPage, error) {
	return service.core.SearchGames(ctx, query)
}

func (service *Service) GetGame(ctx context.Context, universeID, placeID int64) (games.Game, error) {
	return service.core.GetGame(ctx, universeID, placeID)
}

func (service *Service) GetGameSection(ctx context.Context, universeID, placeID int64, section games.GameSection) (games.Game, error) {
	return service.core.GetGameSection(ctx, universeID, placeID, section)
}

func (service *Service) ListGameSubplaces(ctx context.Context, universeID int64) ([]games.Place, error) {
	return service.core.ListGameSubplaces(ctx, universeID)
}

func (service *Service) GetGamePlayability(ctx context.Context, accountID, universeID int64) (*games.Playability, error) {
	return service.core.GetGamePlayability(ctx, accountID, universeID)
}

func (service *Service) GetGameSocialLinks(ctx context.Context, accountID, universeID int64) (robloxservices.GameSocialLinks, error) {
	if err := positiveID(accountID, "game-social-links"); err != nil {
		return robloxservices.GameSocialLinks{}, err
	}
	return service.core.GetGameSocialLinks(ctx, accountID, universeID)
}

func (service *Service) ListRecommendedGames(ctx context.Context, accountID, universeID int64) ([]games.RecommendedGame, error) {
	if err := positiveID(accountID, "game-recommendations"); err != nil {
		return nil, err
	}
	return service.core.ListRecommendedGames(ctx, accountID, universeID)
}

func (service *Service) ListGameServers(ctx context.Context, query games.ServerQuery) (games.ServerPage, error) {
	return service.core.ListGameServers(ctx, query)
}

func (service *Service) ListFriendsInGame(ctx context.Context, accountID, universeID int64) (games.FriendsInGame, error) {
	if err := positiveID(accountID, "friends-in-game"); err != nil {
		return games.FriendsInGame{}, err
	}
	return service.core.ListFriendsInGame(ctx, accountID, universeID)
}

func (service *Service) GetSavedAccountsGameFavorites(ctx context.Context, accountID, universeID int64) (appservice.SavedAccountsGameFavorites, error) {
	if err := validateAccountAndTargetIDs(accountID, universeID, "saved-accounts-game-favorites"); err != nil {
		return appservice.SavedAccountsGameFavorites{}, err
	}
	return service.core.GetSavedAccountsGameFavorites(ctx, accountID, universeID)
}

func (service *Service) ListRecordedGameServers(ctx context.Context, query games.RecordQuery) (games.RecordPage, error) {
	return service.core.ListRecordedGameServers(ctx, query)
}

func (service *Service) GetGameServerStats(ctx context.Context, placeID int64) (games.ServerStats, error) {
	return service.core.GetGameServerStats(ctx, placeID)
}

func (service *Service) ListServerRegions(ctx context.Context, refresh bool) ([]games.Region, error) {
	return service.core.ListServerRegions(ctx, refresh)
}

func (service *Service) SetRoValraRegion(ctx context.Context, region string) error {
	return service.core.SetRoValraRegion(ctx, region)
}

func (service *Service) ListNearbyServerRegions(ctx context.Context, placeID int64) ([]games.NearbyRegion, error) {
	return service.core.ListNearbyServerRegions(ctx, placeID)
}

func (service *Service) ListRegionServers(ctx context.Context, query games.RegionServerQuery) ([]string, error) {
	return service.core.ListRegionServers(ctx, query)
}

func (service *Service) CheckGameServerJoinable(ctx context.Context, placeID, accountID int64, serverID string) (bool, error) {
	if err := positiveID(accountID, "game-server-join-check"); err != nil {
		return false, err
	}
	return service.core.CheckGameServerJoinable(ctx, placeID, accountID, serverID)
}

func (service *Service) GetGameServerDetails(ctx context.Context, placeID, accountID int64, serverID string) (games.ServerDetails, error) {
	if err := positiveID(accountID, "game-server-details"); err != nil {
		return games.ServerDetails{}, err
	}
	return service.core.GetGameServerDetails(ctx, placeID, accountID, serverID)
}

func (service *Service) GetGamePlace(ctx context.Context, universeID, placeID int64) (games.PlaceSummary, error) {
	return service.core.GetGamePlace(ctx, universeID, placeID)
}

func (service *Service) ListBookmarks(ctx context.Context) ([]games.Place, error) {
	return service.core.ListBookmarks(ctx)
}

func (service *Service) AddBookmark(ctx context.Context, placeID int64) (games.Place, error) {
	return service.core.AddBookmark(ctx, placeID)
}

func (service *Service) SetBookmarkNickname(ctx context.Context, placeID int64, nickname string) (string, error) {
	return service.core.SetBookmarkNickname(ctx, placeID, nickname)
}

func (service *Service) ReorderBookmarks(ctx context.Context, placeIDs []int64) error {
	return service.core.ReorderBookmarks(ctx, placeIDs)
}

func (service *Service) RemoveBookmark(ctx context.Context, placeID int64) error {
	return service.core.RemoveBookmark(ctx, placeID)
}

func (service *Service) ListOwnedPrivateServers(ctx context.Context, accountID int64, cursor string) (games.OwnedPrivateServerPage, error) {
	if err := positiveID(accountID, "private-servers-owned"); err != nil {
		return games.OwnedPrivateServerPage{}, err
	}
	return service.core.ListOwnedPrivateServers(ctx, accountID, cursor)
}

func (service *Service) ListPlacePrivateServers(ctx context.Context, query games.PrivateServerQuery) (games.PrivateServerPage, error) {
	if err := positiveID(query.AccountID, "private-servers-place"); err != nil {
		return games.PrivateServerPage{}, err
	}
	return service.core.ListPlacePrivateServers(ctx, query)
}

func (service *Service) GetPrivateServer(ctx context.Context, accountID, privateServerID int64) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.GetPrivateServer(ctx, accountID, privateServerID)
}

func (service *Service) CheckPrivateServerName(ctx context.Context, accountID int64, name string) (robloxservices.TextFilter, error) {
	if err := positiveID(accountID, "private-server-name-validate"); err != nil {
		return robloxservices.TextFilter{}, err
	}
	return service.core.CheckPrivateServerName(ctx, accountID, name)
}

func (service *Service) RenamePrivateServer(ctx context.Context, accountID, privateServerID int64, name string) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server-rename"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.RenamePrivateServer(ctx, accountID, privateServerID, name)
}

func (service *Service) SetPrivateServerOption(ctx context.Context, accountID, privateServerID int64, option games.PrivateServerOption, enabled bool) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server-option"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.SetPrivateServerOption(ctx, accountID, privateServerID, option, enabled)
}

func (service *Service) ResetPrivateServerLink(ctx context.Context, accountID, privateServerID int64) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server-link-reset"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.ResetPrivateServerLink(ctx, accountID, privateServerID)
}

func (service *Service) AddPrivateServerUser(ctx context.Context, accountID, privateServerID int64, user string) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server-user-add"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.AddPrivateServerUser(ctx, accountID, privateServerID, user)
}

func (service *Service) RemovePrivateServerUser(ctx context.Context, accountID, privateServerID, userID int64) (games.PrivateServerSettings, error) {
	if err := positiveID(accountID, "private-server-user-remove"); err != nil {
		return games.PrivateServerSettings{}, err
	}
	return service.core.RemovePrivateServerUser(ctx, accountID, privateServerID, userID)
}

func (service *Service) ListRBXServersPrivateServers(ctx context.Context, placeID int64) (games.ListedPrivateServerPage, error) {
	return service.core.ListRBXServersPrivateServers(ctx, placeID)
}

func (service *Service) ResolveRBXServersLink(ctx context.Context, placeID int64, serverID string) (string, error) {
	return service.core.ResolveRBXServersLink(ctx, placeID, serverID)
}

func (service *Service) ListSavedPrivateServers(ctx context.Context, placeID int64) ([]games.SavedPrivateServer, error) {
	return service.core.ListSavedPrivateServers(ctx, placeID)
}

func (service *Service) SavePrivateServerLink(ctx context.Context, placeID, accountID int64, name, link string) (games.SavedPrivateServer, error) {
	return service.core.SavePrivateServerLink(ctx, placeID, accountID, name, link)
}

func (service *Service) RemoveSavedPrivateServer(ctx context.Context, savedPrivateServerID int64) error {
	return service.core.RemoveSavedPrivateServer(ctx, savedPrivateServerID)
}

func (service *Service) ListGameBadges(ctx context.Context, universeID int64) ([]games.Badge, error) {
	return service.core.ListGameBadges(ctx, universeID)
}

func (service *Service) ListBadgeAwards(ctx context.Context, query games.BadgeAwardQuery) ([]games.BadgeAward, error) {
	if err := positiveID(query.AccountID, "badge-awards"); err != nil {
		return nil, err
	}
	return service.core.ListBadgeAwards(ctx, query)
}

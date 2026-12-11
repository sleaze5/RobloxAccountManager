package appservice

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/integration/rovalra"
	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
	gamestore "github.com/sleaze5/RobloxAccountManager/internal/storage/games"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/vault"
)

func (service *Service) SearchGames(ctx context.Context, query games.SearchQuery) (games.SearchPage, error) {
	query.Text = strings.TrimSpace(query.Text)
	if query.Text == "" || utf8.RuneCountInString(query.Text) > 100 {
		return games.SearchPage{}, gamesInputError("Enter a game name of up to 100 characters.")
	}
	if len(query.SessionID) > 64 || len(query.PageToken) > 2048 || query.PageToken != "" && query.SessionID == "" {
		return games.SearchPage{}, gamesInputError("This search has expired. Start a new search.")
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.SearchPage{}, err
	}
	defer done()
	if universeID, ok, err := prefixedIDQuery(query.Text, "universe:", "Enter a universe ID after universe:, such as universe:13058."); ok {
		if err != nil {
			return games.SearchPage{}, err
		}
		places, _, err := service.games.UniversePlaces(ctx, universeID)
		if places == nil {
			places = []games.Place{}
		}
		return games.SearchPage{Places: places}, service.gamesError(ctx, "game-search-universe", err)
	}
	if placeID, ok, err := prefixedIDQuery(query.Text, "id:", "Enter a place ID after id:, such as id:1818."); ok {
		if err != nil {
			return games.SearchPage{}, err
		}
		page := games.SearchPage{Places: []games.Place{}}
		place, exists, err := service.games.PlaceByID(ctx, placeID)
		if exists {
			page.Places = append(page.Places, place)
		}
		return page, service.gamesError(ctx, "game-search-id", err)
	}
	page, err := service.games.Search(ctx, query)
	return page, service.gamesError(ctx, "game-search", err)
}

// ListGameSubplaces reads the places of the game other than its root place.
// UniversePlaces lists the root place first.
func (service *Service) ListGameSubplaces(ctx context.Context, universeID int64) ([]games.Place, error) {
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	places, _, err := service.games.UniversePlaces(ctx, universeID)
	if err != nil {
		return nil, service.gamesError(ctx, "game-subplaces", err)
	}
	if len(places) <= 1 {
		return []games.Place{}, nil
	}
	return places[1:], nil
}

func prefixedIDQuery(text, prefix, invalid string) (int64, bool, error) {
	if len(text) < len(prefix) || !strings.EqualFold(text[:len(prefix)], prefix) {
		return 0, false, nil
	}
	id, err := strconv.ParseInt(strings.TrimSpace(text[len(prefix):]), 10, 64)
	if err != nil || validRobloxID(id) != nil {
		return 0, true, gamesInputError(invalid)
	}
	return id, true, nil
}

func (service *Service) GetGame(ctx context.Context, universeID, placeID int64) (games.Game, error) {
	if err := validRobloxID(placeID); err != nil {
		return games.Game{}, err
	}
	if universeID != 0 {
		if err := validRobloxID(universeID); err != nil {
			return games.Game{}, err
		}
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.Game{}, err
	}
	defer done()
	if universeID == 0 {
		place, found, err := service.games.PlaceByID(ctx, placeID)
		if err != nil {
			return games.Game{}, service.gamesError(ctx, "game-details", err)
		}
		if !found {
			return games.Game{}, gamesInputError("This place is unavailable.")
		}
		universeID = place.UniverseID
	}
	game, err := service.games.Get(ctx, universeID, placeID)
	if err != nil {
		return games.Game{}, service.gamesError(ctx, "game-details", err)
	}

	service.events.send("game:metadata-changed", game.Place)
	if game.RootPlace != nil {
		service.events.send("game:metadata-changed", *game.RootPlace)
	}
	return game, nil
}

// GetGameSection reads one part of the game details that GetGame leaves out.
func (service *Service) GetGameSection(ctx context.Context, universeID, placeID int64, section games.GameSection) (games.Game, error) {
	if err := validRobloxID(placeID); err != nil {
		return games.Game{}, err
	}
	if err := validRobloxID(universeID); err != nil {
		return games.Game{}, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.Game{}, err
	}
	defer done()
	accountID, err := service.gameAccount(ctx)
	if err != nil {
		return games.Game{}, service.gamesError(ctx, "game-"+string(section), err)
	}
	game, err := service.games.Section(ctx, universeID, placeID, accountID, section)
	if err != nil {
		return games.Game{}, service.gamesError(ctx, "game-"+string(section), err)
	}
	return game, nil
}

func (service *Service) GetGamePlayability(ctx context.Context, accountID, universeID int64) (*games.Playability, error) {
	const operation = "game-playability"
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, _, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return nil, err
	}
	defer done()
	playability, err := service.games.ReadPlayability(ctx, accountID, universeID)
	return playability, service.gamesError(ctx, operation, err)
}

// GetGameSocialLinks reads the links that the game shows the account, which
// depend on the account's age.
func (service *Service) GetGameSocialLinks(ctx context.Context, accountID, universeID int64) (robloxservices.GameSocialLinks, error) {
	const operation = "game-social-links"
	if err := validRobloxID(universeID); err != nil {
		return robloxservices.GameSocialLinks{}, err
	}
	ctx, _, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return robloxservices.GameSocialLinks{}, err
	}
	defer done()
	links, err := service.games.SocialLinks(ctx, accountID, universeID)
	return links, service.gamesError(ctx, operation, err)
}

// ListRecommendedGames reads the games that Roblox recommends to the players
// of the game, as it recommends them to the account.
func (service *Service) ListRecommendedGames(ctx context.Context, accountID, universeID int64) ([]games.RecommendedGame, error) {
	const operation = "game-recommendations"
	if err := validRobloxID(universeID); err != nil {
		return nil, err
	}
	ctx, _, done, err := service.beginAccountSession(ctx, accountID, operation)
	if err != nil {
		return nil, err
	}
	defer done()
	recommendations, err := service.games.RecommendedGames(ctx, accountID, universeID)
	return recommendations, service.gamesError(ctx, operation, err)
}

func (service *Service) ListGameServers(ctx context.Context, query games.ServerQuery) (games.ServerPage, error) {
	if err := validRobloxID(query.PlaceID); err != nil {
		return games.ServerPage{}, err
	}
	switch query.Order {
	case games.ServerOrderRecommended, games.ServerOrderBestPing, games.ServerOrderMostPlayers, games.ServerOrderFewest:
	default:
		return games.ServerPage{}, gamesInputError("Select how to sort the servers.")
	}
	if query.Limit != 10 && query.Limit != 25 && query.Limit != 50 && query.Limit != 100 {
		return games.ServerPage{}, gamesInputError("Select 10, 25, 50, or 100 servers per page.")
	}
	if len(query.Cursor) > 2048 {
		return games.ServerPage{}, gamesInputError("This server page has expired. Refresh the server list.")
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.ServerPage{}, err
	}
	defer done()
	accountID, err := service.gameAccount(ctx)
	if err != nil {
		return games.ServerPage{}, service.gamesError(ctx, "game-servers", err)
	}
	page, err := service.games.Servers(ctx, query, accountID)
	if err != nil {
		return games.ServerPage{}, service.gamesError(ctx, "game-servers", err)
	}
	service.addServerRecords(ctx, query.PlaceID, page.Servers)
	service.serverObservations.record(query.PlaceID, page.Servers, time.Now())
	return page, nil
}

// GetGameServerDetails asks Roblox's join service about a server as the
// account. With the RoValra integration on, it adds where RoValra places the
// server's datacenter.
func (service *Service) GetGameServerDetails(ctx context.Context, placeID, accountID int64, serverID string) (games.ServerDetails, error) {
	if err := validRobloxID(placeID); err != nil {
		return games.ServerDetails{}, err
	}
	if !games.ValidServerID(serverID) {
		return games.ServerDetails{}, gamesInputError("The server is invalid. Refresh the server list.")
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.ServerDetails{}, err
	}
	defer done()
	details, err := service.games.ServerDetails(ctx, accountID, placeID, serverID)
	if err != nil {
		return games.ServerDetails{}, service.gamesError(ctx, "game-server-details", err)
	}
	if !service.settings.Integrations().RoValra {
		return details, nil
	}
	if details.DatacenterID > 0 {
		datacenter, found, err := service.rovalra.Datacenter(ctx, details.DatacenterID)
		switch {
		case err != nil && ctx.Err() == nil:
			service.logs.Module("integration.rovalra").WarnContext(ctx, "datacenter location unavailable", "operation", "rovalra-datacenter", "datacenter_id", details.DatacenterID, "error", err)
		case found:
			details.Datacenter = &datacenter
		}
	}
	if details.Datacenter == nil {
		details.Record = service.serverRecord(ctx, placeID, serverID)
	}
	return details, nil
}

// serverRecord returns RoValra's record of one server, or nil when RoValra
// has none or cannot be reached.
func (service *Service) serverRecord(ctx context.Context, placeID int64, serverID string) *games.ServerRecord {
	recordContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	records, err := service.rovalra.Records(recordContext, placeID, []string{serverID})
	if err != nil && ctx.Err() == nil {
		service.logs.Module("integration.rovalra").WarnContext(ctx, "server record unavailable", "operation", "rovalra-server-record", "place_id", placeID, "error", err)
	}
	record, found := records[serverID]
	if !found {
		return nil
	}
	return &record
}

func (service *Service) addServerRecords(ctx context.Context, placeID int64, servers []games.Server) {
	if !service.settings.Integrations().RoValra || len(servers) == 0 {
		return
	}
	serverIDs := make([]string, len(servers))
	for index, server := range servers {
		serverIDs[index] = server.ServerID
	}
	recordsContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	records, err := service.rovalra.Records(recordsContext, placeID, serverIDs)
	if err != nil && ctx.Err() == nil {
		service.logs.Module("integration.rovalra").WarnContext(ctx, "server records unavailable", "operation", "game-server-records", "place_id", placeID, "error", err)
	}
	for index := range servers {
		if record, ok := records[servers[index].ServerID]; ok {
			servers[index].Record = &record
		}
	}
}

func (service *Service) ListRecordedGameServers(ctx context.Context, query games.RecordQuery) (games.RecordPage, error) {
	if err := validRobloxID(query.PlaceID); err != nil {
		return games.RecordPage{}, err
	}
	if query.Order != games.RecordOrderNewest && query.Order != games.RecordOrderOldest {
		return games.RecordPage{}, gamesInputError("Select how to sort the servers.")
	}
	if query.Region != "" && (query.Order != games.RecordOrderNewest || !rovalra.ValidRegionCode(query.Region)) {
		return games.RecordPage{}, gamesInputError("Select a region from the list.")
	}
	if query.Limit != 10 && query.Limit != 50 && query.Limit != 100 {
		return games.RecordPage{}, gamesInputError("Select 10, 50, or 100 servers per page.")
	}
	if query.Cursor < 0 {
		return games.RecordPage{}, gamesInputError("This server page has expired. Refresh the server list.")
	}
	ctx, done, err := service.beginRoValra(ctx)
	if err != nil {
		return games.RecordPage{}, err
	}
	defer done()
	page, err := service.rovalra.Servers(ctx, query)
	return page, service.rovalraError(ctx, "rovalra-servers", query.PlaceID, err)
}

func (service *Service) GetGameServerStats(ctx context.Context, placeID int64) (games.ServerStats, error) {
	if err := validRobloxID(placeID); err != nil {
		return games.ServerStats{}, err
	}
	ctx, done, err := service.beginRoValra(ctx)
	if err != nil {
		return games.ServerStats{}, err
	}
	defer done()
	stats, err := service.rovalra.Stats(ctx, placeID)
	return stats, service.rovalraError(ctx, "rovalra-stats", placeID, err)
}

func (service *Service) beginRoValra(ctx context.Context) (context.Context, func(), error) {
	if !service.settings.Integrations().RoValra {
		return nil, nil, gamesInputError("Turn on the RoValra integration in Settings to use RoValra servers.")
	}
	return service.beginGames(ctx)
}

func (service *Service) rovalraError(ctx context.Context, operation string, placeID int64, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) && ctx.Err() != nil {
		return &roblox.Error{Kind: roblox.KindCanceled, Endpoint: operation, Message: "The RoValra request was canceled."}
	}
	service.logs.Module("integration.rovalra").WarnContext(ctx, "could not complete the RoValra request", "operation", operation, "place_id", placeID, "error", err)
	return &roblox.Error{Kind: roblox.KindServer, Endpoint: operation, Message: "Could not reach RoValra. Try again later.", Cause: err}
}

func (service *Service) gameAccount(ctx context.Context) (int64, error) {
	views, err := service.savedAccounts(ctx)
	if err != nil {
		return 0, err
	}
	for _, view := range views {
		if view.State == accounts.StateActive {
			return view.ID, nil
		}
	}
	return 0, nil
}

func (service *Service) GetGamePlace(ctx context.Context, universeID, placeID int64) (games.PlaceSummary, error) {
	for _, robloxID := range []int64{universeID, placeID} {
		if err := validRobloxID(robloxID); err != nil {
			return games.PlaceSummary{}, err
		}
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.PlaceSummary{}, err
	}
	defer done()
	place, err := service.games.Place(ctx, universeID, placeID)
	return place, service.gamesError(ctx, "game-place", err)
}

func (service *Service) ListBookmarks(ctx context.Context) ([]games.Place, error) {
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return nil, err
	}
	defer done()
	places, err := service.placeRepository.List(ctx)
	if err == nil {
		service.refreshBookmarkMetadata(places)
	}
	return places, service.gamesError(ctx, "bookmarks-list", err)
}

func (service *Service) AddBookmark(ctx context.Context, placeID int64) (games.Place, error) {
	if err := validRobloxID(placeID); err != nil {
		return games.Place{}, err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return games.Place{}, err
	}
	defer done()
	place, exists, err := service.games.PlaceByID(ctx, placeID)
	if err != nil {
		return games.Place{}, service.gamesError(ctx, "bookmark-add", err)
	}
	if !exists {
		return games.Place{}, gamesInputError("This place is private, deleted, or unavailable.")
	}
	if err := service.placeRepository.Save(ctx, place); err != nil {
		return games.Place{}, service.gamesError(ctx, "bookmark-add", err)
	}
	return place, nil
}

func (service *Service) SetBookmarkNickname(ctx context.Context, placeID int64, nickname string) (string, error) {
	if err := validRobloxID(placeID); err != nil {
		return "", err
	}
	nickname = strings.TrimSpace(nickname)
	if utf8.RuneCountInString(nickname) > games.MaxBookmarkNicknameLength || strings.ContainsFunc(nickname, unicode.IsControl) {
		return "", gamesInputError("Enter a nickname of up to 50 characters.")
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return "", err
	}
	defer done()
	if err := service.placeRepository.SetNickname(ctx, placeID, nickname); errors.Is(err, gamestore.ErrNotBookmarked) {
		return "", gamesInputError("This place is no longer bookmarked.")
	} else if err != nil {
		return "", service.gamesError(ctx, "bookmark-nickname", err)
	}
	return nickname, nil
}

func (service *Service) ReorderBookmarks(ctx context.Context, placeIDs []int64) error {
	seen := make(map[int64]bool, len(placeIDs))
	for _, placeID := range placeIDs {
		if err := validRobloxID(placeID); err != nil {
			return err
		}
		if seen[placeID] {
			return gamesInputError("The bookmark order is invalid.")
		}
		seen[placeID] = true
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return err
	}
	defer done()
	if err := service.placeRepository.Reorder(ctx, placeIDs); errors.Is(err, gamestore.ErrNotBookmarked) {
		return gamesInputError("The bookmarks changed during the reorder. Try again.")
	} else if err != nil {
		return service.gamesError(ctx, "bookmarks-reorder", err)
	}
	return nil
}

func (service *Service) RemoveBookmark(ctx context.Context, placeID int64) error {
	if err := validRobloxID(placeID); err != nil {
		return err
	}
	ctx, done, err := service.beginGames(ctx)
	if err != nil {
		return err
	}
	defer done()
	return service.gamesError(ctx, "bookmark-remove", service.placeRepository.Remove(ctx, placeID))
}

func (service *Service) beginGames(parent context.Context) (context.Context, func(), error) {
	service.mutex.Lock()
	unlocked := service.gamesContext
	service.mutex.Unlock()
	if unlocked == nil || unlocked.Err() != nil || !service.vault.Unlocked() {
		return nil, nil, mapRepositoryError(vault.ErrLocked)
	}
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	ctx = logging.StartOperation(ctx, "games")
	stop := context.AfterFunc(unlocked, cancel)
	return ctx, func() { stop(); cancel() }, nil
}

func (service *Service) stopGames() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	if service.gamesCancel != nil {
		service.gamesCancel()
	}
	service.gamesContext, service.gamesCancel = nil, nil
}

func (service *Service) gamesError(ctx context.Context, operation string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, vault.ErrLocked) {
		return mapRepositoryError(err)
	}
	if errors.Is(err, context.Canceled) {
		return &roblox.Error{Kind: roblox.KindCanceled, Endpoint: operation, Message: "The game request was canceled."}
	}
	logger := service.logs.Module("application.games")
	logger.WarnContext(ctx, "could not complete the game request", "operation", operation, "error", err)
	if _, ok := errors.AsType[*roblox.Error](err); ok {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &roblox.Error{Kind: roblox.KindTimeout, Endpoint: operation, Message: "The game request timed out. Try again."}
	}
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: operation, Message: "Could not complete the game request. Try again.", Cause: err}
}

func validRobloxID(robloxID int64) error {
	if !games.ValidID(robloxID) {
		return gamesInputError("The ID is invalid.")
	}
	return nil
}

func gamesInputError(message string) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "games", Message: message}
}

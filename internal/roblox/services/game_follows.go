package services

import (
	"context"
	"net/http"
	"strconv"
)

// GameFollowStatus tells whether the account follows a game, which makes
// Roblox notify it of updates to the game, and whether it may follow it.
type GameFollowStatus struct {
	IsFollowing bool `json:"isFollowing"`
	// CanFollow is false when the account follows as many games as Roblox
	// allows.
	CanFollow bool `json:"canFollow"`
}

func gameFollowAddress(robloxUserID, universeID int64, suffix string) string {
	return "https://followings.roblox.com/v1/users/" + strconv.FormatInt(robloxUserID, 10) + "/universes/" + strconv.FormatInt(universeID, 10) + suffix
}

// GameFollowStatus reads whether the account follows the game. Roblox calls a
// game a universe here. Verified on 2026-12-11.
func (service *Users) GameFollowStatus(ctx context.Context, accountID, version, robloxUserID, universeID int64) (GameFollowStatus, error) {
	const endpoint = "game-follow"
	var payload struct {
		UniverseID  int64 `json:"UniverseId"`
		IsFollowing *bool `json:"IsFollowing"`
		CanFollow   *bool `json:"CanFollow"`
	}
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, gameFollowAddress(robloxUserID, universeID, "/status"), &payload); err != nil {
		return GameFollowStatus{}, err
	}
	if payload.UniverseID != universeID || payload.IsFollowing == nil || payload.CanFollow == nil {
		return GameFollowStatus{}, invalidGameAction(endpoint)
	}
	return GameFollowStatus{IsFollowing: *payload.IsFollowing, CanFollow: *payload.CanFollow}, nil
}

// SetGameFollow follows or unfollows the game, as the Follow button of the
// Roblox website does.
func (service *Users) SetGameFollow(ctx context.Context, accountID, version, robloxUserID, universeID int64, isFollowing bool) error {
	method := http.MethodDelete
	if isFollowing {
		method = http.MethodPost
	}
	_, err := service.writeAccount(ctx, accountID, version, "game-follow-update", method, gameFollowAddress(robloxUserID, universeID, ""), nil)
	return err
}

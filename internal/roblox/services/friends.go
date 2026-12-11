package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	friendsPageSize        = 50
	maxFriendsPages        = 40
	friendRequestsPageSize = 50
	followsPageSize        = 50
	userSearchPageSize     = 25
	nicknameBatchSize      = 100
)

type FriendRequest struct {
	UserID           int64
	SentAt           time.Time
	OriginSourceType string
	FriendsInCommon  []string
}

// Shape verified against signed-in responses on 2026-11-01. The older
// /friends endpoint returns empty names, so names come from Users.Names.
func (service *Users) FriendIDs(ctx context.Context, accountID, version, userID int64) ([]int64, error) {
	return service.findFriendIDs(ctx, accountID, version, userID, "friends", "")
}

// TrustedFriendIDs reads the account's own trusted friends. Roblox rejects the
// request for any other user. Shape verified on 2026-11-09.
func (service *Users) TrustedFriendIDs(ctx context.Context, accountID, version, selfID int64) ([]int64, error) {
	return service.findFriendIDs(ctx, accountID, version, selfID, "trusted-friends", "FindTrustedFriends")
}

func (service *Users) findFriendIDs(ctx context.Context, accountID, version, userID int64, endpoint, findFriendsType string) ([]int64, error) {
	friendIDs := []int64{}
	seen := map[int64]bool{}
	err := readCursorPages(endpoint, maxFriendsPages, "Roblox returned too many friends to list.", func(cursor string) (string, error) {
		var payload struct {
			PageItems *[]struct {
				ID int64 `json:"id"`
			} `json:"PageItems"`
			NextCursor *string `json:"NextCursor"`
		}
		query := url.Values{"limit": {strconv.Itoa(friendsPageSize)}}
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		if findFriendsType != "" {
			query.Set("findFriendsType", findFriendsType)
		}
		address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/friends/find?" + query.Encode()
		if err := service.readAccountDetails(ctx, accountID, version, endpoint, address, &payload); err != nil {
			return "", err
		}
		if payload.PageItems == nil {
			return "", invalidProfileDetails(endpoint)
		}
		for _, friend := range *payload.PageItems {
			if friend.ID > 0 && !seen[friend.ID] {
				seen[friend.ID] = true
				friendIDs = append(friendIDs, friend.ID)
			}
		}
		if payload.NextCursor == nil {
			return "", nil
		}
		return *payload.NextCursor, nil
	})
	if err != nil {
		return nil, err
	}
	return friendIDs, nil
}

func (service *Users) FriendRequestCount(ctx context.Context, accountID, version int64) (*int64, error) {
	count, err := service.readCount(ctx, accountID, version, "friend-request-count", "https://friends.roblox.com/v1/user/friend-requests/count")
	if err != nil {
		return nil, err
	}
	return &count, nil
}

func (service *Users) FriendRequests(ctx context.Context, accountID, version int64, cursor string) ([]FriendRequest, string, error) {
	var payload struct {
		Data *[]struct {
			ID            int64 `json:"id"`
			FriendRequest struct {
				SentAt           string `json:"sentAt"`
				OriginSourceType string `json:"originSourceType"`
			} `json:"friendRequest"`
			// Roblox calls friends in common mutual friends.
			FriendsInCommonList []string `json:"mutualFriendsList"`
		} `json:"data"`
		NextPageCursor *string `json:"nextPageCursor"`
	}
	query := url.Values{"limit": {strconv.Itoa(friendRequestsPageSize)}}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if err := service.readAccountDetails(ctx, accountID, version, "friend-requests", "https://friends.roblox.com/v1/my/friends/requests?"+query.Encode(), &payload); err != nil {
		return nil, "", err
	}
	if payload.Data == nil || len(*payload.Data) > friendRequestsPageSize {
		return nil, "", invalidProfileDetails("friend-requests")
	}
	requests := make([]FriendRequest, 0, len(*payload.Data))
	for _, requester := range *payload.Data {
		if requester.ID <= 0 {
			return nil, "", invalidProfileDetails("friend-requests")
		}
		request := FriendRequest{UserID: requester.ID, OriginSourceType: strings.TrimSpace(requester.FriendRequest.OriginSourceType), FriendsInCommon: []string{}}
		if sentAt, err := time.Parse(time.RFC3339, strings.TrimSpace(requester.FriendRequest.SentAt)); err == nil {
			request.SentAt = sentAt.UTC()
		}
		for _, name := range requester.FriendsInCommonList {
			if name = strings.TrimSpace(name); name != "" && len(name) <= 64 {
				request.FriendsInCommon = append(request.FriendsInCommon, name)
			}
		}
		requests = append(requests, request)
	}
	next := ""
	if payload.NextPageCursor != nil {
		next = *payload.NextPageCursor
	}
	return requests, next, nil
}

func (service *Users) AcceptFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	return service.friendAction(ctx, accountID, version, userID, "friend-request-accept", "accept-friend-request", false)
}

func (service *Users) DeclineFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	return service.friendAction(ctx, accountID, version, userID, "friend-request-decline", "decline-friend-request", false)
}

// RemoveFriend removes a friend, or cancels an outgoing friend request.
// Roblox uses the same request for both, as RoSeal does. Roblox calls this
// request unfriend.
func (service *Users) RemoveFriend(ctx context.Context, accountID, version, userID int64) error {
	return service.friendAction(ctx, accountID, version, userID, "friend-remove", "unfriend", false)
}

func (service *Users) SendFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/request-friendship"
	response, err := service.writeAccount(ctx, accountID, version, "friend-request-send", http.MethodPost, address, map[string]int{"friendshipOriginSourceType": 0})
	if err != nil {
		return err
	}
	return validateSocialActionResponse("friend-request-send", response, true)
}

func (service *Users) SendTrustedFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	return service.trustedFriendAction(ctx, accountID, version, userID, "trusted-friend-request-send", "send-trusted-friend-request")
}

func (service *Users) AcceptTrustedFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	return service.trustedFriendAction(ctx, accountID, version, userID, "trusted-friend-request-accept", "accept-trusted-friend-request")
}

// DeclineTrustedFriendRequest ignores a trusted friend request that the user sent.
func (service *Users) DeclineTrustedFriendRequest(ctx context.Context, accountID, version, userID int64) error {
	return service.trustedFriendAction(ctx, accountID, version, userID, "trusted-friend-request-decline", "ignore-trusted-friend-request")
}

// RemoveTrustedFriend ends a trusted friendship, or cancels a trusted friend
// request that the account sent. Roblox uses the same request for both.
func (service *Users) RemoveTrustedFriend(ctx context.Context, accountID, version, userID int64) error {
	return service.trustedFriendAction(ctx, accountID, version, userID, "trusted-friend-remove", "remove-trusted-friend")
}

func (service *Users) trustedFriendAction(ctx context.Context, accountID, version, userID int64, endpoint, action string) error {
	address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/" + action
	_, err := service.writeAccount(ctx, accountID, version, endpoint, http.MethodPost, address, struct{}{})
	return err
}

func (service *Users) friendAction(ctx context.Context, accountID, version, userID int64, endpoint, action string, requiresSuccess bool) error {
	address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/" + action
	response, err := service.writeAccount(ctx, accountID, version, endpoint, http.MethodPost, address, nil)
	if err != nil {
		return err
	}
	return validateSocialActionResponse(endpoint, response, requiresSuccess)
}

func validateSocialActionResponse(endpoint string, response *roblox.Response, requiresSuccess bool) error {
	if !requiresSuccess && strings.TrimSpace(string(response.Body)) == "" {
		return nil
	}
	unconfirmed := &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Status: response.Status, Message: "Roblox did not confirm the action. Refresh to check its status."}
	var payload *struct {
		Success           *bool `json:"success"`
		IsCaptchaRequired *bool `json:"isCaptchaRequired"`
	}
	if err := json.Unmarshal(response.Body, &payload); err != nil {
		unconfirmed.Cause = err
		return unconfirmed
	}
	if payload == nil {
		return unconfirmed
	}
	if payload.IsCaptchaRequired != nil && *payload.IsCaptchaRequired {
		return &roblox.Error{Kind: roblox.KindChallengeRequired, Endpoint: endpoint, Status: response.Status, Message: roblox.CaptchaRequiredMessage}
	}
	if payload.Success == nil {
		if !requiresSuccess {
			return nil
		}
		return unconfirmed
	}
	if !*payload.Success {
		return &roblox.Error{Kind: roblox.KindForbidden, Endpoint: endpoint, Status: response.Status, Message: "Roblox did not complete the action. Open this account in the browser to check its status."}
	}
	return nil
}

type FriendStatus string

const (
	FriendStatusNone            FriendStatus = "none"
	FriendStatusFriends         FriendStatus = "friends"
	FriendStatusRequestSent     FriendStatus = "requestSent"
	FriendStatusRequestReceived FriendStatus = "requestReceived"
)

// FriendStatus reads how the account is connected to another user. Roblox
// only answers for the signed-in user, so selfID must be the account's user.
func (service *Users) FriendStatus(ctx context.Context, accountID, version, selfID, userID int64) (FriendStatus, error) {
	var payload struct {
		Data *[]struct {
			ID     int64  `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(selfID, 10) + "/friends/statuses?userIds=" + strconv.FormatInt(userID, 10)
	if err := service.readAccountDetails(ctx, accountID, version, "friend-status", address, &payload); err != nil {
		return "", err
	}
	if payload.Data == nil {
		return "", invalidProfileDetails("friend-status")
	}
	for _, friend := range *payload.Data {
		if friend.ID != userID {
			continue
		}
		switch friend.Status {
		case "Friends":
			return FriendStatusFriends, nil
		case "RequestSent":
			return FriendStatusRequestSent, nil
		case "RequestReceived":
			return FriendStatusRequestReceived, nil
		default:
			return FriendStatusNone, nil
		}
	}
	return "", invalidProfileDetails("friend-status")
}

// RobloxBadge is a badge that Roblox itself awards, such as Veteran or
// Friendship, as opposed to a badge of a game.
type RobloxBadge struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type RobloxBadges struct {
	Badges []RobloxBadge `json:"badges"`
	// IsHiddenByRoblox reports that Roblox left the badges out of the profile.
	IsHiddenByRoblox bool `json:"isHiddenByRoblox"`
}

const profileComponentsURL = "https://apis.roblox.com/profile-platform-api/v1/profiles/get"

// RobloxBadges reads the Roblox badges from the profile platform API, which the
// Roblox profile page reads, as RoSeal and RoValra read them. Roblox disabled
// the accountinformation endpoint for them, and on 2026-11-22 it left the
// RobloxBadges component out of every profile, so the shape of a badge comes
// from RoSeal. The API answers without components unless the request comes
// from the Roblox website origin, which the client sends with a CSRF request.
func (service *Users) RobloxBadges(ctx context.Context, accountID, version, userID int64) (RobloxBadges, error) {
	const endpoint = "profile-roblox-badges"
	profileID := strconv.FormatInt(userID, 10)
	request := map[string]any{
		"profileType": "User",
		"profileId":   profileID,
		"components":  []map[string]string{{"component": "RobloxBadges"}},
	}
	var payload struct {
		ProfileID  string `json:"profileId"`
		Components *struct {
			RobloxBadges *struct {
				RobloxBadgeList []struct {
					Type struct {
						Value       string `json:"value"`
						Description string `json:"description"`
					} `json:"type"`
				} `json:"robloxBadgeList"`
			} `json:"RobloxBadges"`
		} `json:"components"`
	}
	if err := service.postRead(ctx, accountID, version, endpoint, profileComponentsURL, request, &payload); err != nil {
		return RobloxBadges{}, err
	}
	if payload.Components == nil || payload.ProfileID != profileID {
		return RobloxBadges{}, invalidProfileDetails(endpoint)
	}
	if payload.Components.RobloxBadges == nil {
		return RobloxBadges{Badges: []RobloxBadge{}, IsHiddenByRoblox: true}, nil
	}
	badges := make([]RobloxBadge, 0, len(payload.Components.RobloxBadges.RobloxBadgeList))
	for _, listedBadge := range payload.Components.RobloxBadges.RobloxBadgeList {
		if name := boundedText(listedBadge.Type.Value, maxBadgeNameLength); name != "" {
			badges = append(badges, RobloxBadge{Name: name, Description: boundedText(listedBadge.Type.Description, maxBadgeDescriptionLength)})
		}
	}
	return RobloxBadges{Badges: badges}, nil
}

// ProfileHeader is what the header of the Roblox profile page shows beyond
// the counts. HiddenCounts names the counts that Roblox hides on the profile,
// such as "friends", which the friends API still reports as 0.
type ProfileHeader struct {
	IsRobloxAdmin bool     `json:"isRobloxAdmin"`
	HiddenCounts  []string `json:"hiddenCounts"`
}

// ProfileHeader reads the UserProfileHeader component of the profile platform
// API, as RobloxBadges reads its component.
func (service *Users) ProfileHeader(ctx context.Context, accountID, version, userID int64) (ProfileHeader, error) {
	const endpoint = "profile-header"
	profileID := strconv.FormatInt(userID, 10)
	request := map[string]any{
		"profileType": "User",
		"profileId":   profileID,
		"components":  []map[string]string{{"component": "UserProfileHeader"}},
	}
	var payload struct {
		ProfileID  string `json:"profileId"`
		Components *struct {
			UserProfileHeader *struct {
				IsRobloxAdmin bool `json:"isRobloxAdmin"`
				Counts        *struct {
					IsFriendsCountEnabled    bool `json:"isFriendsCountEnabled"`
					IsFollowersCountEnabled  bool `json:"isFollowersCountEnabled"`
					IsFollowingsCountEnabled bool `json:"isFollowingsCountEnabled"`
				} `json:"counts"`
			} `json:"UserProfileHeader"`
		} `json:"components"`
	}
	if err := service.postRead(ctx, accountID, version, endpoint, profileComponentsURL, request, &payload); err != nil {
		return ProfileHeader{}, err
	}
	if payload.Components == nil || payload.ProfileID != profileID || payload.Components.UserProfileHeader == nil || payload.Components.UserProfileHeader.Counts == nil {
		return ProfileHeader{}, invalidProfileDetails(endpoint)
	}
	header, counts := payload.Components.UserProfileHeader, payload.Components.UserProfileHeader.Counts
	hidden := []string{}
	for _, count := range []struct {
		name    string
		enabled bool
	}{{"friends", counts.IsFriendsCountEnabled}, {"followers", counts.IsFollowersCountEnabled}, {"following", counts.IsFollowingsCountEnabled}} {
		if !count.enabled {
			hidden = append(hidden, count.name)
		}
	}
	return ProfileHeader{IsRobloxAdmin: header.IsRobloxAdmin, HiddenCounts: hidden}, nil
}

func (service *Users) Premium(ctx context.Context, accountID, version, userID int64) (*bool, error) {
	var isPremium *bool
	address := "https://premiumfeatures.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/validate-membership"
	err := service.readAccountDetails(ctx, accountID, version, "friend-premium", address, &isPremium)
	if err == nil && isPremium == nil {
		err = invalidProfileDetails("friend-premium")
	}
	return isPremium, err
}

// RobloxPlus reads whether the user has Roblox Plus, which the user profile
// API calls a Roblox subscription. Verified on 2026-12-11.
func (service *Users) RobloxPlus(ctx context.Context, accountID, version, userID int64) (*bool, error) {
	const endpoint = "friend-roblox-plus"
	var payload struct {
		ProfileDetails []struct {
			UserID                int64 `json:"userId"`
			HasRobloxSubscription *bool `json:"hasRobloxSubscription"`
		} `json:"profileDetails"`
	}
	request := map[string]any{"userIds": []int64{userID}, "fields": []string{"hasRobloxSubscription"}}
	if err := service.postRead(ctx, accountID, version, endpoint, "https://apis.roblox.com/user-profile-api/v1/user/profiles/get-profiles", request, &payload); err != nil {
		return nil, err
	}
	for _, profile := range payload.ProfileDetails {
		if profile.UserID == userID && profile.HasRobloxSubscription != nil {
			return profile.HasRobloxSubscription, nil
		}
	}
	return nil, invalidProfileDetails(endpoint)
}

func (service *Users) InventoryVisible(ctx context.Context, accountID, version, userID int64) (*bool, error) {
	var payload struct {
		CanView *bool `json:"canView"`
	}
	address := "https://inventory.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/can-view-inventory"
	err := service.readAccountDetails(ctx, accountID, version, "friend-inventory", address, &payload)
	if err == nil && payload.CanView == nil {
		err = invalidProfileDetails("friend-inventory")
	}
	return payload.CanView, err
}

// Follows reads one page of a user's followers or followings, newest first.
func (service *Users) Follows(ctx context.Context, accountID, version, userID int64, counter, cursor string) ([]int64, string, error) {
	switch counter {
	case "followers", "followings":
	default:
		return nil, "", invalidProfileDetails("follows")
	}
	query := url.Values{"limit": {strconv.Itoa(followsPageSize)}, "sortOrder": {"Desc"}}
	address := "https://friends.roblox.com/v1/users/" + strconv.FormatInt(userID, 10) + "/" + counter
	return service.userIDPage(ctx, accountID, version, "social-"+counter, address, query, cursor, followsPageSize)
}

// SearchUsers reads one page of Roblox users whose username or display name
// matches the keyword. Roblox rejects keywords shorter than 3 characters.
func (service *Users) SearchUsers(ctx context.Context, accountID, version int64, keyword, cursor string) ([]int64, string, error) {
	query := url.Values{"keyword": {keyword}, "limit": {strconv.Itoa(userSearchPageSize)}}
	return service.userIDPage(ctx, accountID, version, "user-search", "https://users.roblox.com/v1/users/search", query, cursor, userSearchPageSize)
}

func (service *Users) userIDPage(ctx context.Context, accountID, version int64, endpoint, address string, query url.Values, cursor string, limit int) ([]int64, string, error) {
	var payload struct {
		Data *[]struct {
			ID int64 `json:"id"`
		} `json:"data"`
		NextPageCursor *string `json:"nextPageCursor"`
	}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if err := service.readAccountDetails(ctx, accountID, version, endpoint, address+"?"+query.Encode(), &payload); err != nil {
		return nil, "", err
	}
	if payload.Data == nil || len(*payload.Data) > limit {
		return nil, "", invalidProfileDetails(endpoint)
	}
	userIDs := make([]int64, 0, len(*payload.Data))
	for _, user := range *payload.Data {
		if user.ID > 0 {
			userIDs = append(userIDs, user.ID)
		}
	}
	next := ""
	if payload.NextPageCursor != nil {
		next = *payload.NextPageCursor
	}
	return userIDs, next, nil
}

type FollowState struct {
	Following  bool
	FollowedBy bool
}

// FollowState reads whether the account follows the user and whether the user
// follows the account.
func (service *Users) FollowState(ctx context.Context, accountID, version, userID int64) (FollowState, error) {
	var followingResponse struct {
		Followings *[]struct {
			UserID      int64 `json:"userId"`
			IsFollowing bool  `json:"isFollowing"`
			IsFollowed  bool  `json:"isFollowed"`
		} `json:"followings"`
	}
	payload := map[string][]int64{"targetUserIds": {userID}}
	if err := service.postRead(ctx, accountID, version, "follow-state", "https://friends.roblox.com/v1/user/following-exists", payload, &followingResponse); err != nil {
		return FollowState{}, err
	}
	if followingResponse.Followings == nil {
		return FollowState{}, invalidProfileDetails("follow-state")
	}
	for _, following := range *followingResponse.Followings {
		if following.UserID == userID {
			return FollowState{Following: following.IsFollowing, FollowedBy: following.IsFollowed}, nil
		}
	}
	return FollowState{}, invalidProfileDetails("follow-state")
}

type TrustedStatus string

const (
	TrustedStatusNone            TrustedStatus = "none"
	TrustedStatusTrusted         TrustedStatus = "trusted"
	TrustedStatusRequestSent     TrustedStatus = "requestSent"
	TrustedStatusRequestReceived TrustedStatus = "requestReceived"
)

func (service *Users) TrustedStatus(ctx context.Context, accountID, version, userID int64) (TrustedStatus, error) {
	var payload struct {
		Status *string `json:"status"`
	}
	address := "https://friends.roblox.com/v1/my/trusted-friends/" + strconv.FormatInt(userID, 10) + "/status"
	if err := service.readAccountDetails(ctx, accountID, version, "trusted-friend-status", address, &payload); err != nil {
		return "", err
	}
	if payload.Status == nil {
		return "", invalidProfileDetails("trusted-friend-status")
	}
	switch *payload.Status {
	case "TrustedFriends":
		return TrustedStatusTrusted, nil
	case "RequestSent":
		return TrustedStatusRequestSent, nil
	case "RequestReceived":
		return TrustedStatusRequestReceived, nil
	default:
		return TrustedStatusNone, nil
	}
}

// Nicknames reads the private names the account gave to users. Users without
// a nickname are omitted.
func (service *Users) Nicknames(ctx context.Context, accountID, version int64, userIDs []int64) (map[int64]string, error) {
	nicknames := map[int64]string{}
	for batch := range slices.Chunk(userIDs, nicknameBatchSize) {
		var tagsResponse *[]struct {
			TargetUserID  int64  `json:"targetUserId"`
			TargetUserTag string `json:"targetUserTag"`
		}
		payload := map[string][]int64{"targetUserIds": batch}
		if err := service.postRead(ctx, accountID, version, "nicknames", "https://contacts.roblox.com/v1/user/get-tags", payload, &tagsResponse); err != nil {
			return nil, err
		}
		if tagsResponse == nil {
			return nil, invalidProfileDetails("nicknames")
		}
		for _, nickname := range *tagsResponse {
			if tag := strings.TrimSpace(nickname.TargetUserTag); nickname.TargetUserID > 0 && tag != "" {
				nicknames[nickname.TargetUserID] = tag
			}
		}
	}
	return nicknames, nil
}

// SetNickname saves the private name the account shows for the user. An empty
// nickname removes it.
func (service *Users) SetNickname(ctx context.Context, accountID, version, userID int64, nickname string) error {
	response, err := service.writeAccount(ctx, accountID, version, "nickname-update", http.MethodPost, "https://contacts.roblox.com/v1/user/tag", map[string]any{"targetUserId": userID, "userTag": nickname})
	if err != nil {
		return err
	}
	var payload struct {
		Status string `json:"status"`
	}
	if json.Unmarshal(response.Body, &payload) != nil || !strings.EqualFold(payload.Status, "Success") {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "nickname-update", Status: response.Status, Message: "Roblox did not save the nickname. Try a different one."}
	}
	return nil
}

func (service *Users) Follow(ctx context.Context, accountID, version, userID int64) error {
	return service.friendAction(ctx, accountID, version, userID, "follow", "follow", true)
}

func (service *Users) Unfollow(ctx context.Context, accountID, version, userID int64) error {
	return service.friendAction(ctx, accountID, version, userID, "unfollow", "unfollow", false)
}

func (service *Users) postRead(ctx context.Context, accountID, version int64, endpoint, address string, payload, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Could not send the request to Roblox. Try again.", Cause: err}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	endpointURL, _ := url.Parse(address)
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint: endpoint, AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, Method: http.MethodPost, URL: endpointURL, Body: body,
		ContentType: "application/json", RequiresCSRF: true, MaxResponseSize: 64 << 10,
		Retry: roblox.RetryPolicy{MaxAttempts: 2, Idempotent: true, RetryServerErrors: true, RetryRateLimit: true},
	})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(response.Body, target); err != nil {
		return invalidProfileDetails(endpoint)
	}
	return nil
}

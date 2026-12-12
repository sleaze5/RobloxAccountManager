package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/caches"
)

var ErrUsernameNotFound = errors.New("username not found")

type UserView struct {
	UserID           int64  `json:"userId"`
	Username         string `json:"username"`
	DisplayName      string `json:"displayName"`
	HasVerifiedBadge bool   `json:"hasVerifiedBadge"`
}

type Users struct {
	client        *roblox.Client
	authenticated *url.URL
	profiles      *url.URL
	cache         *caches.Store
	// keptJoinabilityByAccountUser holds the recent answers of
	// UserJoinability. joinabilityMutex guards it.
	joinabilityMutex             sync.Mutex
	keptJoinabilityByAccountUser map[accountUser]keptUserJoinability
}

func NewUsers(client *roblox.Client, cache *caches.Store) *Users {
	authenticated, _ := url.Parse(roblox.AuthenticatedUserURL)
	profiles, _ := url.Parse("https://users.roblox.com/v1/users/")
	return &Users{
		client: client, authenticated: authenticated, profiles: profiles, cache: cache,
		keptJoinabilityByAccountUser: map[accountUser]keptUserJoinability{},
	}
}

func (service *Users) ValidateCookie(ctx context.Context, cookie, browserID string) (roblox.CookieValidation, error) {
	validation, err := service.client.ValidateCookie(ctx, cookie, browserID)
	if err != nil {
		return roblox.CookieValidation{}, err
	}
	validation.Identity, err = service.Profile(ctx, validation.Identity.RobloxUserID)
	if err == nil && validation.Moderation != nil {
		service.cache.SaveModeration(ctx, validation.Identity.RobloxUserID, *validation.Moderation)
	}
	return validation, err
}

func (service *Users) Authenticated(ctx context.Context, accountID, version int64) (accounts.Identity, int64, error) {
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint:               "authenticated-user",
		CanUseModeratedSession: true,
		AccountID:              accountID,
		ExpectedSecretVersion:  version,
		Authenticated:          true,
		Method:                 http.MethodGet,
		URL:                    service.authenticated,
		MaxResponseSize:        256 << 10,
		Retry: roblox.RetryPolicy{
			MaxAttempts:       3,
			RetryServerErrors: true,
			RetryRateLimit:    true,
		},
	})
	if err != nil {
		return accounts.Identity{}, 0, err
	}
	identity, ok := roblox.DecodeAuthenticatedUser(response.Body)
	if !ok {
		return accounts.Identity{}, 0, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "authenticated-user", Status: response.Status, Message: "Could not load the account details. Try again later.", Cause: errors.New("invalid authenticated-user response")}
	}
	profile, err := service.Profile(ctx, identity.RobloxUserID)
	if err != nil {
		return accounts.Identity{}, 0, err
	}
	return profile, max(version, response.RotatedSecretVersion), nil
}

func (service *Users) Profile(ctx context.Context, userID int64) (accounts.Identity, error) {
	if userID <= 0 {
		return accounts.Identity{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "user-profile", Message: "The Roblox user ID is invalid."}
	}
	endpoint := *service.profiles
	endpoint.Path += strconv.FormatInt(userID, 10)
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint:        "user-profile",
		Method:          http.MethodGet,
		URL:             &endpoint,
		MaxResponseSize: 256 << 10,
		Retry: roblox.RetryPolicy{
			MaxAttempts:       3,
			RetryServerErrors: true,
			RetryRateLimit:    true,
		},
	})
	if err != nil {
		return accounts.Identity{}, err
	}
	var profile struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		DisplayName string `json:"displayName"`
		Created     string `json:"created"`
	}
	if err := json.Unmarshal(response.Body, &profile); err != nil {
		return accounts.Identity{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "user-profile", Status: response.Status, Message: "Could not load the account details. Try again later.", Cause: err}
	}
	createdAt, parseError := time.Parse(time.RFC3339, strings.TrimSpace(profile.Created))
	if parseError != nil || profile.ID != userID || strings.TrimSpace(profile.Name) == "" {
		return accounts.Identity{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "user-profile", Status: response.Status, Message: "Could not load the account details. Try again later.", Cause: parseError}
	}
	return accounts.Identity{RobloxUserID: profile.ID, Username: profile.Name, DisplayName: profile.DisplayName, CreatedAt: createdAt.UTC()}, nil
}

// UserIDFromUsername finds the user with exactly the username. A banned user
// is found only with isBannedUserIncluded.
func (service *Users) UserIDFromUsername(ctx context.Context, username string, isBannedUserIncluded bool) (int64, error) {
	body, err := json.Marshal(struct {
		Usernames          []string `json:"usernames"`
		ExcludeBannedUsers bool     `json:"excludeBannedUsers"`
	}{Usernames: []string{username}, ExcludeBannedUsers: !isBannedUserIncluded})
	if err != nil {
		return 0, fmt.Errorf("encode username lookup: %w", err)
	}
	endpoint, _ := url.Parse("https://users.roblox.com/v1/usernames/users")
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint: "username-lookup", Method: http.MethodPost, URL: endpoint,
		Body: body, ContentType: "application/json", MaxResponseSize: 256 << 10,
		Retry: roblox.RetryPolicy{MaxAttempts: 3, Idempotent: true, RetryServerErrors: true, RetryRateLimit: true},
	})
	if err != nil {
		return 0, err
	}
	var payload struct {
		Data []struct {
			ID                int64  `json:"id"`
			RequestedUsername string `json:"requestedUsername"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body, &payload); err != nil {
		return 0, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "username-lookup", Message: "Could not find the user. Try again later.", Cause: err}
	}
	if len(payload.Data) != 1 || payload.Data[0].ID <= 0 || !strings.EqualFold(payload.Data[0].RequestedUsername, username) {
		return 0, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "username-lookup", Message: "No user has this username. Enter a username, not a display name.", Cause: ErrUsernameNotFound}
	}
	return payload.Data[0].ID, nil
}

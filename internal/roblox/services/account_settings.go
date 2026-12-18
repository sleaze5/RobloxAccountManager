package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

const (
	userSettingsURL           = "https://apis.roblox.com/user-settings-api/v1/user-settings"
	userSettingsVersionTwoURL = "https://apis.roblox.com/user-settings-api/v2/user-settings"
	settingsPolicyURL         = "https://apis.roblox.com/universal-app-configuration/v1/behaviors/account-settings-ui/content"
)

type AccountSettings struct {
	client *roblox.Client
}

type SettingsDocument map[string]json.RawMessage

// TimeWindow is the Roblox value of a daily time range, in minutes after
// midnight.
type TimeWindow struct {
	StartTimeMinutes int `json:"startTimeMinutes"`
	EndTimeMinutes   int `json:"endTimeMinutes"`
}

type SettingOptions struct {
	CurrentValue json.RawMessage `json:"currentValue"`
	Options      []struct {
		Option struct {
			Value json.RawMessage `json:"optionValue"`
		} `json:"option"`
		Requirement     *string         `json:"requirement"`
		RequiredActions json.RawMessage `json:"requiredActions"`
	} `json:"options"`
}

func NewAccountSettings(client *roblox.Client) *AccountSettings {
	return &AccountSettings{client: client}
}

func (service *AccountSettings) Read(ctx context.Context, accountID, version int64) (SettingsDocument, error) {
	return service.read(ctx, accountID, version, "account-settings", userSettingsURL)
}

func (service *AccountSettings) ReadOptions(ctx context.Context, accountID, version int64) (SettingsDocument, error) {
	return service.read(ctx, accountID, version, "account-settings-options", userSettingsURL+"/settings-and-options")
}

func (service *AccountSettings) ReadVoice(ctx context.Context, accountID, version int64) (SettingsDocument, error) {
	return service.read(ctx, accountID, version, "account-settings-voice", "https://voice.roblox.com/v1/settings")
}

func (service *AccountSettings) ReadOptionsV2(ctx context.Context, accountID, version int64) (SettingsDocument, error) {
	return service.read(ctx, accountID, version, "account-settings-options-v2", userSettingsVersionTwoURL+"/settings-and-options-subset?requestedUserSettings=whoCanChatWithMeInExperiences,whoCanWhisperChatWithMeInExperiences,whoCanPartyWithMe,whoCanUsePartyChatWithMe,whoCanUsePartyVoiceWithMe,allowPresetChat,whoCanSeeMyFriendsList,whoCanSeeMyPastUsernames,whoCanSeeMyAboutSection,aggregatedDesktopNotifications,allowThirdPartyFriendAccess,iarcAgeRating,privatePlaytest")
}

// ReadPolicy reads the settings page policy of Roblox for the account, such
// as isIarcAgeRatingEnabled, which is true only in regions that use age
// ratings.
func (service *AccountSettings) ReadPolicy(ctx context.Context, accountID, version int64) (SettingsDocument, error) {
	return service.read(ctx, accountID, version, "account-settings-policy", settingsPolicyURL)
}

func (service *AccountSettings) read(ctx context.Context, accountID, version int64, endpoint, address string) (SettingsDocument, error) {
	endpointURL, _ := url.Parse(address)
	response, err := service.client.Do(ctx, roblox.Request{
		Endpoint: endpoint, AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, Method: http.MethodGet, URL: endpointURL,
		MaxResponseSize: 256 << 10,
		Retry:           roblox.RetryPolicy{MaxAttempts: 3, RetryServerErrors: true, RetryRateLimit: true},
	})
	if err != nil {
		return nil, err
	}
	var document SettingsDocument
	if err := json.Unmarshal(response.Body, &document); err != nil || document == nil {
		return nil, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Status: response.Status, Message: "Could not load the account settings. Try again later."}
	}
	return document, nil
}

// Verified against Roblox's signed-in UserSettings editor on 2026-09-09:
// https://js.rbxcdn.com/3ac8cea8a8e2d8962708ae4664947dbaa7350737d3b6bab03f88c294e057a9df-UserSettings.js
// updateUserSettingValue posts one string field to v1, including maturity.
// Game chat and quick words require v2 option requiredActions checks,
// but still use this v1 POST. No response fields are used. Require GET read-back.
// Verified against Roblox's ProfileVisibilityControls source on 2026-12-16:
// profile visibility exists only in v2, so its POST goes to v2 with the same body.
// Verified with a signed-in account on 2026-12-18: v1 saves chat rephrasing,
// news emails, do not disturb, and the theme. Desktop notifications save only
// in v2. v1 accepts allowEnablePushNotifications but ignores it for an account
// without a parent, so this app does not offer it.
// Verified with a signed-in account on 2026-12-18: v1 saves the screen time
// limit as minutes, and 1440 clears it, but null does not. v1 saves the do not
// disturb hours as a TimeWindow and also turns on do not disturb. The age
// rating saves only in v2. Roblox ignores a change of session protection
// without a signature from the device that signed in, so this app does not
// offer it.
// value is a string, an int for minutes, or a TimeWindow.
func (service *AccountSettings) Update(ctx context.Context, accountID, version int64, key string, value any) error {
	address := userSettingsURL
	switch key {
	case "contentAgeRestriction", "allowSensitiveIssues", "whoCanSeeMyInventory",
		"whoCanChatWithMeInExperiences",
		"whoCanWhisperChatWithMeInExperiences",
		"whoCanSeeMyOnlineStatus", "whoCanJoinMeInExperiences", "privateServerPrivacy",
		"updateFriendsAboutMyActivity", "whoCanTradeWithMe", "tradeQualityFilter", "allowPresetChat",
		"whoCanPartyWithMe", "whoCanUsePartyChatWithMe", "whoCanUsePartyVoiceWithMe",
		"allowVoiceDataUsage", "allowPersonalizedAdvertising", "allowSellShareData",
		"phoneNumberDiscoverability", "friendSuggestions", "whoCanSeeMySocialNetworks",
		"allowAIRephrase", "allowMarketingEmailNotifications", "doNotDisturb", "themeType":
	case "whoCanSeeMyFriendsList", "whoCanSeeMyPastUsernames", "whoCanSeeMyAboutSection",
		"aggregatedDesktopNotifications", "allowThirdPartyFriendAccess":
		address = userSettingsVersionTwoURL
	default:
		return &roblox.Error{Kind: roblox.KindForbidden, Endpoint: "account-settings-update", Message: "This setting cannot be changed in this app yet."}
	}
	body, err := json.Marshal(map[string]any{key: value})
	if err != nil {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "account-settings-update", Message: "Could not change the setting. Try again."}
	}
	return service.update(ctx, accountID, version, address, body)
}

func (service *AccountSettings) UpdateBool(ctx context.Context, accountID, version int64, key string, value bool) error {
	address, payloadKey := userSettingsURL, key
	switch key {
	case "isUserOptIn":
		address = "https://voice.roblox.com/v1/settings/user-opt-in"
	case "isAvatarVideoOptIn":
		address, payloadKey = "https://voice.roblox.com/v1/settings/user-opt-in/avatarvideo", "isUserOptIn"
	case "canUploadContacts":
	default:
		return &roblox.Error{Kind: roblox.KindForbidden, Endpoint: "account-settings-update", Message: "This setting is not supported."}
	}
	body, err := json.Marshal(map[string]bool{payloadKey: value})
	if err != nil {
		return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "account-settings-update", Message: "Could not change the setting. Try again."}
	}
	return service.update(ctx, accountID, version, address, body)
}

func (service *AccountSettings) update(ctx context.Context, accountID, version int64, address string, body []byte) error {
	endpointURL, _ := url.Parse(address)
	_, err := service.client.Do(ctx, roblox.Request{
		Endpoint: "account-settings-update", AccountID: accountID, ExpectedSecretVersion: version,
		Authenticated: true, Method: http.MethodPost, URL: endpointURL, Body: body,
		ContentType: "application/json", RequiresCSRF: true, MaxResponseSize: 64 << 10,
	})
	return err
}

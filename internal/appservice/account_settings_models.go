package appservice

// AccountSettingKey values are the Roblox setting names. Roblox calls games
// experiences, previous usernames past usernames, the description the About
// section, creators third parties, and news emails marketing emails in these
// names. Roblox calls session protection bound auth tokens, the daily hours
// of do not disturb its time window, the regional age rating the IARC age
// rating, Roblox chat the app, and preview games private playtests.
type AccountSettingKey string

const (
	SettingContentMaturity             AccountSettingKey = "contentAgeRestriction"
	SettingSensitiveIssues             AccountSettingKey = "allowSensitiveIssues"
	SettingGameChat                    AccountSettingKey = "whoCanChatWithMeInExperiences"
	SettingDirectGameChat              AccountSettingKey = "whoCanWhisperChatWithMeInExperiences"
	SettingParty                       AccountSettingKey = "whoCanPartyWithMe"
	SettingPartyChat                   AccountSettingKey = "whoCanUsePartyChatWithMe"
	SettingPartyVoice                  AccountSettingKey = "whoCanUsePartyVoiceWithMe"
	SettingCamera                      AccountSettingKey = "isAvatarVideoOptIn"
	SettingQuickWords                  AccountSettingKey = "allowPresetChat"
	SettingVoiceOptIn                  AccountSettingKey = "isUserOptIn"
	SettingVoiceDataUsage              AccountSettingKey = "allowVoiceDataUsage"
	SettingOnlineStatus                AccountSettingKey = "whoCanSeeMyOnlineStatus"
	SettingGameJoins                   AccountSettingKey = "whoCanJoinMeInExperiences"
	SettingPrivateServerAdditions      AccountSettingKey = "privateServerPrivacy"
	SettingPhoneDiscovery              AccountSettingKey = "phoneNumberDiscoverability"
	SettingContactPermission           AccountSettingKey = "canUploadContacts"
	SettingFriendSuggestions           AccountSettingKey = "friendSuggestions"
	SettingActivityUpdates             AccountSettingKey = "updateFriendsAboutMyActivity"
	SettingTradeAudience               AccountSettingKey = "whoCanTradeWithMe"
	SettingTradeQuality                AccountSettingKey = "tradeQualityFilter"
	SettingInventoryVisibility         AccountSettingKey = "whoCanSeeMyInventory"
	SettingPersonalizedAdvertising     AccountSettingKey = "allowPersonalizedAdvertising"
	SettingDataSharing                 AccountSettingKey = "allowSellShareData"
	SettingSocialNetworks              AccountSettingKey = "whoCanSeeMySocialNetworks"
	SettingFriendsVisibility           AccountSettingKey = "whoCanSeeMyFriendsList"
	SettingPreviousUsernamesVisibility AccountSettingKey = "whoCanSeeMyPastUsernames"
	SettingDescriptionVisibility       AccountSettingKey = "whoCanSeeMyAboutSection"
	SettingCreatorFriendsAccess        AccountSettingKey = "allowThirdPartyFriendAccess"
	SettingChatRephrasing              AccountSettingKey = "allowAIRephrase"
	SettingDesktopNotifications        AccountSettingKey = "aggregatedDesktopNotifications"
	SettingNewsEmails                  AccountSettingKey = "allowMarketingEmailNotifications"
	SettingDoNotDisturb                AccountSettingKey = "doNotDisturb"
	SettingWebsiteTheme                AccountSettingKey = "themeType"
	SettingSessionProtection           AccountSettingKey = "boundAuthTokenValidation"
	SettingScreenTimeLimit             AccountSettingKey = "dailyScreenTimeLimit"
	SettingDoNotDisturbHours           AccountSettingKey = "doNotDisturbTimeWindow"
	SettingAgeRating                   AccountSettingKey = "iarcAgeRating"
	SettingPrivateServerInvites        AccountSettingKey = "privateServerInvitePrivacy"
	SettingPrivateServerJoins          AccountSettingKey = "privateServerJoinRestriction"
	SettingStudioCollaboration         AccountSettingKey = "allowCrossAgeGroupStudioCollaboration"
	SettingPreviewGames                AccountSettingKey = "privatePlaytest"
	SettingDirectChat                  AccountSettingKey = "whoCanChatWithMeInApp"
	SettingGroupChat                   AccountSettingKey = "whoCanGroupChatWithMeInApp"
	SettingPurchases                   AccountSettingKey = "enablePurchases"
)

// noScreenTimeLimit is the daily screen time limit, in minutes, that means no
// limit. Roblox returns null for no limit, and clears the limit when it
// receives 1440.
const noScreenTimeLimit = 24 * 60

// AccountSettingTimeWindow is a daily time range in minutes after midnight.
// The range ends on the next day when EndMinutes is before StartMinutes.
type AccountSettingTimeWindow struct {
	StartMinutes int `json:"startMinutes"`
	EndMinutes   int `json:"endMinutes"`
}

type AccountSettingChange struct {
	Key                     AccountSettingKey         `json:"key"`
	StringValue             *string                   `json:"stringValue,omitempty"`
	BoolValue               *bool                     `json:"boolValue,omitempty"`
	MinutesValue            *int                      `json:"minutesValue,omitempty"`
	TimeWindowValue         *AccountSettingTimeWindow `json:"timeWindowValue,omitempty"`
	ExpectedStringValue     *string                   `json:"expectedStringValue,omitempty"`
	ExpectedBoolValue       *bool                     `json:"expectedBoolValue,omitempty"`
	ExpectedMinutesValue    *int                      `json:"expectedMinutesValue,omitempty"`
	ExpectedTimeWindowValue *AccountSettingTimeWindow `json:"expectedTimeWindowValue,omitempty"`
}

type AccountSettingOption struct {
	StringValue *string `json:"stringValue,omitempty"`
	BoolValue   *bool   `json:"boolValue,omitempty"`
	Label       string  `json:"label"`
	Enabled     bool    `json:"enabled"`
	Reason      string  `json:"reason"`
}

// AccountSettingView holds a minutes or time window value without Options.
// Editable then means that Roblox accepts any valid value.
type AccountSettingView struct {
	Key               AccountSettingKey         `json:"key"`
	ValueState        string                    `json:"valueState"`
	StringValue       *string                   `json:"stringValue,omitempty"`
	BoolValue         *bool                     `json:"boolValue,omitempty"`
	MinutesValue      *int                      `json:"minutesValue,omitempty"`
	TimeWindowValue   *AccountSettingTimeWindow `json:"timeWindowValue,omitempty"`
	ValueLabel        string                    `json:"valueLabel"`
	Options           []AccountSettingOption    `json:"options"`
	Editable          bool                      `json:"editable"`
	UnavailableReason string                    `json:"unavailableReason"`
}

type AccountSettingsSectionError struct {
	Source  string `json:"source"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

type AccountSettingsSnapshot struct {
	AccountID     int64                         `json:"accountId"`
	Settings      []AccountSettingView          `json:"settings"`
	SectionErrors []AccountSettingsSectionError `json:"sectionErrors"`
}

type AccountSettingUpdateResult struct {
	Snapshot AccountSettingsSnapshot `json:"snapshot"`
	Outcome  string                  `json:"outcome"`
	Message  string                  `json:"message"`
}

type accountSettingKind int

const (
	settingKindString accountSettingKind = iota
	settingKindBool
	settingKindMinutes
	settingKindTimeWindow
)

// accountSettingDefinition sets readOnlyReason for a setting that this app
// shows but cannot change, even when Roblox offers choices.
type accountSettingDefinition struct {
	key            AccountSettingKey
	kind           accountSettingKind
	optionsV2      bool
	readOnlyReason string
}

const (
	sessionProtectionReason = "Roblox accepts this change only from the browser or device where you signed in."
	readOnlySettingReason   = "This app shows this setting but cannot change it."
)

var accountSettingDefinitions = []accountSettingDefinition{
	{key: SettingContentMaturity},
	{key: SettingSensitiveIssues},
	{key: SettingGameChat, optionsV2: true},
	{key: SettingDirectGameChat, optionsV2: true},
	{key: SettingParty, optionsV2: true},
	{key: SettingPartyChat, optionsV2: true},
	{key: SettingPartyVoice, optionsV2: true},
	{key: SettingCamera, kind: settingKindBool},
	{key: SettingQuickWords, optionsV2: true},
	{key: SettingVoiceOptIn, kind: settingKindBool},
	{key: SettingVoiceDataUsage},
	{key: SettingOnlineStatus},
	{key: SettingGameJoins},
	{key: SettingPrivateServerAdditions},
	{key: SettingPhoneDiscovery},
	{key: SettingContactPermission, kind: settingKindBool},
	{key: SettingFriendSuggestions},
	{key: SettingActivityUpdates},
	{key: SettingTradeAudience},
	{key: SettingTradeQuality},
	{key: SettingInventoryVisibility},
	{key: SettingPersonalizedAdvertising},
	{key: SettingDataSharing},
	{key: SettingSocialNetworks},
	{key: SettingFriendsVisibility, optionsV2: true},
	{key: SettingPreviousUsernamesVisibility, optionsV2: true},
	{key: SettingDescriptionVisibility, optionsV2: true},
	{key: SettingCreatorFriendsAccess, optionsV2: true},
	{key: SettingChatRephrasing},
	{key: SettingDesktopNotifications, optionsV2: true},
	{key: SettingNewsEmails},
	{key: SettingDoNotDisturb},
	{key: SettingWebsiteTheme},
	{key: SettingSessionProtection, readOnlyReason: sessionProtectionReason},
	{key: SettingScreenTimeLimit, kind: settingKindMinutes},
	{key: SettingDoNotDisturbHours, kind: settingKindTimeWindow},
	{key: SettingAgeRating, optionsV2: true},
	{key: SettingPrivateServerInvites, readOnlyReason: readOnlySettingReason},
	{key: SettingPrivateServerJoins, readOnlyReason: readOnlySettingReason},
	{key: SettingStudioCollaboration, readOnlyReason: readOnlySettingReason},
	{key: SettingPreviewGames, optionsV2: true, readOnlyReason: readOnlySettingReason},
	{key: SettingDirectChat, readOnlyReason: readOnlySettingReason},
	{key: SettingGroupChat, readOnlyReason: readOnlySettingReason},
	{key: SettingPurchases, readOnlyReason: readOnlySettingReason},
}

func accountSettingDefinitionFor(key AccountSettingKey) (accountSettingDefinition, bool) {
	for _, definition := range accountSettingDefinitions {
		if definition.key == key {
			return definition, true
		}
	}
	return accountSettingDefinition{}, false
}

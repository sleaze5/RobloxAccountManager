package appservice

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

const conflictingSettingReason = "Roblox returned conflicting values. Refresh before you change this setting."

func normalizeAccountSetting(definition accountSettingDefinition, reads accountSettingsReads) (AccountSettingView, bool) {
	plain, optionsRaw, present := accountSettingDocuments(definition.key, reads)
	if definition.optionsV2 {
		versionTwoOptions, found := reads.optionsV2[string(definition.key)]
		plain = nil
		optionsRaw = versionTwoOptions
		present = present || found
	}
	if !present {
		return AccountSettingView{}, false
	}
	var metadata robloxservices.SettingOptions
	metadataOK := json.Unmarshal(optionsRaw, &metadata) == nil && !isNullSetting(optionsRaw)
	current := plain
	if metadataOK && len(metadata.CurrentValue) > 0 {
		current = metadata.CurrentValue
	}
	view := settingValueView(definition, current)
	view.Options = []AccountSettingOption{}
	view.UnavailableReason = settingReadOnlyReason(view)
	if !definition.optionsV2 && !settingHasIndependentChoices(definition.key) && reads.optionsError != nil {
		view.UnavailableReason = "Could not refresh some settings. Refresh before you change this setting."
	}
	if definition.optionsV2 && reads.optionsV2Error != nil {
		view.UnavailableReason = "Could not refresh the communication permissions. Refresh before you change this setting."
	}
	if metadataOK {
		appendSettingOptions(definition, metadata, &view)
	}
	if settingValuesConflict(definition, plain, metadata.CurrentValue) {
		view.ValueState = "unavailable"
		view.UnavailableReason = conflictingSettingReason
	}
	completeSettingOptions(definition, reads, &view)
	slices.SortStableFunc(view.Options, func(left, right AccountSettingOption) int {
		return settingOptionOrder(definition.key, left) - settingOptionOrder(definition.key, right)
	})
	finishSettingCapability(&view)
	return view, true
}

func accountSettingDocuments(settingKey AccountSettingKey, reads accountSettingsReads) (json.RawMessage, json.RawMessage, bool) {
	key := string(settingKey)
	plain, plainPresent := reads.settings[key]
	optionsRaw, optionsPresent := reads.options[key]
	if settingKey == SettingVoiceOptIn || settingKey == SettingCamera {
		plain, plainPresent = reads.voice[key]
		return plain, nil, plainPresent
	}
	return plain, optionsRaw, plainPresent || optionsPresent
}

func isNullSetting(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

func settingValueView(definition accountSettingDefinition, raw json.RawMessage) AccountSettingView {
	view := AccountSettingView{Key: definition.key, ValueState: "unavailable", ValueLabel: "Unavailable"}
	if len(raw) == 0 {
		return view
	}
	if isNullSetting(raw) {
		view.ValueState, view.ValueLabel = "unset", "Not set"
		return view
	}
	if definition.boolean {
		var isOn bool
		if json.Unmarshal(raw, &isOn) == nil {
			view.ValueState, view.BoolValue, view.ValueLabel = "known", &isOn, "Off"
			if isOn {
				view.ValueLabel = "On"
			}
		}
		return view
	}
	var token string
	if json.Unmarshal(raw, &token) == nil && len(token) <= 128 && !strings.ContainsAny(token, "\r\n\x00") {
		view.ValueState, view.StringValue = "known", &token
		view.ValueLabel, _ = settingValueLabel(definition.key, token)
	}
	return view
}

var accountSettingLabels = map[string]string{
	"NoOne": "No one", "Friends": "Friends", "AllUsers": "Everyone", "All": "Everyone",
	"Following": "Following", "Followers": "Followers", "FriendsAndFollowing": "Friends and following",
	"FriendsFollowingAndFollowers": "Friends, followers, and following",
	"TrustedFriends":               "Trusted friends", "AllConnections": "All friends", "TrustedConnectionsOnly": "Trusted friends",
	"AllAuthenticatedUsers": "All signed-in users",
	"AllAges":               "Minimal", "NinePlus": "Mild", "ThirteenPlus": "Moderate", "SeventeenPlus": "Restricted", "EighteenPlus": "Restricted",
	"None": "None", "Low": "Low", "Medium": "Medium", "High": "High",
	"Unset": "Unset", "NotDiscoverable": "Not discoverable", "Discoverable": "Discoverable",
	"Enabled": "On", "Disabled": "Off", "Yes": "On", "No": "Off", "Default": "Default",
	"Light": "Light", "Dark": "Dark",
}

func settingValueLabel(key AccountSettingKey, token string) (string, bool) {
	if !supportedSettingToken(key, token) {
		return token + " (unrecognized value)", false
	}
	if key == SettingGameChat || key == SettingDirectGameChat || key == SettingParty {
		if token == "NoOne" {
			return "Off", true
		}
		return "On", true
	}
	if key == SettingGameJoins || key == SettingTradeAudience {
		if token == "Followers" {
			return "Friends, followers, and following", true
		}
		if token == "Following" {
			return "Friends and following", true
		}
	}
	label, known := accountSettingLabels[token]
	if !known {
		return token + " (unrecognized value)", false
	}
	return label, true
}

func supportedSettingToken(key AccountSettingKey, token string) bool {
	var tokens []string
	switch key {
	case SettingContentMaturity:
		tokens = []string{"AllAges", "NinePlus", "ThirteenPlus", "SeventeenPlus", "EighteenPlus"}
	case SettingParty:
		tokens = []string{"AllConnections", "NoOne"}
	case SettingPartyChat, SettingPartyVoice:
		tokens = []string{"AllConnections", "TrustedConnectionsOnly", "NoOne"}
	case SettingGameChat, SettingDirectGameChat:
		tokens = []string{"NoOne", "AllUsers"}
	case SettingTradeQuality:
		tokens = []string{"None", "Low", "Medium", "High"}
	case SettingPhoneDiscovery:
		tokens = []string{"Unset", "NotDiscoverable", "Discoverable"}
	case SettingSensitiveIssues, SettingVoiceDataUsage, SettingFriendSuggestions, SettingPersonalizedAdvertising, SettingDataSharing, SettingQuickWords,
		SettingCreatorFriendsAccess, SettingChatRephrasing, SettingDesktopNotifications, SettingNewsEmails, SettingDoNotDisturb:
		tokens = []string{"Enabled", "Disabled"}
	case SettingWebsiteTheme:
		tokens = []string{"Light", "Dark"}
	case SettingActivityUpdates:
		tokens = []string{"Yes", "No"}
	case SettingGameJoins:
		tokens = []string{"All", "Friends", "NoOne", "Following", "Followers", "FriendsAndFollowing", "FriendsFollowingAndFollowers", "TrustedFriends"}
	case SettingTradeAudience:
		tokens = []string{"All", "Friends", "NoOne", "Following", "Followers", "FriendsAndFollowing", "FriendsFollowingAndFollowers", "AllUsers"}
	case SettingPrivateServerAdditions:
		tokens = []string{"NoOne", "Friends", "FriendsAndFollowing", "FriendsFollowingAndFollowers", "AllUsers", "Default"}
	default:
		tokens = []string{"NoOne", "Friends", "FriendsAndFollowing", "FriendsFollowingAndFollowers", "AllUsers", "TrustedFriends"}
	}
	return slices.Contains(tokens, token)
}

func settingKnownValue(view AccountSettingView) bool {
	if view.ValueState != "known" {
		return false
	}
	if view.BoolValue != nil {
		return true
	}
	if view.StringValue == nil {
		return false
	}
	_, known := settingValueLabel(view.Key, *view.StringValue)
	return known
}

func settingReadOnlyReason(view AccountSettingView) string {
	if !settingKnownValue(view) {
		return "The current value is unavailable, or this app cannot change it."
	}
	return ""
}

func settingOptionReason(definition accountSettingDefinition, optionView AccountSettingView, requirement *string) string {
	if requirement != nil {
		switch *requirement {
		case "Inherited":
			return inheritedSettingReason(definition.key)
		case "ParentConsentInherited", "ParentalConsent":
			return "A linked parent must approve this change on Roblox."
		case "ContentAgeRestrictionVerification":
			return "Complete age verification on Roblox to change this setting."
		}
	}
	if !settingKnownValue(optionView) {
		return "This app cannot select this option."
	}
	if requirement != nil && *requirement != "None" && *requirement != "SelfUpdateSetting" {
		return "Roblox has not confirmed that this option can be changed here."
	}
	return ""
}

// Options without a known order return 10, so they sort last.
func settingOptionOrder(key AccountSettingKey, option AccountSettingOption) int {
	if option.StringValue == nil {
		return 10
	}
	if rank := settingAudienceRank(option.StringValue); rank >= 0 {
		return 5 - rank
	}
	orderedTokens := []string{"None", "Low", "Medium", "High"}
	if key == SettingContentMaturity {
		orderedTokens = []string{"AllAges", "NinePlus", "ThirteenPlus", "SeventeenPlus", "EighteenPlus"}
	}
	for index, token := range orderedTokens {
		if *option.StringValue == token {
			return index
		}
	}
	return 10
}

func settingRequiredActionsReason(definition accountSettingDefinition, optionView AccountSettingView, raw json.RawMessage) string {
	var actions []string
	if len(raw) == 0 || isNullSetting(raw) || json.Unmarshal(raw, &actions) != nil {
		return "Roblox did not provide change permissions for this option."
	}
	for _, action := range actions {
		switch action {
		case "Inherited":
			return inheritedSettingReason(definition.key)
		case "ParentalConsent", "ParentConsentInherited", "VpcForFae":
			return "A linked parent must approve this change on Roblox."
		case "FacialAgeEstimation", "IdVerification", "ContentAgeRestrictionVerification", "AgeCheckPending":
			return "Complete the required age check on Roblox to change this setting."
		default:
			return "Roblox requires an additional step before this option can be changed."
		}
	}
	requirement := "None"
	return settingOptionReason(definition, optionView, &requirement)
}

func inheritedSettingReason(key AccountSettingKey) string {
	switch key {
	case SettingGameJoins:
		return "Select a broader Online status audience first."
	case SettingActivityUpdates:
		return "Show current game must include Friends before sharing activity updates."
	case SettingDirectGameChat:
		return "Turn on Game chat before you change Direct chat."
	case SettingPartyChat:
		return "Turn on Chat and party with friends first."
	case SettingPartyVoice:
		return "Voice chat with friends cannot include more users than Friends chat."
	default:
		return "This setting is inherited and cannot be changed here."
	}
}

func sameSettingValue(left, right AccountSettingView) bool {
	if left.ValueState != right.ValueState {
		return false
	}
	if left.StringValue != nil && right.StringValue != nil {
		return *left.StringValue == *right.StringValue
	}
	return left.BoolValue != nil && right.BoolValue != nil && *left.BoolValue == *right.BoolValue
}

func settingValuesConflict(definition accountSettingDefinition, plain, options json.RawMessage) bool {
	if len(plain) == 0 || len(options) == 0 || isNullSetting(plain) || isNullSetting(options) {
		return false
	}
	left, right := settingValueView(definition, plain), settingValueView(definition, options)
	if definition.key == SettingTradeAudience || definition.key == SettingGameJoins {
		if rank := settingAudienceRank(left.StringValue); rank >= 0 && rank == settingAudienceRank(right.StringValue) {
			return false
		}
	}
	return !sameSettingValue(left, right)
}

func settingHasIndependentChoices(key AccountSettingKey) bool {
	return key == SettingSensitiveIssues || key == SettingPersonalizedAdvertising || key == SettingDataSharing || key == SettingContactPermission || key == SettingVoiceOptIn || key == SettingCamera
}

func completeSettingOptions(definition accountSettingDefinition, reads accountSettingsReads, view *AccountSettingView) {
	if !settingKnownValue(*view) || view.UnavailableReason != "" {
		return
	}
	if definition.key == SettingVoiceOptIn || definition.key == SettingCamera {
		view.Options = nil
		for _, isOn := range []bool{true, false} {
			reason := voiceOptionReason(definition.key, isOn, reads.voice)
			label := "Off"
			if isOn {
				label = "On"
			}
			view.Options = append(view.Options, AccountSettingOption{BoolValue: &isOn, Label: label, Enabled: reason == "", Reason: reason})
		}
		return
	}
	if len(view.Options) != 0 || !settingHasIndependentChoices(definition.key) {
		return
	}
	if definition.boolean {
		view.Options = []AccountSettingOption{
			{BoolValue: new(true), Label: "On", Enabled: true},
			{BoolValue: new(false), Label: "Off", Enabled: true},
		}
		return
	}
	for _, token := range []string{"Enabled", "Disabled"} {
		label, _ := settingValueLabel(definition.key, token)
		view.Options = append(view.Options, AccountSettingOption{StringValue: &token, Label: label, Enabled: true})
	}
}

func voiceOptionReason(key AccountSettingKey, desired bool, voice robloxservices.SettingsDocument) string {
	if !desired {
		return ""
	}
	eligible, disabled := "isUserEligible", "isOptInDisabled"
	if key == SettingCamera {
		eligible, disabled = "isAvatarVideoEligible", "isAvatarVideoOptInDisabled"
	}
	if !settingBool(voice[eligible]) {
		return "This account is not eligible to enable this setting."
	}
	if settingBool(voice[disabled]) {
		return "Roblox has disabled opt-in for this account."
	}
	if key == SettingVoiceOptIn && settingBool(voice["isBanned"]) {
		return "Voice is suspended for this account."
	}
	return ""
}

func settingBool(raw json.RawMessage) bool {
	var isTrue bool
	return json.Unmarshal(raw, &isTrue) == nil && isTrue
}

func finishSettingCapability(view *AccountSettingView) {
	if view.UnavailableReason == "" {
		view.UnavailableReason = settingChoiceReason(*view)
	}
	view.Editable = view.UnavailableReason == ""
	if !view.Editable {
		for index := range view.Options {
			view.Options[index].Enabled = false
			if view.Options[index].Reason == "" {
				view.Options[index].Reason = view.UnavailableReason
			}
		}
	}
}

// settingChoiceReason returns why the options of a setting allow no change,
// or "" when the user can select another option.
func settingChoiceReason(view AccountSettingView) string {
	if len(view.Options) == 0 {
		return "Roblox does not let this account change this setting."
	}
	currentReturned, alternative := false, false
	for _, option := range view.Options {
		optionView := AccountSettingView{ValueState: "known", StringValue: option.StringValue, BoolValue: option.BoolValue}
		if sameSettingValue(view, optionView) {
			currentReturned = true
		} else if option.Enabled {
			alternative = true
		}
	}
	if !currentReturned {
		return "The current value is not among Roblox's available choices."
	}
	if alternative {
		return ""
	}
	for _, option := range view.Options {
		optionView := AccountSettingView{ValueState: "known", StringValue: option.StringValue, BoolValue: option.BoolValue}
		if !sameSettingValue(view, optionView) && option.Reason != "" {
			return option.Reason
		}
	}
	return "Roblox has not provided an alternative that can be selected here."
}

func appendSettingOptions(definition accountSettingDefinition, metadata robloxservices.SettingOptions, view *AccountSettingView) {
	for _, choice := range metadata.Options {
		optionView := settingValueView(definition, choice.Option.Value)
		reason := settingOptionReason(definition, optionView, choice.Requirement)
		if definition.optionsV2 {
			reason = settingRequiredActionsReason(definition, optionView, choice.RequiredActions)
		}
		view.Options = append(view.Options, AccountSettingOption{
			StringValue: optionView.StringValue, BoolValue: optionView.BoolValue, Label: optionView.ValueLabel,
			Enabled: reason == "", Reason: reason,
		})
	}
}

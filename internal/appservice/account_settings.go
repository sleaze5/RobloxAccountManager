package appservice

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

type accountSettingsReads struct {
	settings, options, voice                robloxservices.SettingsDocument
	settingsError, optionsError, voiceError error
	optionsV2, policy                       robloxservices.SettingsDocument
	optionsV2Error, policyError             error
}

type accountSettingsLock struct {
	gate  chan struct{}
	users int
}

func (service *Service) GetAccountSettings(ctx context.Context, accountID int64) (AccountSettingsSnapshot, error) {
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "account-settings")
	if err != nil {
		return AccountSettingsSnapshot{}, err
	}
	defer done()
	ctx = logging.StartOperation(ctx, "settings")
	logger := service.logger.With("operation", "read")
	return service.readAccountSettings(ctx, accountID, version, logger)
}

func (service *Service) readAccountSettings(ctx context.Context, accountID, version int64, logger *slog.Logger) (AccountSettingsSnapshot, error) {
	started := time.Now()
	var reads accountSettingsReads
	var group sync.WaitGroup
	group.Add(5)
	go func() {
		defer group.Done()
		reads.settings, reads.settingsError = service.accountSettings.Read(ctx, accountID, version)
	}()
	go func() {
		defer group.Done()
		reads.options, reads.optionsError = service.accountSettings.ReadOptions(ctx, accountID, version)
	}()
	go func() {
		defer group.Done()
		reads.voice, reads.voiceError = service.accountSettings.ReadVoice(ctx, accountID, version)
	}()
	go func() {
		defer group.Done()
		reads.optionsV2, reads.optionsV2Error = service.accountSettings.ReadOptionsV2(ctx, accountID, version)
	}()
	go func() {
		defer group.Done()
		reads.policy, reads.policyError = service.accountSettings.ReadPolicy(ctx, accountID, version)
	}()
	group.Wait()
	if ctx.Err() != nil || !service.sessions.VersionCurrent(accountID, version) {
		return AccountSettingsSnapshot{}, accountSettingsError(roblox.KindCanceled, "The settings request ended or the account session changed. Refresh to continue.")
	}
	snapshot := AccountSettingsSnapshot{
		AccountID: accountID,
		Settings:  []AccountSettingView{}, SectionErrors: []AccountSettingsSectionError{},
	}
	for _, section := range []struct {
		source string
		err    error
	}{
		{"settings", reads.settingsError}, {"options", reads.optionsError}, {"communication", reads.optionsV2Error}, {"voice", reads.voiceError}, {"policy", reads.policyError},
	} {
		if section.err == nil {
			continue
		}
		failure := accountSettingsSectionError(section.source, section.err)
		snapshot.SectionErrors = append(snapshot.SectionErrors, failure)
		status := 0
		code := 0
		if remote, ok := errors.AsType[*roblox.Error](section.err); ok {
			status = remote.Status
			code = remote.RobloxCode
		}
		logger.WarnContext(ctx, "account settings section unavailable", "source", section.source, "error_kind", failure.Kind, "status", status, "roblox_code", code)
	}
	for _, definition := range accountSettingDefinitions {
		if view, present := normalizeAccountSetting(definition, reads); present {
			snapshot.Settings = append(snapshot.Settings, view)
		}
	}
	applyAccountSettingDependencies(&snapshot)
	logger.DebugContext(ctx, "account settings read finished", "duration_ms", time.Since(started).Milliseconds(), "failed_sections", len(snapshot.SectionErrors))
	return snapshot, nil
}

func accountSettingsSectionError(source string, err error) AccountSettingsSectionError {
	failure := AccountSettingsSectionError{Source: source, Kind: string(roblox.KindProtocol), Message: "Could not load these settings. Refresh to try again."}
	if remote, ok := errors.AsType[*roblox.Error](err); ok {
		failure.Kind = string(remote.Kind)
		if remote.Message != "" {
			failure.Message = remote.Message
		}
	}
	return failure
}

func accountSettingsError(kind roblox.ErrorKind, message string) error {
	return &roblox.Error{Kind: kind, Endpoint: "account-settings", Message: message}
}

func (service *Service) lockAccountSettings(ctx context.Context, accountID int64) (func(), error) {
	service.accountSettingsMutex.Lock()
	lock := service.accountSettingsLocks[accountID]
	if lock == nil {
		lock = &accountSettingsLock{gate: make(chan struct{}, 1)}
		service.accountSettingsLocks[accountID] = lock
	}
	lock.users++
	service.accountSettingsMutex.Unlock()
	drop := func() {
		service.accountSettingsMutex.Lock()
		lock.users--
		if lock.users == 0 {
			delete(service.accountSettingsLocks, accountID)
		}
		service.accountSettingsMutex.Unlock()
	}
	select {
	case lock.gate <- struct{}{}:
		return func() { <-lock.gate; drop() }, nil
	case <-ctx.Done():
		drop()
		return nil, accountSettingsError(roblox.KindCanceled, "The settings request ended before saving.")
	}
}

func validateAccountSettingChange(change AccountSettingChange) error {
	definition, found := accountSettingDefinitionFor(change.Key)
	if !found {
		return accountSettingsError(roblox.KindProtocol, "This account setting is not supported.")
	}
	// The order of these values follows accountSettingKind.
	given := [4]bool{change.StringValue != nil, change.BoolValue != nil, change.MinutesValue != nil, change.TimeWindowValue != nil}
	expected := [4]bool{change.ExpectedStringValue != nil, change.ExpectedBoolValue != nil, change.ExpectedMinutesValue != nil, change.ExpectedTimeWindowValue != nil}
	var want [4]bool
	want[definition.kind] = true
	if given != want || expected != want {
		return accountSettingsError(roblox.KindProtocol, "This setting requires a value of its type and its last confirmed value.")
	}
	if change.StringValue != nil && !supportedSettingToken(change.Key, *change.StringValue) {
		return accountSettingsError(roblox.KindProtocol, "This value is not supported for this setting.")
	}
	if change.MinutesValue != nil && (*change.MinutesValue < 1 || *change.MinutesValue > noScreenTimeLimit) {
		return accountSettingsError(roblox.KindProtocol, "Select a limit from 1 minute to 24 hours.")
	}
	if window := change.TimeWindowValue; window != nil && !validTimeWindow(*window) {
		return accountSettingsError(roblox.KindProtocol, "Select a start time and a different end time.")
	}
	return nil
}

func validTimeWindow(window AccountSettingTimeWindow) bool {
	inDay := func(minutes int) bool { return minutes >= 0 && minutes < 24*60 }
	return inDay(window.StartMinutes) && inDay(window.EndMinutes) && window.StartMinutes != window.EndMinutes
}

func (service *Service) UpdateAccountSetting(ctx context.Context, accountID int64, change AccountSettingChange) (AccountSettingUpdateResult, error) {
	if err := validateAccountSettingChange(change); err != nil {
		return AccountSettingUpdateResult{}, err
	}
	ctx, version, done, err := service.beginAccountSession(ctx, accountID, "account-settings")
	if err != nil {
		return AccountSettingUpdateResult{}, err
	}
	defer done()
	unlock, err := service.lockAccountSettings(ctx, accountID)
	if err != nil {
		return AccountSettingUpdateResult{}, err
	}
	defer unlock()
	ctx = logging.StartOperation(ctx, "settings")
	logger := service.logger.With("operation", "update", "setting_key", change.Key)
	before, err := service.readAccountSettings(ctx, accountID, version, logger)
	if err != nil {
		return AccountSettingUpdateResult{}, err
	}
	current := findAccountSetting(before, change.Key)
	expected := AccountSettingView{
		ValueState: "known", StringValue: change.ExpectedStringValue, BoolValue: change.ExpectedBoolValue,
		MinutesValue: change.ExpectedMinutesValue, TimeWindowValue: change.ExpectedTimeWindowValue,
	}
	if current.UnavailableReason == conflictingSettingReason || !sameSettingValue(current, expected) {
		logger.InfoContext(ctx, "account setting update finished", "outcome", "conflict")
		return AccountSettingUpdateResult{Snapshot: before, Outcome: "conflict", Message: "This setting changed on Roblox. Check the current value, then save again."}, nil
	}
	desired := AccountSettingView{
		ValueState: "known", StringValue: change.StringValue, BoolValue: change.BoolValue,
		MinutesValue: change.MinutesValue, TimeWindowValue: change.TimeWindowValue,
	}
	if sameSettingValue(current, desired) {
		logger.InfoContext(ctx, "account setting update finished", "outcome", "unchanged")
		return AccountSettingUpdateResult{Snapshot: before, Outcome: "unchanged", Message: "This value is already applied."}, nil
	}
	if !current.Editable || (!settingFreeValue(current) && !accountSettingAllows(current, desired)) {
		return AccountSettingUpdateResult{}, accountSettingsError(roblox.KindForbidden, "Roblox does not allow this change. Refresh to see the available options.")
	}
	if ctx.Err() != nil || !service.sessions.VersionCurrent(accountID, version) {
		return AccountSettingUpdateResult{}, accountSettingsError(roblox.KindCanceled, "The account session changed before saving. Refresh to continue.")
	}
	writeError := service.writeAccountSetting(ctx, accountID, version, change)
	return service.confirmAccountSetting(ctx, accountID, version, before, change.Key, desired, writeError, logger)
}

func (service *Service) writeAccountSetting(ctx context.Context, accountID, version int64, change AccountSettingChange) error {
	key := string(change.Key)
	switch {
	case change.BoolValue != nil:
		return service.accountSettings.UpdateBool(ctx, accountID, version, key, *change.BoolValue)
	case change.MinutesValue != nil:
		return service.accountSettings.Update(ctx, accountID, version, key, *change.MinutesValue)
	case change.TimeWindowValue != nil:
		window := robloxservices.TimeWindow{StartTimeMinutes: change.TimeWindowValue.StartMinutes, EndTimeMinutes: change.TimeWindowValue.EndMinutes}
		return service.accountSettings.Update(ctx, accountID, version, key, window)
	default:
		return service.accountSettings.Update(ctx, accountID, version, key, *change.StringValue)
	}
}

func findAccountSetting(snapshot AccountSettingsSnapshot, key AccountSettingKey) AccountSettingView {
	for _, view := range snapshot.Settings {
		if view.Key == key {
			return view
		}
	}
	return AccountSettingView{Key: key, ValueState: "unavailable"}
}

func accountSettingAllows(current, desired AccountSettingView) bool {
	for _, option := range current.Options {
		if option.Enabled && sameSettingValue(AccountSettingView{ValueState: "known", StringValue: option.StringValue, BoolValue: option.BoolValue}, desired) {
			return true
		}
	}
	return false
}

func (service *Service) confirmAccountSetting(ctx context.Context, accountID, version int64, before AccountSettingsSnapshot, key AccountSettingKey, desired AccountSettingView, writeError error, logger *slog.Logger) (AccountSettingUpdateResult, error) {
	after, readError := service.readAccountSettings(ctx, accountID, version, logger)
	if readError == nil && settingsReadBackConfirmed(after, key, desired) {
		logger.InfoContext(ctx, "account setting update finished", "outcome", "applied")
		return AccountSettingUpdateResult{Snapshot: after, Outcome: "applied", Message: "Saved"}, nil
	}
	if writeError != nil {
		failure := accountSettingsSectionError("settings", writeError)
		logger.WarnContext(ctx, "account setting change not confirmed", "error_kind", failure.Kind)
		if definiteSettingRejection(writeError) {
			return AccountSettingUpdateResult{}, writeError
		}
	}
	logger.WarnContext(ctx, "account setting update finished", "outcome", "unconfirmed")
	if !service.vault.Unlocked() || !service.sessions.VersionCurrent(accountID, version) {
		before = AccountSettingsSnapshot{AccountID: accountID, Settings: []AccountSettingView{}, SectionErrors: []AccountSettingsSectionError{}}
	}
	// Preserve the last confirmed baseline, and never present a draft as applied.
	// Do not repeat a POST automatically, because its result might have been lost.
	return AccountSettingUpdateResult{Snapshot: before, Outcome: "unconfirmed", Message: "Roblox did not confirm the change. Refresh to check."}, nil
}

func settingsReadBackConfirmed(snapshot AccountSettingsSnapshot, key AccountSettingKey, desired AccountSettingView) bool {
	current := findAccountSetting(snapshot, key)
	return settingKnownValue(current) && current.UnavailableReason != conflictingSettingReason && sameSettingValue(current, desired)
}

func definiteSettingRejection(err error) bool {
	var remote *roblox.Error
	if !errors.As(err, &remote) {
		return false
	}
	switch remote.Kind {
	case roblox.KindForbidden, roblox.KindCSRFRejected, roblox.KindChallengeRequired, roblox.KindInvalidSession, roblox.KindReauthRequired, roblox.KindRateLimited:
		return true
	default:
		return false
	}
}

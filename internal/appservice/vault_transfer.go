package appservice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/appsettings"
	"github.com/sleaze5/RobloxAccountManager/internal/games"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	transferstore "github.com/sleaze5/RobloxAccountManager/internal/storage/transfer"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/vault"
)

const transferPreviewTTL = 10 * time.Minute

type TransferMode string

const (
	TransferOverwrite TransferMode = "overwrite"
	TransferMerge     TransferMode = "merge"
)

type TransferPreview struct {
	ID                     string            `json:"id"`
	ExportedAtMs           int64             `json:"exportedAtMs"`
	Accounts               []TransferAccount `json:"accounts"`
	Bookmarks              int               `json:"bookmarks"`
	NewBookmarks           int               `json:"newBookmarks"`
	SavedPrivateServers    int               `json:"savedPrivateServers"`
	NewSavedPrivateServers int               `json:"newSavedPrivateServers"`
}

type TransferAccount struct {
	RobloxUserID int64    `json:"robloxUserId"`
	Username     string   `json:"username"`
	DisplayName  string   `json:"displayName"`
	AvatarURL    string   `json:"avatarUrl,omitempty"`
	Existing     bool     `json:"existing"`
	Favorite     bool     `json:"favorite"`
	Tags         []string `json:"tags"`
}

type TransferRequest struct {
	Mode                TransferMode          `json:"mode"`
	RobloxUserIDs       []int64               `json:"robloxUserIds"`
	Bookmarks           bool                  `json:"bookmarks"`
	SavedPrivateServers bool                  `json:"savedPrivateServers"`
	SettingsSections    []appsettings.Section `json:"settingsSections"`
}

type TransferSettingsStatus string

const (
	TransferSettingsSkipped  TransferSettingsStatus = "skipped"
	TransferSettingsImported TransferSettingsStatus = "imported"
	TransferSettingsPending  TransferSettingsStatus = "pending"
)

type TransferResult struct {
	Added               int                    `json:"added"`
	Updated             int                    `json:"updated"`
	KeptCookies         []TransferKeptCookie   `json:"keptCookies"`
	Bookmarks           int                    `json:"bookmarks"`
	SavedPrivateServers int                    `json:"savedPrivateServers"`
	Settings            TransferSettingsStatus `json:"settings"`
}

type TransferKeptCookie struct {
	Username string `json:"username"`
	Reason   string `json:"reason"`
}

type pendingTransfer struct {
	id      string
	payload transferstore.Payload
	timer   *time.Timer
}

func transferError(message string, cause error) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "vault-transfer", Message: message, Cause: cause}
}

func (service *Service) ExportsDirectory() string { return service.vault.ExportsDirectory() }

func (service *Service) DefaultExportName() string { return service.vault.DefaultExportName() }

func (service *Service) ValidateExportPassword(password, confirmation, hint string) error {
	if password != confirmation {
		return transferError("The export passwords do not match.", nil)
	}
	if err := vault.ValidateExportPassword(password); err != nil {
		return transferError("The export password does not meet every requirement.", err)
	}
	if err := vault.ValidateExportHint(hint, password); errors.Is(err, vault.ErrExportHintPassword) {
		return transferError("The password hint cannot contain the export password.", err)
	} else if err != nil {
		return transferError("The password hint is too long.", err)
	}
	return nil
}

func (service *Service) ExportVault(ctx context.Context, path, password, confirmation, hint string) (vault.ExportFile, error) {
	if err := service.ValidateExportPassword(password, confirmation, hint); err != nil {
		return vault.ExportFile{}, err
	}
	payloadJSON, err := service.exportData(ctx, "vault-export")
	if err != nil {
		return vault.ExportFile{}, err
	}
	defer clear(payloadJSON)
	writtenExport, err := service.vault.WriteExport(path, password, hint, payloadJSON)
	if err != nil {
		service.logger.Error("could not write the export file", "operation", "vault-export", "error", err)
		return vault.ExportFile{}, transferError("Could not save the export file. Check that the folder is writable and has free space, then try again.", err)
	}
	service.logger.Info("vault exported", "operation", "vault-export")
	return writtenExport, nil
}

func (service *Service) exportData(ctx context.Context, operation string) ([]byte, error) {
	payload, err := service.transfers.Read(ctx)
	if err != nil {
		if errors.Is(err, vault.ErrLocked) {
			return nil, mapRepositoryError(err)
		}
		service.logger.Error("could not read the vault data", "operation", operation, "error", err)
		return nil, transferError("Could not read the vault data. Try again.", err)
	}
	if payload.Settings, err = service.settings.Export(); err != nil {
		service.logger.Error("could not read settings", "operation", operation, "error", err)
		return nil, transferError("Could not read the settings. Try again.", err)
	}
	payloadJSON, err := transferstore.Encode(payload)
	if err != nil {
		service.logger.Error("could not encode the vault data", "operation", operation, "error", err)
		return nil, transferError("Could not encode the vault data. Try again.", err)
	}
	service.logger.Info("vault data read", "operation", operation, "accounts", len(payload.Accounts), "tags", len(payload.Tags), "bookmarks", len(payload.Bookmarks), "saved_private_servers", len(payload.SavedPrivateServers))
	return payloadJSON, nil
}

func (service *Service) ExportDetails(path string) (vault.ExportDetails, error) {
	details, err := service.vault.ReadExportDetails(path)
	if err != nil {
		return vault.ExportDetails{}, service.exportReadError(err)
	}
	return details, nil
}

func (service *Service) OpenVaultExport(ctx context.Context, path, password string) (TransferPreview, error) {
	openedExport, payloadJSON, err := service.vault.ReadExport(path, password)
	if err != nil {
		return TransferPreview{}, service.exportReadError(err)
	}
	payload, err := transferstore.Decode(payloadJSON)
	clear(payloadJSON)
	if errors.Is(err, transferstore.ErrUnsupportedVersion) {
		return TransferPreview{}, transferError("This export is from a newer version. Update the app to import it.", err)
	}
	if err != nil {
		service.logger.Warn("could not read the export data", "operation", "vault-import", "error", err)
		return TransferPreview{}, transferError("The export file is damaged.", err)
	}
	if _, err := appsettings.Decode(payload.Settings); err != nil {
		service.logger.Warn("could not read the exported settings", "operation", "vault-import", "error", err)
		return TransferPreview{}, transferError("Could not read the settings in this export. Update the app and try again.", err)
	}
	preview, err := service.transferPreview(ctx, payload, openedExport.CreatedAtMs)
	if err != nil {
		return TransferPreview{}, err
	}
	preview.ID, err = newImportBatchID()
	if err != nil {
		return TransferPreview{}, transferError("Could not open the export. Try again.", err)
	}
	service.storePendingTransfer(&pendingTransfer{id: preview.ID, payload: payload})
	service.logger.Info("export opened for import", "operation", "vault-import", "accounts", len(payload.Accounts))
	return preview, nil
}

func (service *Service) exportReadError(err error) error {
	switch {
	case errors.Is(err, vault.ErrExportPassword):
		return transferError("The export password is incorrect, or the file is damaged.", err)
	case errors.Is(err, vault.ErrUnsupportedExport):
		return transferError("This export is from a newer version. Update the app to import it.", err)
	case errors.Is(err, vault.ErrInvalidExport):
		return transferError("This file is not a valid export.", err)
	}
	service.logger.Warn("could not read the export file", "operation", "vault-import", "error", err)
	return transferError("Could not read the export file. Try again.", err)
}

func (service *Service) transferPreview(ctx context.Context, payload transferstore.Payload, exportedAtMs int64) (TransferPreview, error) {
	preview := TransferPreview{ExportedAtMs: exportedAtMs, Accounts: make([]TransferAccount, 0, len(payload.Accounts)), Bookmarks: len(payload.Bookmarks), SavedPrivateServers: len(payload.SavedPrivateServers)}
	for _, account := range payload.Accounts {
		_, err := service.accountRepository.FindByRobloxUserID(ctx, account.RobloxUserID)
		if err != nil && !errors.Is(err, accounts.ErrNotFound) {
			return TransferPreview{}, mapRepositoryError(err)
		}
		preview.Accounts = append(preview.Accounts, TransferAccount{
			RobloxUserID: account.RobloxUserID,
			Username:     transferUsername(account),
			DisplayName:  account.DisplayName,
			Existing:     err == nil,
			Favorite:     account.Favorite,
			Tags:         account.Tags,
		})
	}
	userIDs := make([]int64, len(preview.Accounts))
	for index, account := range preview.Accounts {
		userIDs[index] = account.RobloxUserID
	}
	images := service.avatarURLs(ctx, userIDs)
	for index := range preview.Accounts {
		preview.Accounts[index].AvatarURL = images[preview.Accounts[index].RobloxUserID]
	}
	bookmarks, err := service.placeRepository.List(ctx)
	if err != nil {
		return TransferPreview{}, mapRepositoryError(err)
	}
	for _, place := range payload.Bookmarks {
		if !slices.ContainsFunc(bookmarks, func(bookmark games.Place) bool { return bookmark.PlaceID == place.PlaceID }) {
			preview.NewBookmarks++
		}
	}
	saved, err := service.placeRepository.AllPrivateServers(ctx)
	if err != nil {
		return TransferPreview{}, mapRepositoryError(err)
	}
	for _, server := range payload.SavedPrivateServers {
		if !slices.ContainsFunc(saved, func(existing games.SavedPrivateServer) bool {
			return existing.PlaceID == server.PlaceID && existing.AccessCode == server.AccessCode && existing.LinkCode == server.LinkCode
		}) {
			preview.NewSavedPrivateServers++
		}
	}
	return preview, nil
}

func (service *Service) ImportVaultExport(ctx context.Context, transferID string, request TransferRequest) (TransferResult, error) {
	if !service.vaultChangeMutex.TryLock() {
		return TransferResult{}, vaultBusyError()
	}
	defer service.vaultChangeMutex.Unlock()

	for _, section := range request.SettingsSections {
		if !slices.Contains(appsettings.Sections, section) {
			return TransferResult{}, transferError("The selected settings are invalid.", nil)
		}
	}
	pending, ok := service.takePendingTransfer(transferID)
	if !ok {
		return TransferResult{}, transferError("The opened export expired. Open it again.", nil)
	}
	defer clearPendingTransfer(pending)
	switch request.Mode {
	case TransferOverwrite:
		return service.overwriteVaultData(ctx, pending)
	case TransferMerge:
		return service.mergeVaultData(ctx, pending, request)
	default:
		return TransferResult{}, transferError("The import mode is invalid.", nil)
	}
}

func (service *Service) DiscardVaultExport(transferID string) {
	if pending, ok := service.takePendingTransfer(transferID); ok {
		clearPendingTransfer(pending)
	}
}

func (service *Service) overwriteVaultData(ctx context.Context, pending *pendingTransfer) (TransferResult, error) {
	logger := service.logger.With("operation", "vault-import", "mode", TransferOverwrite)
	if err := service.vault.CreateBackup(ctx); err != nil {
		logger.Error("could not back up the vault before replacing it", "error", err)
		return TransferResult{}, transferError("Could not back up the current vault, so the app imported nothing. Check free disk space and try again.", err)
	}
	removed, err := service.transfers.Replace(ctx, pending.payload, pendingSettings(pending, appsettings.Sections))
	if err != nil {
		logger.Error("could not replace the vault data", "error", err)
		return TransferResult{}, transferError("Could not import the export. Nothing changed. Try again.", err)
	}
	service.clearPendingImports()
	for _, accountID := range removed {
		service.sessions.Remove(accountID)
		service.browser.DetachAccount(accountID, "An import replaced the vault. This browser no longer syncs with it.")
		service.events.send("account:removed", struct {
			AccountID int64 `json:"accountId"`
		}{AccountID: accountID})
	}
	settings := service.finishSettingsImport(ctx, logger)
	service.events.credentialBackupChanged(service.refreshCredentialBackup(ctx, logger, false))
	return TransferResult{Added: len(pending.payload.Accounts), Bookmarks: len(pending.payload.Bookmarks), SavedPrivateServers: len(pending.payload.SavedPrivateServers), KeptCookies: []TransferKeptCookie{}, Settings: settings}, nil
}

func (service *Service) mergeVaultData(ctx context.Context, pending *pendingTransfer, request TransferRequest) (TransferResult, error) {
	logger := service.logger.With("operation", "vault-import", "mode", TransferMerge)
	selected, err := selectedTransferAccounts(pending.payload.Accounts, request.RobloxUserIDs)
	if err != nil {
		return TransferResult{}, err
	}
	if len(selected) == 0 && !request.Bookmarks && !request.SavedPrivateServers && len(request.SettingsSections) == 0 {
		return TransferResult{}, transferError("Select something to import.", nil)
	}
	replacements, kept, err := service.validateTransferCookies(ctx, selected)
	if err != nil {
		return TransferResult{}, err
	}
	input := transferstore.MergeInput{Accounts: selected, Replacements: replacements, Settings: pendingSettings(pending, request.SettingsSections)}
	if request.Bookmarks {
		input.Bookmarks = pending.payload.Bookmarks
	}
	if request.SavedPrivateServers {
		input.SavedPrivateServers = pending.payload.SavedPrivateServers
	}
	merged, err := service.transfers.Merge(ctx, input)
	if err != nil {
		logger.Error("could not merge the vault data", "error", err)
		return TransferResult{}, transferError("Could not import the export. Nothing changed. Try again.", err)
	}
	for _, record := range merged.Replaced {
		if err := service.sessions.ApplyRotation(record); err != nil {
			logger.Warn("imported cookie saved, but the account changed before the app applied it", "account_id", record.AccountID, "error", err)
		}
		service.browser.DetachAccount(record.AccountID, "The saved cookie changed. This browser no longer syncs with it.")
	}
	settings := TransferSettingsSkipped
	if input.Settings != nil {
		settings = service.finishSettingsImport(ctx, logger)
	}
	if len(merged.Replaced) > 0 {
		service.events.credentialBackupChanged(service.refreshCredentialBackup(ctx, logger, true))
	}
	return TransferResult{
		Added:               len(merged.Added),
		Updated:             len(merged.Updated) + len(merged.Replaced),
		KeptCookies:         kept,
		Bookmarks:           merged.Bookmarks,
		SavedPrivateServers: merged.SavedPrivateServers,
		Settings:            settings,
	}, nil
}

func pendingSettings(pending *pendingTransfer, sections []appsettings.Section) *transferstore.PendingSettings {
	if len(sections) == 0 {
		return nil
	}
	names := make([]string, len(sections))
	for index, section := range sections {
		names[index] = string(section)
	}
	return &transferstore.PendingSettings{Data: pending.payload.Settings, Sections: names}
}

func (service *Service) finishSettingsImport(ctx context.Context, logger *slog.Logger) TransferSettingsStatus {
	if err := service.applyPendingSettings(ctx); err != nil {
		logger.Warn("imported settings will be saved on the next unlock", "error", err)
		return TransferSettingsPending
	}
	return TransferSettingsImported
}

// applyPendingSettings saves settings that an import committed to the vault. It runs after each import and each unlock,
// so imported settings are saved even if the application stopped after the vault transaction.
func (service *Service) applyPendingSettings(ctx context.Context) error {
	pending, err := service.transfers.PendingSettings(ctx)
	if err != nil || pending == nil {
		return err
	}
	settings, err := appsettings.Decode(pending.Data)
	if err != nil {
		if clearError := service.transfers.ClearPendingSettings(ctx); clearError != nil {
			return errors.Join(err, clearError)
		}
		return fmt.Errorf("decode pending settings: %w", err)
	}
	sections := make([]appsettings.Section, len(pending.Sections))
	for index, section := range pending.Sections {
		sections[index] = appsettings.Section(section)
		// An import saved before settings version 3 names the online status
		// section presence.
		if section == "presence" {
			sections[index] = appsettings.SectionOnlineStatus
		}
	}
	if err := service.settings.Import(settings, sections); err != nil {
		return fmt.Errorf("save imported settings: %w", err)
	}
	if slices.Contains(sections, appsettings.SectionLogging) {
		if err := service.applyLoggingSettings(); err != nil {
			service.logger.Warn("could not apply the imported logging settings", "operation", "vault-import", "error", err)
		}
	}
	if slices.Contains(sections, appsettings.SectionRoblox) {
		service.launchMutex.Lock()
		service.multiClient.SetEnabled(service.settings.Roblox().MultiClient)
		service.launchMutex.Unlock()
	}
	if err := service.transfers.ClearPendingSettings(ctx); err != nil {
		return fmt.Errorf("clear saved settings import: %w", err)
	}
	return nil
}

func selectedTransferAccounts(available []transferstore.Account, robloxUserIDs []int64) ([]transferstore.Account, error) {
	wanted := make(map[int64]struct{}, len(robloxUserIDs))
	for _, userID := range robloxUserIDs {
		if _, duplicate := wanted[userID]; duplicate {
			return nil, transferError("The selected accounts are invalid. Open the export again.", nil)
		}
		wanted[userID] = struct{}{}
	}
	selected := make([]transferstore.Account, 0, len(wanted))
	for _, account := range available {
		if _, ok := wanted[account.RobloxUserID]; ok {
			selected = append(selected, account)
		}
	}
	if len(selected) != len(wanted) {
		return nil, transferError("The selected accounts are invalid. Open the export again.", nil)
	}
	return selected, nil
}

// validateTransferCookies checks each imported cookie that differs from the saved one, so a stale export never replaces a working login.
func (service *Service) validateTransferCookies(ctx context.Context, selected []transferstore.Account) (map[int64]transferstore.Replacement, []TransferKeptCookie, error) {
	candidates := make([]transferstore.Account, 0, len(selected))
	for _, account := range selected {
		existing, err := service.accountRepository.FindByRobloxUserID(ctx, account.RobloxUserID)
		if errors.Is(err, accounts.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, nil, mapRepositoryError(err)
		}
		session, err := service.accountRepository.GetSession(ctx, existing.ID)
		if err != nil {
			return nil, nil, mapRepositoryError(err)
		}
		if session.Roblosecurity != account.Cookie {
			candidates = append(candidates, account)
		}
	}
	replacements := make(map[int64]transferstore.Replacement, len(candidates))
	kept := []TransferKeptCookie{}
	if len(candidates) == 0 {
		return replacements, kept, nil
	}
	cookies := make([]string, len(candidates))
	for index, account := range candidates {
		cookies[index] = account.Cookie
	}
	validationContext, finishValidation := service.beginValidation(ctx)
	outcomes := service.validateImportInputs(validationContext, cookies)
	finishValidation()
	for index, outcome := range outcomes {
		account := candidates[index]
		switch {
		case outcome.err != nil:
			_, reason := importErrorDetails(outcome.err)
			kept = append(kept, TransferKeptCookie{Username: transferUsername(account), Reason: reason})
		case outcome.validation.Identity.RobloxUserID != account.RobloxUserID:
			kept = append(kept, TransferKeptCookie{Username: transferUsername(account), Reason: "The imported cookie belongs to a different Roblox account."})
		default:
			replacements[account.RobloxUserID] = transferstore.Replacement{Identity: outcome.validation.Identity, Cookie: outcome.validation.Cookie, ExpiresAt: outcome.validation.ExpiresAt}
		}
		outcomes[index] = importValidationOutcome{}
	}
	return replacements, kept, nil
}

func transferUsername(account transferstore.Account) string {
	if account.Username != "" {
		return account.Username
	}
	return fmt.Sprintf("User %d", account.RobloxUserID)
}

func (service *Service) storePendingTransfer(pending *pendingTransfer) {
	pending.timer = time.AfterFunc(transferPreviewTTL, func() { service.DiscardVaultExport(pending.id) })
	service.transferMutex.Lock()
	previous := service.pendingTransfer
	service.pendingTransfer = pending
	service.transferMutex.Unlock()
	if previous != nil {
		clearPendingTransfer(previous)
	}
}

func (service *Service) takePendingTransfer(transferID string) (*pendingTransfer, bool) {
	service.transferMutex.Lock()
	defer service.transferMutex.Unlock()
	pending := service.pendingTransfer
	if pending == nil || transferID == "" || pending.id != transferID {
		return nil, false
	}
	service.pendingTransfer = nil
	return pending, true
}

func (service *Service) discardPendingTransfer() {
	service.transferMutex.Lock()
	pending := service.pendingTransfer
	service.pendingTransfer = nil
	service.transferMutex.Unlock()
	if pending != nil {
		clearPendingTransfer(pending)
	}
}

func clearPendingTransfer(pending *pendingTransfer) {
	if pending.timer != nil {
		pending.timer.Stop()
	}
	clear(pending.payload.Accounts)
	clear(pending.payload.Settings)
	pending.payload = transferstore.Payload{}
}

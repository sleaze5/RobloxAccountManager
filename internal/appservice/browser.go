package appservice

import (
	"context"
	"errors"
	"net/url"

	"github.com/sleaze5/RobloxAccountManager/internal/browser"
	"github.com/sleaze5/RobloxAccountManager/internal/gamelaunch"
	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/robloxmulti"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/vault"
)

func (service *Service) GetBrowserState() browser.Snapshot {
	return service.browser.Snapshot()
}

func (service *Service) GetBrowserShutdownEffects() browser.ShutdownEffects {
	return service.browser.Effects()
}

func (service *Service) DownloadBrowserRuntime(ctx context.Context) error {
	return service.browser.DownloadRuntime(context.WithoutCancel(ctx), false)
}

func (service *Service) CancelBrowserRuntimeDownload() {
	service.runtime.CancelDownload()
}

func (service *Service) RedownloadBrowserRuntime(ctx context.Context) error {
	return service.browser.DownloadRuntime(context.WithoutCancel(ctx), true)
}

func (service *Service) RemoveBrowserRuntime() error {
	return service.browser.RemoveRuntime()
}

func (service *Service) StartLoginBrowser(ctx context.Context) (browser.SessionState, error) {
	if !service.vault.Unlocked() {
		return browser.SessionState{}, mapRepositoryError(vault.ErrLocked)
	}
	return service.browser.StartLogin(ctx)
}

func (service *Service) OpenAccountBrowser(ctx context.Context, accountID int64, pageURL string) (browser.SessionState, error) {
	if !service.vault.Unlocked() {
		return browser.SessionState{}, mapRepositoryError(vault.ErrLocked)
	}
	address, err := url.Parse(pageURL)
	if err != nil || !roblox.IsRobloxURL(address) {
		return browser.SessionState{}, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "browser-open", Message: "The browser opens only Roblox pages.", Cause: err}
	}
	return service.browser.OpenAccount(ctx, accountID, address.String())
}

func (service *Service) FocusBrowserSession(sessionID string) error {
	return service.browser.Focus(sessionID)
}
func (service *Service) CloseBrowserSession(sessionID string) error {
	return service.browser.Close(sessionID)
}
func (service *Service) CloseAllLoginBrowsers() { service.browser.CloseAllLogin() }
func (service *Service) SaveBrowserCandidates(ctx context.Context, selected []string) (browser.SaveResult, error) {
	return service.browser.SaveCandidates(ctx, selected)
}
func (service *Service) DiscardBrowserCandidates() { service.browser.DiscardCandidates() }
func (service *Service) RetryBrowserCleanup()      { service.browser.RetryCleanup() }

func (service *Service) LaunchBrowserGame(ctx context.Context, sessionID, protocolURL string) {
	if ctx.Err() != nil || !service.vault.Unlocked() {
		return
	}
	ctx = logging.StartOperation(ctx, "launch")
	logger := service.logger.With("operation", "browser-game-launch", "session_id", sessionID)
	if err := gamelaunch.ValidateBrowserProtocolURL(protocolURL); err != nil {
		logger.WarnContext(ctx, "invalid browser game launch rejected", "error", err)
		service.events.browserLaunchFailed(sessionID, "The browser sent an invalid game link. Try joining again.")
		return
	}
	err := service.serializeLaunch(ctx, func() error {
		if err := service.launcher.RequirePlayer(gamelaunch.Request{}); err != nil {
			return browserGameStartError(err)
		}
		shouldClean := service.shouldCleanBeforeLaunch()
		return service.executeLaunch(ctx, shouldClean, service.replacementConfirmation(shouldClean), func() error {
			if err := service.launcher.LaunchProtocol(ctx, protocolURL); err != nil {
				return browserGameStartError(err)
			}
			return nil
		})
	})
	if err != nil {
		var failure *roblox.Error
		if errors.Is(err, robloxmulti.ErrLaunchCanceled) || ctx.Err() != nil || errors.As(err, &failure) && failure.Kind == roblox.KindCanceled {
			logger.InfoContext(ctx, "browser game launch canceled")
			return
		}
		message := "Could not start Roblox. Try again."
		if errors.As(err, &failure) {
			message = failure.Message
		}
		logger.WarnContext(ctx, "could not launch the browser game", "error_message", message)
		service.events.browserLaunchFailed(sessionID, message)
		return
	}
	logger.InfoContext(ctx, "browser game launched")
}

func browserGameStartError(err error) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "browser-game-launch", Message: userLaunchMessage(err, "Could not start Roblox. Check that Roblox is installed and try joining again."), Cause: err}
}

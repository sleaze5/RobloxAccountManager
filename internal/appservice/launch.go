package appservice

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/gamelaunch"
	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/robloxmulti"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
)

type AccountLaunchFailure struct {
	AccountID int64  `json:"accountId"`
	Message   string `json:"message"`
}

type LaunchResult struct {
	Launched []int64                `json:"launched"`
	Failures []AccountLaunchFailure `json:"failures"`
	Canceled bool                   `json:"canceled"`
}

func (service *Service) LaunchAccounts(ctx context.Context, accountIDs []int64, input gamelaunch.Input) (LaunchResult, error) {
	launchResult := LaunchResult{Launched: []int64{}, Failures: []AccountLaunchFailure{}}
	if _, err := gamelaunch.Parse(input); err != nil {
		return launchResult, launchPreparationError(err)
	}
	if err := service.launcher.RequirePlayer(gamelaunch.Request{DirectLaunch: input.DirectLaunch, PlayerPath: input.PlayerPath}); err != nil {
		err = playerStartError(err)
		logLaunchResult(ctx, service.logger.With("operation", "game-launch", "account_count", len(accountIDs)), "game-launch", "find-player", err)
		return launchResult, err
	}
	err := service.serializeLaunch(ctx, func() error {
		shouldClean := service.shouldCleanBeforeLaunch()
		if len(accountIDs) > 1 {
			approved, err := service.confirmBatchLaunch(ctx, len(accountIDs), shouldClean)
			if err != nil || !approved {
				launchResult.Canceled = true
				return err
			}
			// Approving a batch while cleaning is on skips cleaning for this
			// batch only, because each cleaning would close the previous game.
			shouldClean = false
		}
		for _, accountID := range accountIDs {
			if ctx.Err() != nil || !service.vault.Unlocked() {
				launchResult.Canceled = true
				break
			}
			err := service.launchAccount(ctx, accountID, input, shouldClean)
			if errors.Is(err, robloxmulti.ErrLaunchCanceled) {
				launchResult.Canceled = true
				break
			}
			if err != nil {
				message := "Could not launch the account. Try again."
				if failure, ok := errors.AsType[*roblox.Error](err); ok {
					message = failure.Message
				}
				launchResult.Failures = append(launchResult.Failures, AccountLaunchFailure{AccountID: accountID, Message: message})
				continue
			}
			launchResult.Launched = append(launchResult.Launched, accountID)
		}
		return nil
	})
	return launchResult, err
}

func (service *Service) serializeLaunch(ctx context.Context, action func() error) error {
	service.launchMutex.Lock()
	defer service.launchMutex.Unlock()
	if ctx.Err() != nil || !service.vault.Unlocked() {
		return launchError(roblox.KindCanceled, "The launch was canceled or the vault is locked. Unlock the vault and try again.")
	}
	return action()
}

func (service *Service) executeLaunch(ctx context.Context, shouldClean bool, confirm func(context.Context, int, bool) (bool, error), action func() error) error {
	if err := service.multiClient.PrepareForLaunch(ctx, confirm); err != nil {
		if errors.Is(err, robloxmulti.ErrLaunchCanceled) {
			return err
		}
		if failure, ok := errors.AsType[*roblox.Error](err); ok {
			return failure
		}
		return launchPreparationError(err)
	}
	if shouldClean {
		if err := service.cleanBeforeLaunch(ctx); err != nil {
			return err
		}
	}
	if err := service.elevatedHelper.WaitForStoppedTask(ctx); err != nil {
		return launchError(roblox.KindCanceled, "Roblox is still being cleaned. Try again later.")
	}
	if ctx.Err() != nil || !service.vault.Unlocked() {
		return launchError(roblox.KindCanceled, "The launch was canceled or the vault is locked. Unlock the vault and try again.")
	}
	if err := action(); err != nil {
		return err
	}
	service.multiClient.AfterLaunch()
	return nil
}

func (service *Service) confirmBatchLaunch(ctx context.Context, count int, shouldClean bool) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if shouldClean {
		return service.confirmLaunch(ctx, LaunchConfirmation{AccountCount: count, IsCleaningBeforeLaunch: true})
	}
	state := service.multiClient.Snapshot()
	if state.Enabled && state.Ready {
		return true, nil
	}
	return service.confirmLaunch(ctx, LaunchConfirmation{
		AccountCount: count, MultiClientEnabled: state.Enabled, MultiClientMessage: state.Message,
	})
}

func (service *Service) launchAccount(ctx context.Context, accountID int64, input gamelaunch.Input, shouldClean bool) error {
	return service.runLaunchOperation(ctx, accountID, input, "game-launch", func(ctx context.Context, ticket func() (string, error), browserID string, target gamelaunch.Request) error {
		confirm := func(ctx context.Context, count int, multiClient bool) (bool, error) {
			approved, err := service.replacementConfirmation(shouldClean)(ctx, count, multiClient)
			if err != nil || !approved {
				return approved, err
			}
			_, err = ticket()
			return true, err
		}
		return service.executeLaunch(ctx, shouldClean, confirm, func() error {
			authenticationTicket, err := ticket()
			if err != nil {
				return err
			}
			if err := service.launcher.Launch(ctx, authenticationTicket, browserID, target); err != nil {
				return playerStartError(err)
			}
			return nil
		})
	})
}

func (service *Service) CopyLaunchOptions(ctx context.Context, accountIDs []int64, input gamelaunch.Input, copyText func(string) bool) error {
	commands := make([]string, 0, len(accountIDs))
	sessions := make([]roblox.SessionSnapshot, 0, len(accountIDs))
	for _, accountID := range accountIDs {
		session, err := service.sessions.Snapshot(accountID)
		if err != nil {
			return err
		}
		sessions = append(sessions, session)
		command, err := service.accountLaunchOptions(ctx, accountID, input)
		if err != nil {
			return err
		}
		commands = append(commands, command)
	}
	for _, session := range sessions {
		if err := service.checkClipboardAccount(ctx, session.AccountID); err != nil {
			return err
		}
		if session.Context.Err() != nil || !service.sessions.VersionCurrent(session.AccountID, session.SecretVersion) {
			return clipboardError("An account changed. Try again.")
		}
	}
	if !copyText(strings.Join(commands, "\n")) {
		service.logger.Warn("could not copy the launch options", "operation", "copy-launch-options", "account_count", len(accountIDs))
		return clipboardError("Could not copy the launch options. Try again.")
	}
	return nil
}

func (service *Service) accountLaunchOptions(ctx context.Context, accountID int64, input gamelaunch.Input) (string, error) {
	var command string
	err := service.runLaunchOperation(ctx, accountID, input, "copy-launch-options", func(ctx context.Context, ticket func() (string, error), browserID string, target gamelaunch.Request) error {
		authenticationTicket, err := ticket()
		if err != nil {
			return err
		}
		command, err = service.launcher.CommandLine(ctx, authenticationTicket, browserID, target)
		if err != nil {
			return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "copy-launch-options", Message: userLaunchMessage(err, "Could not prepare the launch options. Check that Roblox is installed and try again."), Cause: err}
		}
		if ctx.Err() != nil {
			return launchError(roblox.KindCanceled, "The account session changed. Try again.")
		}
		return nil
	})
	return command, err
}

func (service *Service) runLaunchOperation(ctx context.Context, accountID int64, input gamelaunch.Input, operation string, action func(context.Context, func() (string, error), string, gamelaunch.Request) error) (operationError error) {
	ctx = logging.StartOperation(ctx, "launch")
	logger := service.logger.With("operation", operation, "account_id", accountID)
	stage := "parse-input"
	defer func() {
		logLaunchResult(ctx, logger, operation, stage, operationError)
	}()
	target, err := gamelaunch.Parse(input)
	if err != nil {
		return launchPreparationError(err)
	}
	logger = logger.With("method", input.Method, "share_type", target.ShareType, "has_destination", target.HasDestination())
	stage = "account-session"
	session, err := service.sessions.Snapshot(accountID)
	if err != nil {
		return err
	}
	if session.State == accounts.StateDisabled {
		return launchError(roblox.KindForbidden, "Network use is disabled for this account.")
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	stop := context.AfterFunc(session.Context, cancel)
	defer stop()
	if session.Context.Err() != nil {
		cancel()
	}
	logger.DebugContext(ctx, "preparing Roblox launch")
	if input.Method == gamelaunch.MethodUser && target.HasDestination() {
		stage = "resolve-user"
		target, err = service.resolveLaunchUser(ctx, accountID, target, input.ResolveCurrentGame)
	} else {
		stage = "resolve-link"
		target, err = service.gameLinks.Resolve(ctx, accountID, session.SecretVersion, target)
	}
	if err != nil {
		return err
	}
	target.Teleport = input.Teleport
	target.DirectLaunch = input.DirectLaunch
	target.PlayerPath = input.PlayerPath
	if launchData := strings.TrimSpace(input.LaunchData); launchData != "" {
		if !target.HasDestination() {
			return launchError(roblox.KindProtocol, "Enter a game to join to use custom launch data.")
		}
		target.LaunchData = launchData
	}
	var ticketValue string
	loadTicket := func() (string, error) {
		if ticketValue == "" {
			stage = "authentication-ticket"
			ticket, err := service.authentication.AuthenticationTicket(ctx, accountID)
			if err != nil {
				return "", err
			}
			ticketValue = ticket.Value()
		}
		stage = "validate-session"
		if ctx.Err() != nil || !service.vault.Unlocked() || !service.sessions.VersionCurrent(accountID, session.SecretVersion) {
			return "", launchError(roblox.KindCanceled, "The launch ended or the account session changed. Try again.")
		}
		stage = operation
		return ticketValue, nil
	}
	stage = "prepare-launch"
	return action(ctx, loadTicket, session.BrowserID, target)
}

func (service *Service) resolveLaunchUser(ctx context.Context, accountID int64, target gamelaunch.Request, resolveCurrentGame bool) (gamelaunch.Request, error) {
	userID := target.UserID
	if target.Username != "" {
		var err error
		userID, err = service.users.UserIDFromUsername(ctx, target.Username, false)
		if err != nil {
			return gamelaunch.Request{}, err
		}
	}
	if !resolveCurrentGame {
		return gamelaunch.Request{UserID: userID}, nil
	}
	onlineStatuses, err := service.onlineStatuses.AccountOnlineStatuses(ctx, []robloxservices.OnlineStatusTarget{{AccountID: accountID, RobloxUserID: userID}})
	if err != nil {
		return gamelaunch.Request{}, err
	}
	if len(onlineStatuses) != 1 {
		return gamelaunch.Request{}, launchError(roblox.KindProtocol, "Roblox did not return this user's current server.")
	}
	onlineStatus := onlineStatuses[0]
	if onlineStatus.StatusType != robloxservices.OnlineStatusTypeInGame || onlineStatus.PlaceID == nil || *onlineStatus.PlaceID <= 0 || onlineStatus.ServerID == "" {
		return gamelaunch.Request{}, launchError(roblox.KindProtocol, "This user has no server that you can see and join. The user can be offline, or privacy settings can hide the server.")
	}
	resolved, err := gamelaunch.Parse(gamelaunch.Input{Method: gamelaunch.MethodPlace, PlaceID: strconv.FormatInt(*onlineStatus.PlaceID, 10), ServerID: onlineStatus.ServerID})
	if err != nil {
		return gamelaunch.Request{}, launchError(roblox.KindProtocol, "Roblox returned an invalid server for this user. Try again.")
	}
	return resolved, nil
}

func userLaunchMessage(err error, fallback string) string {
	var clientError *gamelaunch.ClientError
	if errors.As(err, &clientError) && clientError.Message != "" {
		return clientError.Message
	}
	if errors.Is(err, gamelaunch.ErrDesktopUnavailable) {
		return "Could not launch Roblox without administrator permissions. Restart Windows Explorer normally and try again."
	}
	return fallback
}

func playerStartError(err error) error {
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "game-launch", Message: userLaunchMessage(err, "Could not start Roblox Player. Check that Roblox is installed and try again."), Cause: err}
}

func launchError(kind roblox.ErrorKind, message string) error {
	return &roblox.Error{Kind: kind, Endpoint: "game-launch", Message: message}
}

func launchPreparationError(err error) *roblox.Error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return &roblox.Error{Kind: roblox.KindCanceled, Endpoint: "game-launch", Message: "The launch was canceled or timed out. Try again."}
	}
	return &roblox.Error{Kind: roblox.KindProtocol, Endpoint: "game-launch", Message: userLaunchMessage(err, "Could not read the launch details. Try again."), Cause: err}
}

func logLaunchResult(ctx context.Context, logger *slog.Logger, operation, stage string, launchError error) {
	if errors.Is(launchError, robloxmulti.ErrLaunchCanceled) {
		logger.InfoContext(ctx, "Roblox launch canceled")
		return
	}
	if launchError == nil {
		logger.InfoContext(ctx, "Roblox launch operation completed")
		return
	}
	kind, status, code := roblox.KindProtocol, 0, 0
	endpoint, message := operation, "The launch failed before a Roblox response was available."
	if remote, ok := errors.AsType[*roblox.Error](launchError); ok {
		kind, status, code = remote.Kind, remote.Status, remote.RobloxCode
		endpoint, message = remote.Endpoint, remote.Message
	}
	// Do not log Cause: transport and process errors can include secret URLs.
	logger.WarnContext(ctx, "could not launch Roblox", "stage", stage, "endpoint", endpoint, "error_kind", kind, "status", status, "roblox_code", code, "error_message", message)
}

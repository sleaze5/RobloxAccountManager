package appservice

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
)

// beginFeatureOperation begins an account session for one operation of a
// feature. The context carries a new operation ID, and the logger writes to the
// module of the feature.
func (service *Service) beginFeatureOperation(parent context.Context, accountID int64, feature, operation string) (context.Context, int64, *slog.Logger, func(), error) {
	ctx, version, done, err := service.beginAccountSession(parent, accountID, feature)
	if err != nil {
		return nil, 0, nil, nil, err
	}
	ctx = logging.StartOperation(ctx, feature)
	logger := service.logs.Module("application."+feature).With("operation", operation, "account_id", accountID)
	return ctx, version, logger, done, nil
}

func (service *Service) beginAccountSession(parent context.Context, accountID int64, endpoint string) (context.Context, int64, func(), error) {
	if accountID <= 0 {
		return nil, 0, nil, &roblox.Error{Kind: roblox.KindProtocol, Endpoint: endpoint, Message: "Select an account first."}
	}
	if !service.vault.Unlocked() {
		return nil, 0, nil, &roblox.Error{Kind: roblox.KindVaultLocked, Endpoint: endpoint, Message: "The vault is locked. Unlock it first."}
	}
	snapshot, err := service.sessions.Snapshot(accountID)
	if err != nil {
		return nil, 0, nil, err
	}
	ctx, cancel := context.WithTimeout(parent, 75*time.Second)
	stop := context.AfterFunc(snapshot.Context, cancel)
	if snapshot.Context.Err() != nil {
		cancel()
	}
	return ctx, snapshot.SecretVersion, func() { stop(); cancel() }, nil
}

// Roblox can rotate the cookie several times in a row, such as when many
// requests start at once.
const maximumReadsAcrossRotations = 3

// readAcrossRotation runs read again when the cookie rotated during it, because
// a rotation ends the requests of the previous session.
func readAcrossRotation[Snapshot any](ctx context.Context, service *Service, accountID int64, read func() (Snapshot, error)) (Snapshot, error) {
	for attempt := 1; ; attempt++ {
		session, sessionError := service.sessions.Snapshot(accountID)
		snapshot, err := read()
		if err == nil || sessionError != nil || attempt == maximumReadsAcrossRotations || ctx.Err() != nil ||
			!service.vault.Unlocked() || session.Context.Err() == nil && service.sessions.VersionCurrent(accountID, session.SecretVersion) {
			return snapshot, err
		}
	}
}

type accountRead struct {
	source string
	fetch  func() error
}

// Session failures end the whole read because no section can succeed.
func (service *Service) runAccountReads(ctx context.Context, accountID, version int64, endpoint string, logger *slog.Logger, reads []accountRead) ([]string, error) {
	failures := make([]error, len(reads))
	var group sync.WaitGroup
	for index, read := range reads {
		group.Go(func() { failures[index] = read.fetch() })
	}
	group.Wait()
	if ctx.Err() != nil || !service.vault.Unlocked() || !service.sessions.VersionCurrent(accountID, version) {
		return nil, &roblox.Error{Kind: roblox.KindCanceled, Endpoint: endpoint, Message: "The request ended or the account changed. Refresh to try again."}
	}
	unavailable := []string{}
	for index, failure := range failures {
		if failure == nil {
			continue
		}
		kind, status := roblox.KindProtocol, 0
		if remote, ok := errors.AsType[*roblox.Error](failure); ok {
			kind, status = remote.Kind, remote.Status
		}
		logger.WarnContext(ctx, "account section unavailable", "source", reads[index].source, "error_kind", kind, "status", status)
		if kind == roblox.KindReauthRequired || kind == roblox.KindInvalidSession || kind == roblox.KindVaultLocked || kind == roblox.KindModerated {
			return nil, failure
		}
		unavailable = append(unavailable, reads[index].source)
	}
	return unavailable, nil
}

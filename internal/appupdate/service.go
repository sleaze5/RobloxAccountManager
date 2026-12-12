package appupdate

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/appmeta"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
)

const manifestURL = "https://github.com/sleaze5/RobloxAccountManager/releases/latest/download/manifest.json"

const checkTimeout = 30 * time.Second

type Status string

const (
	StatusIdle        Status = "idle"
	StatusChecking    Status = "checking"
	StatusUpToDate    Status = "up-to-date"
	StatusAvailable   Status = "available"
	StatusDownloading Status = "downloading"
	StatusReady       Status = "ready"
	StatusRestarting  Status = "restarting"
	StatusDisabled    Status = "disabled"
)

type State struct {
	Status           Status `json:"status"`
	CurrentVersion   string `json:"currentVersion"`
	AvailableVersion string `json:"availableVersion,omitempty"`
	DownloadedBytes  int64  `json:"downloadedBytes"`
	TotalBytes       int64  `json:"totalBytes"`
	Error            string `json:"error,omitempty"`
}

var errUnavailable = errors.New("updates are unavailable")

type Service struct {
	logger  *slog.Logger
	changed func()

	mutex    sync.Mutex
	updater  *updater.Updater
	state    State
	cancel   context.CancelFunc
	progress func()
}

func New(logger *slog.Logger, changed func()) *Service {
	status := StatusIdle
	if !appmeta.Release {
		status = StatusDisabled
	}
	return &Service{logger: logger, changed: changed, state: State{Status: status, CurrentVersion: appmeta.Version}}
}

func (service *Service) Start(ctx context.Context, app *application.App) {
	if !appmeta.Release {
		service.logger.Info("updates are off in development builds", "operation", "update-startup", "version", appmeta.Version)
		go service.removeLeftovers()
		return
	}
	provider, err := endpoint.New(endpoint.Config{
		URL: manifestURL,
		HTTPClient: &http.Client{Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: checkTimeout,
		}},
	})
	if err == nil {
		err = app.Updater.Init(updater.Config{
			CurrentVersion: appmeta.Version,
			Providers:      []updater.Provider{provider},
			PublicKey:      appmeta.UpdaterPublicKey,
			Window:         updater.WindowNone,
		})
	}
	if err != nil {
		service.logger.Error("could not set up the updater", "operation", "update-startup", "error", err)
		return
	}
	service.mutex.Lock()
	service.updater = app.Updater
	service.progress = app.Event.On(updater.EventDownloadProgress, service.recordProgress)
	service.mutex.Unlock()
	go service.removeLeftovers()
	go func() { _ = service.Check(ctx) }()
}

func (service *Service) Shutdown() {
	service.mutex.Lock()
	cancel, removeProgress := service.cancel, service.progress
	staged := ""
	if status := service.state.Status; service.updater != nil && (status == StatusReady || status == StatusRestarting && helperCopiedUpdate()) {
		staged = service.updater.DownloadedPath()
	}
	service.mutex.Unlock()
	if cancel != nil {
		cancel()
	}
	if removeProgress != nil {
		removeProgress()
	}
	if directory := filepath.Dir(staged); staged != "" && strings.HasPrefix(filepath.Base(directory), wailsUpdatePrefix) {
		if err := os.RemoveAll(directory); err != nil {
			service.logger.Warn("could not remove the downloaded update", "operation", "update-cleanup", "file", filepath.Base(directory), "error", err)
		}
	}
}

func (service *Service) State() State {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return service.state
}

func (service *Service) Check(ctx context.Context) error {
	service.mutex.Lock()
	if service.updater == nil {
		service.mutex.Unlock()
		return errUnavailable
	}
	switch service.state.Status {
	case StatusChecking, StatusDownloading, StatusReady, StatusRestarting, StatusDisabled:
		service.mutex.Unlock()
		return nil
	case StatusIdle, StatusUpToDate, StatusAvailable:
	}
	service.state = State{Status: StatusChecking, CurrentVersion: appmeta.Version}
	current := service.updater
	service.mutex.Unlock()
	service.changed()

	checkContext, cancel := context.WithTimeout(ctx, checkTimeout)
	release, err := current.Check(checkContext)
	cancel()
	if err == nil && release != nil {
		err = requireSignature(release)
	}
	service.finishCheck(release, err)
	return nil
}

// requireSignature rejects unsigned releases. The Wails updater verifies a
// signature only when the manifest provides one, so a manifest without
// signatures would otherwise install an unverified file.
func requireSignature(release *updater.Release) error {
	if release.Verification == nil || release.Verification.SignatureAlgo == "" || len(release.Verification.Signature) == 0 {
		return errors.New("release " + release.Version + " is not signed")
	}
	return nil
}

func (service *Service) finishCheck(release *updater.Release, err error) {
	service.mutex.Lock()
	switch {
	case err != nil:
		service.logger.Warn("could not check for updates", "operation", "update-check", "error", err)
		service.state = State{Status: StatusIdle, CurrentVersion: appmeta.Version, Error: "Could not check the updates. Check your connection and try again."}
	case release == nil:
		service.logger.Info("app is up to date", "operation", "update-check", "version", appmeta.Version)
		service.state = State{Status: StatusUpToDate, CurrentVersion: appmeta.Version}
	default:
		service.logger.Info("update available", "operation", "update-check", "version", release.Version)
		service.state = State{Status: StatusAvailable, CurrentVersion: appmeta.Version, AvailableVersion: release.Version, TotalBytes: release.Artifact.Size}
	}
	service.mutex.Unlock()
	service.changed()
}

func (service *Service) Install(ctx context.Context) error {
	service.mutex.Lock()
	if service.updater == nil {
		service.mutex.Unlock()
		return errUnavailable
	}
	if service.state.Status != StatusAvailable {
		service.mutex.Unlock()
		return errors.New("no update is available to download")
	}
	downloadContext, cancel := context.WithCancel(context.WithoutCancel(ctx))
	service.cancel = cancel
	service.state.Status = StatusDownloading
	service.state.DownloadedBytes = 0
	service.state.Error = ""
	current := service.updater
	service.mutex.Unlock()
	service.changed()

	go service.download(downloadContext, current)
	return nil
}

func (service *Service) download(ctx context.Context, current *updater.Updater) {
	err := current.DownloadAndInstall(ctx)
	service.mutex.Lock()
	switch {
	case err == nil:
		service.logger.Info("update downloaded and checked", "operation", "update-install", "version", service.state.AvailableVersion)
		service.state.Status = StatusReady
	case errors.Is(ctx.Err(), context.Canceled):
		service.logger.Info("update download canceled", "operation", "update-install", "version", service.state.AvailableVersion)
		service.state.Status = StatusAvailable
	default:
		service.logger.Warn("could not download the update", "operation", "update-install", "version", service.state.AvailableVersion, "error", err)
		service.state.Status = StatusAvailable
		service.state.Error = "Could not download or check the update. Try again."
	}
	service.cancel()
	service.cancel = nil
	service.mutex.Unlock()
	service.changed()
}

func (service *Service) CancelDownload() {
	service.mutex.Lock()
	cancel := service.cancel
	service.mutex.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (service *Service) Restart(ctx context.Context) error {
	service.mutex.Lock()
	if service.updater == nil {
		service.mutex.Unlock()
		return errUnavailable
	}
	if service.state.Status != StatusReady {
		service.mutex.Unlock()
		return errors.New("no update is ready to install")
	}
	service.state.Status = StatusRestarting
	service.state.Error = ""
	current := service.updater
	service.mutex.Unlock()
	service.changed()

	service.logger.Info("restarting to install update", "operation", "update-install", "version", service.State().AvailableVersion)
	_ = os.Setenv(helperLogVariable, helperLogPath())
	if err := current.Restart(ctx); err != nil {
		_ = os.Unsetenv(helperLogVariable)
		service.logger.Warn("could not restart to install the update", "operation", "update-install", "error", err)
		service.mutex.Lock()
		service.state.Status = StatusReady
		service.state.Error = "Could not restart the app to install the update. Try again."
		service.mutex.Unlock()
		service.changed()
	}
	return nil
}

func (service *Service) recordProgress(event *application.CustomEvent) {
	progress, ok := event.Data.(updater.Progress)
	if !ok {
		return
	}
	service.mutex.Lock()
	if service.state.Status != StatusDownloading {
		service.mutex.Unlock()
		return
	}
	service.state.DownloadedBytes = progress.Written
	if progress.Total > 0 {
		service.state.TotalBytes = progress.Total
	}
	service.mutex.Unlock()
	service.changed()
}

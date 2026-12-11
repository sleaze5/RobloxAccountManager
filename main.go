package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/sleaze5/RobloxAccountManager/internal/appdata"
	"github.com/sleaze5/RobloxAccountManager/internal/appmeta"
	"github.com/sleaze5/RobloxAccountManager/internal/appservice"
	"github.com/sleaze5/RobloxAccountManager/internal/appsettings"
	"github.com/sleaze5/RobloxAccountManager/internal/appupdate"
	"github.com/sleaze5/RobloxAccountManager/internal/bindings"
	"github.com/sleaze5/RobloxAccountManager/internal/browser"
	"github.com/sleaze5/RobloxAccountManager/internal/gamelaunch"
	"github.com/sleaze5/RobloxAccountManager/internal/integration/rbxservers"
	"github.com/sleaze5/RobloxAccountManager/internal/integration/rovalra"
	"github.com/sleaze5/RobloxAccountManager/internal/logging"
	"github.com/sleaze5/RobloxAccountManager/internal/logsexplorer"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/elevation"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/protection"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/robloxcleaner"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/robloxlogs"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/robloxmulti"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/shellidentity"
	"github.com/sleaze5/RobloxAccountManager/internal/platform/singleinstance"
	"github.com/sleaze5/RobloxAccountManager/internal/roblox"
	robloxservices "github.com/sleaze5/RobloxAccountManager/internal/roblox/services"
	accountstore "github.com/sleaze5/RobloxAccountManager/internal/storage/accounts"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/caches"
	gamestore "github.com/sleaze5/RobloxAccountManager/internal/storage/games"
	transferstore "github.com/sleaze5/RobloxAccountManager/internal/storage/transfer"
	"github.com/sleaze5/RobloxAccountManager/internal/storage/vault"
	"github.com/wailsapp/wails/v3/pkg/application"
	wailevents "github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	appupdate.HandleHelperMode()
	if isHelper, exitCode := elevation.HandleHelperMode(map[string]elevation.Task{
		robloxcleaner.CleanTaskName:       robloxcleaner.CleanTask,
		robloxmulti.KillProcessesTaskName: robloxmulti.KillProcessesTask,
	}, logging.NewConsole()); isHelper {
		os.Exit(exitCode)
	}
	if monitor, err := logging.RunCrashMonitor(); monitor {
		if err != nil {
			logging.NewConsole().Error("could not run the crash monitor", "module", "logging", "error", err)
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() (runError error) {
	launch := logging.NewLaunch()
	var instance *singleinstance.Instance
	defer func() {
		var attributes []any
		if recoveredPanic := recover(); recoveredPanic != nil {
			runError = errors.New(logging.PanicReason(recoveredPanic))
			attributes = []any{"stack", logging.PanicStack()}
		}
		launch.Finish(runError, attributes...)
		_ = instance.Close()
	}()
	launch.Begin("single-instance")
	requested, err := appdata.RequestedMode(os.Args[1:])
	if err != nil {
		return err
	}
	moveTarget, err := appdata.RequestedMove(os.Args[1:])
	if err != nil {
		return err
	}
	instance, acquired, err := acquireInstance(requested != "" || moveTarget != "")
	if err != nil {
		return err
	}
	if !acquired {
		singleinstance.ShowAlreadyRunning()
		return nil
	}
	requested, moved, moveError := moveData(launch, requested, moveTarget)
	launch.Begin("application-location")
	location, err := appdata.Inspect(requested)
	if err != nil {
		return fmt.Errorf("inspect application location: %w", err)
	}
	location.Moved = moved
	if userFacingMoveError, ok := errors.AsType[*appdata.MoveError](moveError); ok {
		location.MoveError = userFacingMoveError.Message
	}
	launch.Begin("logging")
	logSystem, err := launch.Open(location.Directory, !location.Initialized)
	if err != nil {
		return fmt.Errorf("initialize launch diagnostics: %w", err)
	}
	launch.Begin("data-paths")
	dataPaths, err := resolvePaths(location)
	if err != nil {
		return fmt.Errorf("initialize application data paths: %w", err)
	}
	launch.Begin("settings")
	settingsStore, err := loadSettings(logSystem, dataPaths.Settings, location)
	if err != nil {
		return err
	}
	logLocation(logSystem.Module("application.location"), location, requested, moveTarget, moveError)
	launch.Begin("roblox-multi-client")
	multiClient := robloxmulti.New(logSystem.Module("platform.roblox-multi-client"))
	defer multiClient.Close()
	multiClient.SetEnabled(settingsStore.Roblox().MultiClient)
	elevatedHelper := elevation.NewHelper(logSystem.Module("platform.elevation"))
	defer elevatedHelper.Close()

	launch.Begin("application-services")
	vaultManager := vault.NewManager(dataPaths, protection.New(), logSystem.Module("vault"))
	publicCache := caches.New(dataPaths.Caches, logSystem.Module("storage.caches"))
	defer func() { runError = errors.Join(runError, publicCache.Close()) }()
	repository := accountstore.NewRepository(vaultManager, logSystem.Module("storage.accounts"))
	sessions := roblox.NewSessionManager()
	sessions.SetLoader(repository.GetSession)
	events := appservice.NewEvents()
	client := roblox.NewClient(roblox.ClientOptions{
		Store:    repository,
		Sessions: sessions,
		Observer: events,
		Logger:   logSystem.Module("roblox.client"),
	})
	coreService := appservice.New(
		vaultManager,
		repository,
		sessions,
		robloxservices.NewUsers(client, publicCache),
		robloxservices.NewAccountSettings(client),
		robloxservices.NewChat(client),
		robloxservices.NewNotificationStream(client),
		robloxservices.NewAuthentication(client, logSystem.Module("roblox.auth")),
		robloxservices.NewThumbnails(client),
		robloxservices.NewClassReflection(client),
		robloxservices.NewOnlineStatuses(client),
		robloxservices.NewGameLinks(client),
		robloxservices.NewGames(client, logSystem.Module("roblox.games"), publicCache),
		robloxservices.NewPrivateServers(client),
		robloxservices.NewBadges(client),
		rovalra.New(),
		rbxservers.New(),
		gamestore.NewRepository(vaultManager, logSystem.Module("storage.games"), publicCache),
		transferstore.NewRepository(vaultManager, logSystem.Module("storage.transfer")),
		logsexplorer.NewReader(robloxlogs.Directories, logSystem.Module("logs-explorer")),
		gamelaunch.New(func() string { return settingsStore.Roblox().LinuxClient }),
		multiClient,
		elevatedHelper,
		settingsStore,
		logSystem,
		events,
		logSystem.Module("application.accounts"),
	)
	launch.Begin("browser-runtime")
	runtimeManager, err := browser.NewRuntimeManager(dataPaths, logSystem.Module("browser.runtime"))
	if err != nil {
		return fmt.Errorf("initialize browser runtime: %w", err)
	}
	browserCoordinator := browser.NewCoordinator(dataPaths, runtimeManager, coreService, logSystem.Module("browser.coordinator"), events.BrowserChanged)
	coreService.AttachBrowser(browserCoordinator, runtimeManager)
	updates := appupdate.New(logSystem.Module("application.updates"), events.UpdateChanged)
	var app *application.App
	relaunchApp := func(arguments []string) error {
		return relaunch(arguments, func() { app.Quit() })
	}
	appLocation := appservice.NewLocation(location, dataPaths, launch, relaunchApp, logSystem.Module("application.location"))
	bindingService := bindings.NewService(coreService, appLocation, updates, events, launch)

	launch.Begin("desktop-shell")
	windowMessageInterceptor, err := shellidentity.New(logSystem.Module("platform.shell"))
	if err != nil {
		return fmt.Errorf("initialize desktop identity: %w", err)
	}
	app = application.New(application.Options{
		Name:         appmeta.DisplayName,
		Description:  appmeta.Description,
		Logger:       logSystem.Module("wails"),
		ErrorHandler: runtimeErrorHandler(launch),
		PanicHandler: func(details *application.PanicDetails) {
			launch.Error("desktop runtime panicked", errors.New(logging.PanicReason(details.Error)), "stack", details.StackTrace)
			os.Exit(2)
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: gameMediaMiddleware(coreService),
		},
		Services: []application.Service{
			application.NewService(bindingService),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Windows: application.WindowsOptions{
			WndProcInterceptor: windowMessageInterceptor,
		},
		// WebKitGTK keeps its data in $XDG_DATA_HOME/<program name>, and the
		// default program name would place it in the Standard root.
		Linux: application.LinuxOptions{
			ProgramName: appmeta.Identifier,
		},
	})

	launch.Begin("window-configuration")
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                      appmeta.DisplayName,
		Width:                      1080,
		Height:                     600,
		MinWidth:                   1080,
		MinHeight:                  600,
		Frameless:                  true,
		DefaultContextMenuDisabled: true,
		BackgroundColour:           application.NewRGB(0, 0, 0),
		URL:                        "/",
		Windows: application.WindowsWindow{
			Theme: application.Dark,
			CustomTheme: application.ThemeSettings{
				DarkModeActive: &application.WindowTheme{
					BorderColour: application.NewRGBPtr(0, 0, 0),
				},
				DarkModeInactive: &application.WindowTheme{
					BorderColour: application.NewRGBPtr(0, 0, 0),
				},
			},
		},
	})
	window.OnWindowEvent(wailevents.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
		launch.Ready()
	})

	launch.Begin("desktop-runtime")
	if err := app.Run(); err != nil {
		return fmt.Errorf("run application: %w", err)
	}
	return nil
}

func moveData(launch *logging.Launch, requested, moveTarget appdata.Mode) (appdata.Mode, bool, error) {
	if moveTarget == "" {
		return requested, false, nil
	}
	launch.Begin("data-move")
	moved, err := appdata.Move(moveTarget)
	if moved {
		requested = moveTarget
	}
	return requested, moved, err
}

func loadSettings(logSystem *logging.System, path string, location appdata.Location) (*appsettings.Store, error) {
	logger := logSystem.Module("settings")
	logging.Diagnostic(logger, "loading application settings", "operation", "settings-load", "supported_format_version", appsettings.FormatVersion)
	settingsStore, err := openSettings(path, location)
	if err != nil {
		return nil, fmt.Errorf("initialize application settings: %w", err)
	}
	enabledLogLevels, err := logging.ParseLevels(settingsStore.Logging().EnabledLevelNames())
	if err != nil {
		return nil, fmt.Errorf("initialize logging settings: %w", err)
	}
	if err := logSystem.SetEnabledLevels(enabledLogLevels); err != nil {
		return nil, fmt.Errorf("apply logging settings: %w", err)
	}
	logging.Diagnostic(logger, "application settings loaded and normalized", "operation", "settings-load", "format_version", appsettings.FormatVersion, "source_format_version", settingsStore.SourceVersion(), "origin", settingsStore.Origin())
	if err := settingsStore.RecoveryError(); err != nil {
		logger.Warn("could not load the settings",
			"operation", "settings-recovery", "backup", "./storage/settings.json.bak", "recovery", "backed up the file and created defaults", "error", err)
	}
	if fields := settingsStore.ReplacedFields(); len(fields) > 0 {
		logger.Warn("invalid settings replaced with defaults", "operation", "settings-load", "fields", fields)
	}
	return settingsStore, nil
}

func relaunch(arguments []string, quit func()) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find application executable: %w", err)
	}
	command := exec.CommandContext(context.Background(), executable, arguments...)
	if err := command.Start(); err != nil {
		return fmt.Errorf("start relaunched application: %w", err)
	}
	_ = command.Process.Release()
	go quit()
	return nil
}

// gameMediaMiddleware serves game preview videos and the songs of games from
// the app's own address, and every other request from the frontend assets.
func gameMediaMiddleware(coreService *appservice.Service) application.Middleware {
	return func(next http.Handler) http.Handler {
		routes := http.NewServeMux()
		routes.HandleFunc("GET "+appservice.GameVideoPath, coreService.ServeGameVideo)
		routes.HandleFunc("GET "+appservice.GameSongPath, coreService.ServeGameSong)
		routes.Handle("/", next)
		return routes
	}
}

func runtimeErrorHandler(launch *logging.Launch) func(error) {
	return func(err error) {
		if fatal, ok := errors.AsType[*application.FatalError](err); ok {
			launch.Error("could not run the desktop runtime", fatal.Unwrap())
			return
		}
		launch.Error("desktop runtime reported an error", err)
	}
}

func logLocation(logger *slog.Logger, location appdata.Location, requested, moveTarget appdata.Mode, moveError error) {
	state := appdata.RootEmpty
	if candidate, ok := location.Candidate(location.Mode); ok {
		state = candidate.State
	}
	attributes := []any{"operation", "location-load", "mode", location.Mode, "state", state, "confirmed", location.Initialized}
	if location.Choice != appdata.ChoiceNone {
		attributes = append(attributes, "choice", location.Choice)
	}
	if requested != "" {
		attributes = append(attributes, "requested", requested)
	}
	logging.Diagnostic(logger, "data folder resolved", attributes...)
	switch {
	case moveTarget == "":
	case moveError != nil:
		logger.Error("could not move the data", "operation", "data-move", "target", moveTarget, "moved", location.Moved, "error", moveError)
	default:
		logger.Info("data moved", "operation", "data-move", "target", moveTarget)
	}
}

// After a storage choice, the previous process may still hold the lock.
func acquireInstance(restarted bool) (*singleinstance.Instance, bool, error) {
	deadline := time.Now().Add(15 * time.Second)
	for {
		instance, acquired, err := singleinstance.Acquire(appmeta.Identifier)
		if err != nil || acquired || !restarted || time.Now().After(deadline) {
			return instance, acquired, err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func resolvePaths(location appdata.Location) (appdata.Paths, error) {
	paths, err := appdata.At(location.Directory)
	if err != nil || !location.Initialized {
		return paths, err
	}
	return paths, paths.Prepare()
}

// appsettings.Open rewrites settings.json, so an unconfirmed root keeps
// defaults in memory and is never written.
func openSettings(path string, location appdata.Location) (*appsettings.Store, error) {
	if !location.Initialized {
		return appsettings.New(path), nil
	}
	return appsettings.Open(path)
}

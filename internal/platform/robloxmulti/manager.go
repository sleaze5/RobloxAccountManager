package robloxmulti

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

var ErrLaunchCancelled = errors.New("game launch canceled")

type Snapshot struct {
	Supported bool   `json:"supported"`
	Enabled   bool   `json:"enabled"`
	Ready     bool   `json:"ready"`
	Message   string `json:"message"`
}

type Manager struct {
	mutex            sync.Mutex
	logger           *slog.Logger
	enabled          bool
	closed           bool
	holder           *mutexHolder
	startError       error
	sweepStop        chan struct{}
	sweepUntil       time.Time
	lastCleanupError string
}

func New(logger *slog.Logger) *Manager {
	return &Manager{logger: logger.With("operation", "multi-client")}
}

func (manager *Manager) SetEnabled(enabled bool) {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	if !supported || manager.closed || manager.enabled == enabled {
		return
	}
	manager.enabled = enabled
	if !enabled {
		manager.stopLocked()
		manager.logger.Info("multi-client turned off")
		return
	}
	manager.holder, manager.startError = newMutexHolder(manager.logger)
	if manager.startError != nil {
		manager.logger.Warn("could not turn on multi-client", "error", manager.startError)
		return
	}
	manager.logger.Info("multi-client turned on")
	_, _ = manager.cleanupLocked()
	manager.scheduleLocked()
}

func (manager *Manager) Snapshot() Snapshot {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	return manager.snapshotLocked()
}

func (manager *Manager) PrepareForLaunch(ctx context.Context, confirm func(context.Context, int, bool) (bool, error)) error {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	for {
		if err := manager.checkLaunchLocked(ctx); err != nil {
			return err
		}
		if manager.enabled && (manager.snapshotLocked().Ready || manager.holder == nil || manager.holder.failed.Load()) {
			return manager.prepareMultiClientLocked(ctx)
		}
		players, err := capturePlayers()
		if err != nil {
			manager.logger.Warn("could not inspect Roblox before launch", "error", err)
			return errors.New("the app could not access a running Roblox client. Close Roblox, then try to join again")
		}
		if players.count() == 0 {
			players.close()
			return manager.prepareMultiClientLocked(ctx)
		}
		if err := manager.replacePlayersLocked(ctx, players, confirm); err != nil {
			return err
		}
	}
}

func (manager *Manager) replacePlayersLocked(ctx context.Context, players *playerProcesses, confirm func(context.Context, int, bool) (bool, error)) error {
	defer players.close()
	multiClient := manager.enabled
	manager.mutex.Unlock()
	approved, err := confirm(ctx, players.count(), multiClient)
	manager.mutex.Lock()
	if err != nil {
		return err
	}
	if !approved {
		return ErrLaunchCancelled
	}
	if err := manager.checkLaunchLocked(ctx); err != nil {
		return err
	}
	if manager.enabled && manager.snapshotLocked().Ready {
		return nil
	}
	if err := players.terminate(ctx, manager.logger); err != nil {
		manager.logger.Warn("could not close confirmed Roblox processes", "error", err)
		return errors.New("close Roblox manually, then try to join again")
	}
	return nil
}

func (manager *Manager) checkLaunchLocked(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if manager.closed {
		return errors.New("the app is closing. Open it again before you join a game")
	}
	return nil
}

func (manager *Manager) prepareMultiClientLocked(ctx context.Context) error {
	deadline := time.Now().Add(3 * time.Second)
	for {
		if err := manager.checkLaunchLocked(ctx); err != nil {
			return err
		}
		if !manager.enabled {
			return nil
		}
		state := manager.snapshotLocked()
		if manager.holder == nil || manager.holder.failed.Load() {
			return errors.New(state.Message)
		}
		if state.Ready {
			if present, err := manager.cleanupLocked(); err == nil && !present {
				return nil
			}
		}
		if time.Now().After(deadline) {
			if !state.Ready {
				return errors.New("close other Roblox launchers, then try to join again")
			}
			return errors.New("could not prepare Roblox for another game. Try to join again")
		}
		manager.mutex.Unlock()
		timer := time.NewTimer(100 * time.Millisecond)
		select {
		case <-ctx.Done():
		case <-timer.C:
		}
		timer.Stop()
		manager.mutex.Lock()
	}
}

func (manager *Manager) AfterLaunch() {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	if manager.enabled && !manager.closed {
		manager.scheduleLocked()
	}
}

func (manager *Manager) Close() {
	manager.mutex.Lock()
	defer manager.mutex.Unlock()
	manager.closed = true
	manager.enabled = false
	manager.stopLocked()
}

func (manager *Manager) stopLocked() {
	if manager.sweepStop != nil {
		close(manager.sweepStop)
		manager.sweepStop = nil
	}
	if manager.holder != nil {
		manager.holder.close()
		manager.holder = nil
	}
	manager.startError = nil
}

func (manager *Manager) snapshotLocked() Snapshot {
	state := Snapshot{Supported: supported, Enabled: manager.enabled}
	if !manager.enabled {
		return state
	}
	if manager.startError != nil || manager.holder == nil || manager.holder.failed.Load() {
		state.Message = "turn Multi-client off and on to try again"
		return state
	}
	if !manager.holder.owned.Load() {
		state.Message = "close all Roblox processes first"
		return state
	}
	state.Ready = true
	return state
}

func (manager *Manager) cleanupLocked() (bool, error) {
	present, err := clearSingletonEvents(manager.logger)
	message := ""
	if err != nil {
		message = err.Error()
	}
	if message != manager.lastCleanupError {
		manager.lastCleanupError = message
		if err != nil {
			manager.logger.Warn("could not clear Roblox singleton state", "error", err)
		}
	}
	return present, err
}

func (manager *Manager) scheduleLocked() {
	manager.sweepUntil = time.Now().Add(45 * time.Second)
	if manager.sweepStop != nil {
		return
	}
	stop := make(chan struct{})
	manager.sweepStop = stop
	go manager.sweep(stop)
}

func (manager *Manager) sweep(stop chan struct{}) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			manager.mutex.Lock()
			if manager.sweepStop != stop {
				manager.mutex.Unlock()
				return
			}
			if time.Now().After(manager.sweepUntil) {
				manager.sweepStop = nil
				manager.mutex.Unlock()
				return
			}
			_, _ = manager.cleanupLocked()
			manager.mutex.Unlock()
		}
	}
}

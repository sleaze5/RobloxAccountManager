package appupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const helperLogVariable = "ROBLOXACCOUNTMANAGER_UPDATE_HELPER_LOG"

const leftoverAttempts = 30

// Wails names its staging directories and helper logs with this prefix, and its
// helper removes a staging directory with it after a successful swap.
const wailsUpdatePrefix = "wails-update-"

const stagingPrefix = wailsUpdatePrefix + "robloxaccountmanager-"

func helperLogPath() string {
	return filepath.Join(os.TempDir(), fmt.Sprintf(wailsUpdatePrefix+"%d.log", os.Getpid()))
}

func (service *Service) removeLeftovers() {
	var paths []string
	if executable, err := os.Executable(); err == nil {
		paths = updateFiles(filepath.Dir(executable), filepath.Base(executable)+".old.", 0)
		service.removeStaging(filepath.Dir(installTarget(executable)))
	}
	if log := os.Getenv(helperLogVariable); log != "" {
		_ = os.Unsetenv(helperLogVariable)
		if isHelperLog(log) {
			paths = append(paths, log)
		}
	}
	for attempt := 1; len(paths) > 0; attempt++ {
		last := attempt == leftoverAttempts
		paths = service.removeAll(paths, last)
		if last {
			break
		}
		if len(paths) > 0 {
			time.Sleep(time.Second)
		}
	}
}

// The installation path can contain glob characters. Match names only in this folder.
func updateFiles(directory, prefix string, kind os.FileMode) []string {
	entries, err := os.ReadDir(directory)
	if err != nil {
		// Cleanup can wait until the next launch.
		return nil
	}
	var paths []string
	for _, entry := range entries {
		if entry.Type() == kind && hasNumericSuffix(entry.Name(), prefix) {
			paths = append(paths, filepath.Join(directory, entry.Name()))
		}
	}
	return paths
}

func (service *Service) removeStaging(directory string) {
	staged := updateFiles(directory, stagingPrefix, os.ModeDir)
	for _, path := range staged {
		if stagingStatus, err := os.Lstat(path); err != nil || !stagingStatus.IsDir() {
			continue
		}
		if err := os.RemoveAll(path); err != nil {
			service.logger.Warn("could not remove the update staging files", "operation", "update-cleanup", "file", filepath.Base(path), "error", err)
		}
	}
}

func hasNumericSuffix(name, prefix string) bool {
	suffix, ok := strings.CutPrefix(name, prefix)
	return ok && suffix != "" && strings.Trim(suffix, "0123456789") == ""
}

func isHelperLog(path string) bool {
	name, ok := strings.CutSuffix(filepath.Base(path), ".log")
	return ok && filepath.Dir(path) == filepath.Clean(os.TempDir()) &&
		hasNumericSuffix(name, wailsUpdatePrefix)
}

func (service *Service) removeAll(paths []string, last bool) []string {
	var remaining []string
	for _, path := range paths {
		err := os.Remove(path)
		switch {
		case err == nil || os.IsNotExist(err):
			service.logger.Debug("update leftover removed", "operation", "update-cleanup", "file", filepath.Base(path))
		case last:
			service.logger.Warn("could not remove the update leftover", "operation", "update-cleanup", "file", filepath.Base(path), "error", err)
		default:
			remaining = append(remaining, path)
		}
	}
	return remaining
}

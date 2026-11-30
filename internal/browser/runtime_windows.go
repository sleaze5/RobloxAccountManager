package browser

import "path/filepath"

// Chrome for Testing has no Windows ARM64 build. Windows on ARM64 runs the
// x64 build through emulation.
const (
	runtimeDownloadKey    = "win64"
	runtimeArchiveRoot    = "chrome-win64"
	runtimeArchiveLinks   = false
	runtimeExecutableName = "chrome.exe"
)

var requiredRuntimeFiles = []string{"chrome.exe", "chrome.dll", "icudtl.dat", "resources.pak", filepath.Join("locales", "en-US.pak")}

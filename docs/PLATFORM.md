# Platform

This file says which platforms the app supports, how to isolate OS-specific code, and where the app keeps its data. The rules in [ARCHITECTURE.md](./ARCHITECTURE.md) and [CODE.md](./CODE.md) also apply to platform code. [RELEASE.md](./RELEASE.md) covers builds in CI.

## Supported platforms

- Windows 10 or later: AMD64 and ARM64
- Linux AMD64 with glibc 2.38 or later
- macOS 12 or later: ARM64 for Apple silicon and AMD64 for Intel

Do not expose other architectures. Features differ by OS:

- Windows: every feature is available, including Multi-client and Roblox process control.
- Linux: the app joins games through Sober or Mocktail. Multi-client and Roblox process control are unavailable.
- macOS: Roblox process control is available. Multi-client and Portable storage are unavailable.

## Build targets

- Name each target `<os>-<arch>` after the `GOOS` and `GOARCH` values of Go.
- Write the output of each target to `dist/<os>-<arch>/`. Development and production builds share this folder.
- Add a target through its own platform modules. Do not change the shared app and frontend build.
- Keep Windows builds free of cgo, so that x64 Windows can cross-compile ARM64 with Go alone.
- Build Linux releases on Ubuntu 24.04, which sets the glibc 2.38 minimum.

## Platform isolation

A file name or package path shows whether its code is OS-specific. Put OS-specific code in one of two places:

- `<name>_<os>.go` files in a feature package, for native behavior that the package needs for its own work. Expose it through package-private functions with platform-neutral signatures, such as in `internal/gamelaunch/launch_windows.go`.
- `internal/platform/<capability>/`, for a native capability that the app uses as a feature of its own. Give it a platform-neutral API.

Name a file by the operating systems that it builds on, so that the name always matches its build constraint:

- `<name>_<os>.go`: one OS. Go applies the constraint from the name.
- `<name>_unix.go`: code that Linux and macOS share, with `//go:build linux || darwin`, or `//go:build unix` when every Unix system can use it. Put shared code here instead of a copy in `_linux.go` and `_darwin.go`.
- `<name>_other.go`: the fallback for every OS without its own file, with a `//go:build` line that excludes those operating systems, such as `//go:build !windows`.
- Never use a name that does not show the operating systems, such as `_supported.go`. If code fits none of these names, keep a copy in each `_<os>.go` file.

Follow these rules for OS-specific code:

- Keep OS APIs, such as `golang.org/x/sys/windows`, registry access, and Win32 calls, out of shared files. Keep platform code out of account and persistence logic.
- To support another OS, add `_<os>.go` files that implement the same package-private functions and platform APIs. Do not change shared code.
- Platform code must not bypass the app service, storage, Roblox integration, or Wails binding boundaries.
- Keep the Wails services and their models in platform-neutral Go files, because CI generates the frontend bindings once, on Linux.
- On Windows, do not create persistent registry entries. Reading existing registry values is allowed.

## Data storage

The app needs no installer. It keeps all of its data in one data root, in one of two storage modes:

- Portable: the folder of the executable. Moving the folder, such as to a USB drive or another computer, moves the vault too.
- Standard: the per-user app data folder of the OS, from `StandardRoot` in `internal/appdata/standard_<os>.go`. The executable can be anywhere.

Windows and Linux offer both modes. macOS offers only Standard storage, because the executable is inside the app bundle. Writing into the bundle breaks its signature, and an in-place update replaces the bundle. Never write data into the bundle.

Both modes use this layout:

```text
storage/
    settings.json
    vault/          # vault.db, vault.key, autounlock.key, recovery files, and vault creation staging
    backups/
    runtime/        # Managed browser runtime
    temp/           # Browser installation staging and temporary browser profiles
logs/
export/             # Where the export and import file dialogs open
```

- Resolve every data path through `internal/appdata`. Do not rely on the working directory or on a fixed name or location for the executable folder or the data root.
- Do not require machine-wide installation, global environment variables, or system services.
- Write outside the data root only where the OS or Roblox requires it, or where the user selects in a file dialog. Remove temporary data when the operation finishes or at the next safe cleanup.
- Every file other than `vault.db` and `vault.key` is optional. When one is missing, the app creates it again or uses its defaults.
- Keep the live vault on a local or removable drive. The app rejects network data roots. Cloud-synchronized folders are unsupported, because another process can replace vault files outside the app lock.
- Never log the path of a data root, because paths usually contain the user name.

### Selecting the data root

`internal/appdata` classifies each root by its contents as Empty, Structure, Incomplete, or Vault. There is no marker file. At startup, when the OS offers both modes:

1. If neither root has data, the first-run dialog offers Portable or Standard storage.
2. If only one root has a vault, use it without asking. Also use a Standard root that has only an incomplete vault, so that the vault dialog can recover it.
3. If the Portable root has data but no usable vault, offer to continue there, to create or recover a vault, or to switch to Standard storage.
4. If only the Standard root has data, without a vault, use it.
5. If both roots have vault data, complete or incomplete, never choose. Ask on every launch until the user moves or deletes one copy, and change neither copy.

- Never replace an incomplete vault with a new vault in another root. Keep it for recovery.
- Until the user confirms a root, keep log entries and default settings in memory. Do not read or write `settings.json`, and do not run vault startup, so that automatic unlock, migrations, and settings recovery never touch an unconfirmed root. Only stale temporary browser files in `storage/temp/` may be removed.

### Moving data

- `vault.db` and `vault.key` work in either mode and on any supported OS. Moving `storage/` keeps the accounts.
- Automatic unlock seals its key with DPAPI on Windows, the Secret Service on Linux, and the login Keychain on macOS. `autounlock.key` works only for the device and OS user that created it.
- Settings moves the data to the other root, instead of a copy, because a vault in both roots starts the storage question on every launch.
- A move requires a complete vault in the current root and no vault files in the target root. It runs before the new process opens settings, logs, or the vault.
- If a move fails before the vault reaches the target, the data stays in the source root. Logs and export files stay where they are.

## Platform checklist

- [ ] OS-specific code is in a file or package whose name shows its operating systems. Shared files contain no OS APIs.
- [ ] Code that several operating systems share exists once, in a `_unix.go` or `_other.go` file.
- [ ] Every data path resolves through `internal/appdata`. Nothing writes into the app bundle, or outside the data root without a reason.
- [ ] No change can replace an incomplete vault or choose between vaults in two roots.
- [ ] The change summary names each OS that you could not build on.

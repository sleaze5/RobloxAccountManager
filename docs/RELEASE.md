# Release

This file gives the rules for versions, releases, CI checks, dependencies, update signing, and in-place updates. The workflows in `.github/workflows/`, the actions in `.github/actions/`, and the tasks hold the details. [PLATFORM.md](./PLATFORM.md) covers build targets, and [GIT.md](./GIT.md) covers how a change reaches `main`.

## Version

- `internal/appmeta/VERSION` is the only source of the app version. Do not write the version anywhere else.
- Write the version as `MAJOR.MINOR.PATCH`, with an optional `-PRERELEASE` suffix.

## Releases

To release:

1. Change `VERSION`.
2. Run `go tool -modfile build/tools/go.mod task fix`.
3. Get the change into `main`, as [GIT.md](./GIT.md) describes. A push to `main` that changes `VERSION` starts the Release workflow.

- The Release workflow validates its own commit, builds every target, prepares the signed update manifest with the `release:prepare` task, and publishes the release. It does not rely on an earlier Check run.
- To rehearse a release from any branch, run the Release workflow with Rehearse selected. It signs with a throwaway key, never reads `UPDATER_PRIVATE_KEY`, and creates no release.
- To test a build without a release, run the Build workflow for one branch and one target. The update manifest never lists a test build.
- A re-run of a workflow run uses the commit and workflow files of that run. After a workflow fix, start a new run.
- The app reads `releases/latest/download/manifest.json`, so it never offers a prerelease.

### Release assets

- Each updater archive contains only the executable, or on macOS only the app bundle, because the updater accepts exactly one top-level entry. For this reason, `LICENSE` and `THIRD_PARTY_LICENSES.txt` are separate assets.
- Keep the `<os>-x64`, `windows-arm64`, and `macos-<arch>` parts of each archive name. Wails reads the platform and architecture from the name, and each installed copy updates within its own architecture.
- List only archives in `manifest.json`, because Wails treats every `.exe` as a Windows artifact.
- Pack each macOS bundle with `ditto`, to keep its modes, links, and signature.
- The `release:prepare` task is the only definition of how release archives become a signed update manifest.

## Builds and checks

- `.github/workflows/build-targets.yml` is the only definition of how a target is set up, built, and packaged. Add a target there once, and the Release and Build workflows build it the same way.
- A build fails when it changes source files.
- The Check workflow runs on every pull request and every push to `main`, and selects its jobs from the changed files. Require only its CI check in branch protection.
- `check:native` compiles only the files of the current OS, so CI runs it on each supported OS.
- Each tool has one setup action in `.github/actions/`. A job uses only the actions that it needs.
- `.github/actions/setup-go` owns the Go caches. Give each kind of job its own cache name.
- When binding generation or the frontend build starts to read a file, add the file to the cache keys in `.github/workflows/prepare-frontend.yml`.

## Dependencies

- Change the Wails version only in `go.mod`. The `fix` task sets `@wailsio/runtime` to match. Dependabot ignores Wails, because its pull request cannot change both.
- Pin each Go tool, such as golangci-lint and Task, in `build/tools/go.mod`, so that its dependencies cannot change those of the app.

## Update signing

- The `UPDATER_PRIVATE_KEY` repository secret signs `manifest.json`. Never commit the private key.
- `internal/appmeta/updater.key.pub` is the public key that every build embeds. The Release workflow verifies each manifest with it before it publishes.
- `internal/appupdate` rejects updates without a signature. Keep this check, because the Wails updater installs unsigned manifest entries.
- Replace `updater.key.pub` only to rotate a lost or exposed key, because installed copies with the old key cannot verify later updates.

## In-place updates

- `appupdate.HandleHelperMode()` runs first in `main()`, before the single-instance check. The update helper is this executable, and it starts while the old version still runs.
- The updater replaces only the executable, or on macOS only the app bundle. Keep the data root outside what the updater replaces.
- On Linux and macOS, the helper copies the update next to the installed executable or bundle before the swap, because a rename fails across filesystems.
- Remove the files that an update leaves, such as the old executable and the helper log, when the new version starts.

## Release checklist

- [ ] The version changed only in `VERSION`, and `task fix` ran after the change.
- [ ] Each archive contains one top-level entry, and its name keeps the platform and architecture parts.
- [ ] A new target is defined once, in `build-targets.yml`.
- [ ] Each workflow still validates its own commit and fails when a build changes source files.
- [ ] The private update key is not committed, and the app still rejects unsigned updates.

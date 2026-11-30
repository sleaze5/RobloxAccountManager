# CI/CD

This file gives the rules for the workflows, caches, releases, dependencies, update signing, and in-place updates. The workflows in `.github/workflows/`, the actions in `.github/actions/`, and the tasks hold the details. [PLATFORM.md](./PLATFORM.md) covers build targets, and [GIT.md](./GIT.md) covers how a change reaches `main`.

## Version

- `internal/appmeta/VERSION` is the only source of the app version. Do not write the version anywhere else.
- Write the version as `MAJOR.MINOR.PATCH`, with an optional `-PRERELEASE` suffix.

## Workflows

CI is modular. Each step has one definition, and every workflow that needs the step reuses it. CI runs the same tasks as a local build.

- Define each step once, in a reusable workflow or a setup action. Add a step, a target, or a tool setup there, and never copy it into a calling workflow.
- Run the parts of the `build` task as separate tasks in CI, so that CI prepares the frontend once and compiles each target from it.
- Prepare the bindings and the production frontend once, on Linux, and pass them to later jobs as an artifact of the same run.
- Each workflow validates its own commit, and does not rely on an earlier Check run.
- A build fails when it changes source files.
- `check:native` compiles only the files of the current OS, so CI runs it on each supported OS.
- Require only the CI check of the Check workflow in branch protection. It passes only when every job that Scope selected passed and every other job was skipped.
- A re-run of a workflow run uses the commit and workflow files of that run. After a workflow fix, start a new run.

### Workflows and actions

_Editable list: keep its entries current without confirmation, as [AGENTS.md](../AGENTS.md#changing-the-documentation) describes._

Reusable workflows:

- `prepare-frontend.yml`: checks the frontend, generates the bindings, and builds the production frontend, once on Linux.
- `validate-go.yml`: runs `check:go` once on Linux, and `check:native` on each supported OS at the same time.
- `build-targets.yml`: sets up, builds, checks, and packages the targets of one OS from the prepared frontend. A caller runs `prepare-frontend.yml` first.

Calling workflows:

- Check, `check.yml`: runs on every pull request and every push to `main`. Its Scope job selects the other jobs from the changed files.
- Release, `release.yml`: builds every target and publishes a release, as [Releases](#releases) describes.
- Build, `build.yml`: builds one target from one branch for a test. The update manifest never lists a test build.
- Update dependencies, `update.yml`: runs every week, runs the `update` task, and lands the change on `main` with the `land` action.
- Dependabot, `dependabot.yml`: turns on auto-merge for Dependabot pull requests.

Actions, one for each tool or job. A job uses only the actions that it needs:

- `setup-go`: Go, which runs the pinned Task, with the Go caches.
- `setup-bun`: Bun.
- `setup-native`: the OS for cgo. It installs GTK and WebKitGTK on Linux, and pauses Defender on Windows.
- `land`: pushes a commit to a branch, runs Check on it, and pushes the same commit to `main` when Check passes.

## Caches

Caches make CI faster without changing its result.

- `.github/actions/setup-go` is the only owner of the Go module and build caches. Each job passes the [cache name](#go-caches) for its kind of work, because `actions/setup-go` saves a cache only once for each key, and the first job that saves it decides what later jobs restore.
- The Go cache key also holds the OS, the architecture, the Go version, and both `go.sum` files. A saved cache never changes. It gets new packages only when a `go.sum` file or the Go version changes.
- `prepare-frontend.yml` caches the bindings and the production frontend together, with an exact key and no fallback. The key hashes every file that binding generation or the frontend build reads. A hit skips generation and the build, but the frontend checks still run.
- A second exact cache holds only the bindings, keyed without `frontend/`. When only frontend files changed, it skips the native libraries and binding generation.
- Save a cache only after every check passes.
- When binding generation or the frontend build starts to read a file, add the file to both keys.

### Go caches

_Editable list: keep its entries current without confirmation, as [AGENTS.md](../AGENTS.md#changing-the-documentation) describes._

- `validation`: Go formatting and module checks
- `native`: golangci-lint and `go build` on each OS, and the Update dependencies workflow
- `frontend`: binding generation
- `production-<targets>`: production builds of one target group, such as `production-windows-amd64 windows-arm64`. A test build of one target has its own cache, so that it cannot leave out the second architecture of a release build.
- `release`: the publish job, which builds Task and the Wails CLI

## Releases

To release:

1. Change `VERSION`.
2. Run `go tool -modfile build/tools/go.mod task fix`.
3. Get the change into `main`, as [GIT.md](./GIT.md) describes. A push to `main` that changes `VERSION` starts the Release workflow.

- The Release workflow publishes only from `main`, and only when the tag `v<version>` does not exist yet. It builds every target, prepares the signed update manifest with the `release:prepare` task, and publishes the release.
- To rehearse a release from any branch, run the Release workflow with Rehearse selected. It signs with a throwaway key, never reads `UPDATER_PRIVATE_KEY`, and creates no release.
- The app reads `releases/latest/download/manifest.json`, so it never offers a prerelease.

### Release assets

- Each updater archive contains only the executable, or on macOS only the app bundle, because the updater accepts exactly one top-level entry. For this reason, `LICENSE` and `THIRD_PARTY_LICENSES.txt` are separate assets.
- Keep the `<os>-x64`, `windows-arm64`, and `macos-<arch>` parts of each archive name. Wails reads the platform and architecture from the name, and each installed copy updates within its own architecture.
- List only archives in `manifest.json`, because Wails treats every `.exe` as a Windows artifact.
- Pack each macOS bundle with `ditto`, to keep its modes, links, and signature.
- The `release:prepare` task is the only definition of how release archives become a signed update manifest.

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

## CI/CD checklist

- [ ] Each step, target, and tool setup has one definition, and every workflow that needs it reuses it.
- [ ] Each workflow still validates its own commit and fails when a build changes source files.
- [ ] Each kind of job has its own Go cache name, and each cache key covers every file that its work reads.
- [ ] The version changed only in `VERSION`, and `task fix` ran after the change.
- [ ] Each archive contains one top-level entry, and its name keeps the platform and architecture parts.
- [ ] The private update key is not committed, and the app still rejects unsigned updates.

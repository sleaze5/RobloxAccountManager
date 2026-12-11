# Architecture

This file says which layer owns which code, and gives the rules for errors, concurrency, persisted formats, and logging. [CODE.md](./CODE.md) says how to write the code, [PLATFORM.md](./PLATFORM.md) covers OS-specific code, and [DESIGN.md](./DESIGN.md) covers the UI.

The Svelte frontend is a presentation layer. The Go backend owns app logic, sensitive operations, persistence, Roblox communication, process control, and OS integration.

## Frontend

- Keep frontend state to the presentation and interaction state that the UI reads, such as open dialogs, selected items, form values, loading indicators, and display errors.
- Do not put business rules, credential handling, database access, Roblox API calls, launch logic, filesystem access, or OS behavior in the frontend.
- Do not duplicate backend validation. Add lightweight input feedback only when it improves usability.
- Import backend bindings only through `frontend/src/lib/backend/bridge.ts`.
- Keep the components, state, and helpers of a feature in the folder of the feature. Put code in `frontend/src/lib/shared/` only when several features use it.
- Build small components with one responsibility.
- Use the [shared helpers](#shared-helpers) instead of writing their behavior again.
- Show notifications only through `frontend/src/lib/notifications/notification-center.svelte.ts`.
- Every store action that calls the backend catches its errors. It shows them in a notification, or keeps the message in the error state of the store for a component to report with `notifyErrors`. Clear the error state when the action starts.
- A component may call an action without `await`, as in `void store.action()`, only when the action handles its own errors.
- Ignore a response that arrives after a newer request or after the vault locked. Check a version or request counter before you apply the response.
- Give state that belongs to the page of one account an `AccountScope` from `frontend/src/lib/accounts/account-scope.ts`. Apply a response only while `isCurrent` is true, pass each request through `track` so that `dispose` cancels it, and call `dispose` when the page closes.
- The 3D viewer reaches Roblox only through the `GetAvatarRenderFile` binding. The backend decides whether the app builds an item or shows the model that Roblox renders.
- Keep shared renderer state inside the viewer. Cancel its asset requests and clear its asset cache when the account changes or the last live view closes.
- Keep 3D preview support separate from download support, because some items have a 3D preview but no model that Roblox renders for download.

## Backend

- Give each package one capability and a small, explicit interface, so that a new feature has an obvious home.
- A change to one subsystem must not require changes to unrelated frontend, storage, Roblox, or platform code.
- Keep Wails bindings thin. They validate UI input, call app services, and return UI-safe results. They contain no SQL.
- Put the Wails bindings of each feature in their own file in `internal/bindings`, such as `inventory.go`.
- Every exported method of the binding service has a caller in the frontend. Every field of a returned type is read by the frontend or used by the backend.
- Storage code does not launch Roblox. Roblox API clients do not change UI state.
- Keep account-specific results, such as game playability, out of caches keyed only by the resource ID.
- `main.go` wires every dependency of a service. Do not check those dependencies for `nil`, and do not add a fallback for a dependency that is always present.
- Add an interface only when it has two implementations or crosses a package boundary that must not import the other package.

## Errors

- Return an error that the UI shows as a `*roblox.Error`. Its `Message` is a short, complete sentence that tells the user what to do, as [WRITING.md](./WRITING.md#errors-and-notifications) describes.
- `Error()` returns only `Message`, because the desktop runtime shows it as is. Do not convert or strip error text per binding.
- Never put paths, URLs, cookies, tokens, or internal error text in `Message`. Put the underlying error in `Cause`.
- Log an error once, where it is handled, with an `operation` attribute and the `error`. A `*roblox.Error` logs its endpoint, kind, status, and Roblox code itself.
- Map storage and vault errors to user messages in one place per package, such as `mapRepositoryError` and `safeVaultError`.
- The frontend shows errors as [DESIGN.md](./DESIGN.md#errors) describes.

## Concurrency and crash safety

- A resource that several goroutines use, such as the vault database, the backup folder, or a staging folder, has one owner that serializes access to it. Use the existing lock or exclusive operation of the owner instead of adding a second one.
- Never close, replace, or delete a resource while another operation holds it.
- A change that writes several files leaves a state that the next startup can finish or roll back after a crash at any point. Write new files next to the old ones, and replace them in an order that keeps one complete set readable. Say in a comment why the order is safe.
- Bound every wait, retry, and poll with a context, a timeout, or a maximum count. Say in a comment why a retry or delay exists.

## Persisted formats

- Every persisted format stores a format version. The package that owns the format owns its version constant and its migrations or decoders. A compile-time check fails when their count does not match the version.
- To change a format, increase its version and add one migration or decoder for the previous version.
- A migration of a JSON format transforms the raw JSON object of one version into the raw JSON object of the next version.
- Keep every migration and decoder for as long as an older backup can exist. A restored backup migrates on the next unlock.

### Settings

- Replace a field with its default when the field has the wrong type, is `null`, or fails validation. Drop unknown fields.
- If the file cannot be parsed, has an unsupported version, or fails a migration, log a warning, move the file to `settings.json.bak`, and start from the defaults.
- Write `settings.json` atomically: write a temporary file, flush it to disk, and replace the original.

### Vault

The vault holds account data. Never replace vault data with defaults or delete it after a load failure.

- If a vault file is damaged or has an unsupported version, refuse to unlock, leave every file unchanged, and tell the user to restore a backup.
- Outside `internal/storage/vault`, change vault data only through `vault.RunWriteTransaction`. Report whether the write changed data, so that the next backup check sees the change.
- Before `vault.db` migrates, create a backup in `backups/`. Run every migration in one transaction, then a foreign key check and an integrity check. If a step fails, roll back and close the vault.
- Rewrite an older `vault.key` only after a password unlock, because the key file version is authenticated together with the wrapped database key. If the rewrite fails, log it and continue the unlock.

### Export files

An export file holds the vault data and settings, so that the user can import them into any vault on any supported OS. `internal/storage/vault` owns the encrypted file format, and `internal/storage/transfer` owns the JSON data inside it.

- Keep everything that an import needs inside the file. Do not depend on the file name, timestamps, permissions, or other filesystem metadata, because they change when the file moves. Write every number in a fixed byte order.
- The passcode of an export file follows the master password rules.
- The settings inside the file keep their own version and use the settings migrations.
- Export every portable setting, including options for other OSes. Leave out values that belong to one computer, such as the Roblox Player path. On import, save options for other OSes without using them.
- Import decrypts, migrates, and validates the data in memory before it writes anything.
- Import writes the vault data and the selected settings in one vault transaction. If the app cannot save the settings to `settings.json` after the commit, it saves them after the next unlock.
- Before an Overwrite import, back up the current vault. If the backup fails, import nothing.
- Reject a file or data version that is newer than the supported version, and tell the user to update the app.
- Never remove an export decoder or migration, because an export file can exist indefinitely.

## Logging

- Log only through `internal/logging`. Do not create independent loggers or write log files directly.
- Get a module logger from `System.Module`. Do not log without a module.
- Add an `operation` attribute to entries. When one user action produces work in several modules, use one stable operation ID.
- Use the level that matches the event, and give the context that a developer needs to act.
- Never log credentials, authentication tokens, cookies, account secrets, or other sensitive account data. The redacting handler is a safety net, not permission.
- Write log messages as [WRITING.md](./WRITING.md#logs) describes. Do not change a message that code compares, such as the clean-shutdown record of crash capture.

## Shared helpers

_Editable list: keep its entries current without confirmation, as [AGENTS.md](../AGENTS.md#changing-the-documentation) describes._

These helpers are in `frontend/src/lib/shared/`. The UI components are in the [Building blocks](./DESIGN.md#building-blocks).

- `coalesce.ts`: a refresh that must not overlap another refresh.
- `search.ts`: search terms and matching.
- `clipboard.ts`: copying, with the copy notification.
- `errors.ts`: error messages. It shows the fallback message of the caller instead of the text of a programming error, such as a `TypeError`.
- `cancelable-request.ts`: the type of a backend call that can be canceled.
- `cursor-paged-list.svelte.ts`: a list that loads one page at a time.
- `profile-preview.ts`: `getProfilePreviews().show` opens the preview of a user, a group, or a game from any page.
- `text-filter-check.svelte.ts`: Roblox text filter results that apply only while the text is unchanged.
- `creator-stats.svelte.ts`: the visits and players of the games of a user or a group, as profile numbers.

## Architecture checklist

- [ ] The frontend holds only presentation and interaction state, and calls the backend only through the bridge.
- [ ] Each change is in the layer, package, and feature folder that owns its capability. Bindings stay thin.
- [ ] An error that the UI shows is a `*roblox.Error` with a safe `Message`. Each error is logged once.
- [ ] A shared resource has one owner, every wait has a bound, and a write of several files survives a crash at any point.
- [ ] A changed persisted format has a new version and a migration or decoder for the previous version. No load failure replaces or deletes vault data.
- [ ] Logs go through `internal/logging` with a module and an `operation`, and contain no sensitive data.

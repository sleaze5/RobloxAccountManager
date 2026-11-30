# Roblox Account Manager

A portable desktop app that stores Roblox accounts in an encrypted, password-protected vault, manages them, and joins games with them. It runs on Windows, Linux, and macOS.

## Project metadata

Use this metadata wherever the app needs it.

```yaml
displayName: Roblox Account Manager
name: RobloxAccountManager
description: A portable desktop application for storing and managing Roblox accounts.
url: https://github.com/sleaze5/RobloxAccountManager
discordInviteCode: BUchHun3Uc
identifier: com.github.sleaze5.robloxaccountmanager
license: GPL-3.0-only
copyright: Copyright (c) 2026 sleaze

author:
    displayName: sleaze
    username: sleaze5
    url: https://github.com/sleaze5
```

## Technology stack

- Desktop: Go, Wails `3`
- Frontend: Svelte `5`, TypeScript `7`
- Database: SQLite through the pure Go `ncruces/go-sqlite3` driver, encrypted by its AES-256-XTS VFS
- Tooling: Bun, Vite, Oxlint, Oxfmt, svelte-check, golangci-lint
- Design: Tailwind CSS `4`, Geist, Geist Mono, Phosphor icons

Use this stack. Do not add a framework, library, or runtime dependency when the stack can solve the problem. Justify a necessary addition in the change summary.

## Tasks

Run every project command through Task. Go runs the Task version that `build/tools/go.mod` pins. Do not run frontend, Wails, or Go tools directly.

- List every task and its description with `go tool -modfile build/tools/go.mod task --list --sort none`.
- Run a task with `go tool -modfile build/tools/go.mod task <name>`.
- Fix, validate, and build the host target with `go tool -modfile build/tools/go.mod task build`. Add `TARGET=<target>` for another target.

Do not add or remove tasks unless the request requires it. If it does, state the pros and cons.

## Documentation

Read every document before you make a change. Each document owns one topic and links to the others instead of repeating them.

- [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md): layers, errors, concurrency, persisted formats, logging, and the shared helpers
- [docs/CODE.md](./docs/CODE.md): self-documenting code, comments, naming, and code rules
- [docs/DESIGN.md](./docs/DESIGN.md): UI, styling, interaction, accessibility, motion, and the building blocks
- [docs/GIT.md](./docs/GIT.md): commits, pull requests, issues, and merging
- [docs/PLATFORM.md](./docs/PLATFORM.md): supported platforms, build targets, OS-specific code, and data storage
- [docs/RELEASE.md](./docs/RELEASE.md): versions, releases, CI checks, dependencies, update signing, and in-place updates
- [docs/WRITING.md](./docs/WRITING.md): all text, capitalization, the document format, and the glossary of terms and verbs

The documents give rules and point to the code. The code documents its own details, as [CODE.md](./docs/CODE.md#self-documenting-code) describes.

### Changing the documentation

Each file has a level of protection:

- `README.md` presents the project to users. Change it only when the user asks for a change to it.
- `AGENTS.md` is the entry point for agents. Change it only when the user asks for a change to it.
- The rules in `docs/` change only with the explicit confirmation of the user. If a request conflicts with a rule, list the benefits and trade-offs, and ask for that confirmation before you make the change.
- An editable list in `docs/` starts with the italic line "_Editable list: …_". When your change adds, removes, or renames a part that the list names, or makes an entry wrong, update the entry without confirmation. Change only entries, never a rule, and state each changed entry in the change summary.

## Priorities

If rules conflict, the earlier item wins.

1. Account data stays protected, and behavior stays correct.
2. The app stays responsive and resource-efficient.
3. The app stays portable and self-contained.
4. The UI stays consistent and accessible.
5. Code stays in the correct layer.
6. Code stays simple, readable, and statically checked.

## Agents checklist

Before you change anything:

- [ ] You read every document in `docs/`.
- [ ] You read the code that you will change, its callers, and the closest existing pattern.
- [ ] You searched for a helper, a building block, or a task that already does the work.
- [ ] The request does not conflict with a rule. If it does, you asked for confirmation, as [Changing the documentation](#changing-the-documentation) describes.

After you change something:

- [ ] The change does only what the task asks, with no unrelated refactoring.
- [ ] The change passes the checklist of each document that applies: [Architecture](./docs/ARCHITECTURE.md#architecture-checklist), [Code](./docs/CODE.md#code-checklist), [Design](./docs/DESIGN.md#design-checklist), [Git](./docs/GIT.md#git-checklist), [Platform](./docs/PLATFORM.md#platform-checklist), [Release](./docs/RELEASE.md#release-checklist), and [Writing](./docs/WRITING.md#writing-checklist).
- [ ] `go tool -modfile build/tools/go.mod task build`, or at least the `fix` task, passed, and you read the full output. A change with a failed or skipped step is not done.
- [ ] The change summary states what the documents ask you to state, such as a new dependency, a new design pattern, or a changed entry of an editable list.
- [ ] The change summary reports what you could not verify, such as code for another OS.

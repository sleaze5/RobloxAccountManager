# Code

These rules apply to all Go, TypeScript, and Svelte code. [ARCHITECTURE.md](./ARCHITECTURE.md) says which layer owns the code, and [PLATFORM.md](./PLATFORM.md) says how to isolate OS-specific code. Comments, log messages, and errors also follow [WRITING.md](./WRITING.md).

## Self-documenting code

The code is the reference for its own details. The documents in `docs/` give rules and point to the code.

- Make the code explain itself with exact names, small functions that each do one thing, and an obvious structure.
- Add a doc comment to an export only when its name and signature do not say how to use it, such as a required call order or a side effect.
- Write a detail that a reader needs in the code that it belongs to, not in `docs/`.

## Comments

- Before you write a comment, try to rewrite the code so that it needs none.
- Write a comment only for a fact that the code cannot show, such as an operating system or Roblox behavior, a format layout, or the reason for an order.
- Keep a comment to the fact. Do not restate the code, and do not write a doc comment that only repeats a name and a signature.
- Write full sentences that end with a period, with the case that [WRITING.md](./WRITING.md#capitalization) gives. A Go doc comment starts with the name that it describes.
- A catch or a discarded error that does nothing says in a comment why the state stays valid, such as "The backend logs the failure."

## Naming

A name tells the reader what the code does without its implementation. A name that is too long is better than a name that is too short or vague. These rules apply to every name: functions, methods, variables, parameters, receivers, fields, types, interfaces, constants, globals, locals, exports, files, events, and CSS classes.

- Name a thing by what it represents or does in the problem domain, not by its type or how it works: `accountCookie`, not `str` or `data`.
- Name a concept of the app with its [glossary](./WRITING.md#glossary) term, such as `group`, not `community`, and `serverID`, not `jobID`, also when a Roblox API uses another name. Where the code reads or writes the Roblox name, such as in a JSON tag, a URL parameter, or a switch, add a comment that names both: "Roblox calls the server ID jobId."
- Use US spelling, as [WRITING.md](./WRITING.md#sentences) describes, such as `canceled` and `color`. Keep the spelling of a name that another API defines, such as `ERROR_CANCELLED` or `BorderColour`.
- Write full words, such as `account`, `configuration`, `password`, and `message`, not `acct`, `cfg`, `pw`, or `msg`. Only these short forms are allowed:
    - Acronyms that are words of their own: `ID`, `URL`, `API`, `HTTP`, `JSON`, `UI`, `CDP`, `DPAPI`, and file format names. In Go, write an acronym in one case (`accountID`, `HTTPClient`). In TypeScript, follow the generated bindings (`accountId`).
    - Go's `ctx` for a `context.Context` and `err` for an `error`, because the full words shadow the package and the built-in type. Write compound names in full: `readError`, `startupContext`, and `importMutex`.
    - `x` and `y` for coordinates, and `x1`, `y1`, `x2`, and `y2` for curve control points.
    - The `Err` prefix of Go sentinel errors, such as `ErrLocked`, which golangci-lint requires.
- Outside these short forms, do not use single letters, `tmp`, `temp`, `val`, `value`, `data`, `info`, `item`, `result`, `obj`, or numbered names such as `file1` when a more specific name exists. Name a loop variable after what it holds: `for _, account := range accounts` and `for index := range accounts`.
- Make a name match the behavior completely. A function named `get` or `read` does not change state. A function that does two things names both, or is split. A validator names everything that it checks: `validateAccountAndTargetIDs`, not `socialTarget`. Rename a name when its behavior changes.
- Start a function or method with a verb that says what it does: `refreshAccountMetadata`, `removeManagedDirectory`, and `validateCookie`.
- Start a boolean with `is`, `has`, `can`, `should`, or `was`, and state it positively: `isUnlocked`, not `notLocked`. Existing Go getters such as `Unlocked()` may keep their form.
- Name a collection in the plural, such as `accounts`, and a map by both sides, such as `accountByRobloxUserID` and `imagesByUserID`.
- Name a decoded API response `payload`. When an entry of a response becomes a domain value, give the entry another name: `listedServer` becomes `server`.
- Name the outcome of a database statement after the statement: `insertion`, `update`, or `deletion`.
- Put computed qualifiers at the end, and include the unit where a value has one: `retryDelay`, `accountCount`, `lockTimeout`, `maxResponseSizeBytes`, and `intervalSeconds`.
- Use matched opposites consistently: `begin` and `end`, `open` and `close`, `add` and `remove`, `source` and `destination`, and `previous` and `next`.
- Use one verb for each concept across the codebase, such as `get`, `read`, or `load`.
- Give each variable one purpose. Do not reuse a variable for a second meaning, and do not encode special meanings in values, such as `-1` for an error.
- Do not use generic type names such as `Manager`, `Helper`, `Util`, or `Data` for something new. Name it after its one capability.
- Do not add temporal or implementation words, such as `newAccountStore`, `accountStoreV2`, or `accountsMap`, unless two variants exist in the same scope.
- If no accurate name fits, the code probably does too much. Split it before you name it.

## Correctness

- The project has no tests. Do not add tests. Correctness relies on strict static checks and linters.
- Do not suppress lint or type errors.
- Handle every error. Wrap Go errors with context. [ARCHITECTURE.md](./ARCHITECTURE.md#errors) says how errors reach the user and the log.
- Do not trade correctness, account safety, or maintainability for a speculative performance improvement.

## Simplicity

- Do not add abstractions, options, or parameters for hypothetical future needs. Add a parameter only when two callers pass different values.
- A shared input in `frontend/src/lib/shared/` may offer every part of the value that it selects before a caller uses each part, such as the seconds of `TimeField` and the parts of `DateField`.
- Do not choose behavior by comparing a string, such as an endpoint name. Pass the difference as a parameter.
- Search for an existing helper before you write one, and reuse or extend it. Never leave two implementations of the same behavior.
- Define a type or value that several modules need once, in `frontend/src/lib/shared/` or in the Go package that owns it.
- Set state that must change together, such as an error and its title, in one function, so that no caller can set one without the other.
- Keep public interfaces and data models minimal, typed, and consistent with existing code. Export only what another module uses.
- Remove dead code, commented-out code, and debug output. When a change makes a function, field, binding, event, or parameter unused, remove it in the same change.
- Before you call code unused, search the whole repository, including `frontend/src`, every `_<os>.go` file, and string references such as event names.
- Follow the style of the surrounding code.

## Code checklist

- [ ] Each name follows [Naming](#naming). Each place that maps a Roblox name to a glossary term has a comment that names both.
- [ ] The code explains itself. Each comment states, in as few words as possible, a fact that the code cannot show.
- [ ] Every error is handled, and every Go error has context.
- [ ] No lint or type error is suppressed, and no test was added.
- [ ] No abstraction, option, or parameter serves only a hypothetical need, except a part of a shared input.
- [ ] The change reuses existing helpers and leaves one implementation of each behavior.
- [ ] No dead code, commented-out code, or debug output remains. Nothing that the change made unused remains.
- [ ] The code follows the style of the surrounding code.

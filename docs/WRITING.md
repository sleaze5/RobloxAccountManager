# Writing

These rules apply to all text in the project: UI text, notifications, errors, logs, comments, commits, pull requests, issues, release notes, and documents. They are based on ASD-STE100 Simplified Technical English. Other documents add rules for one kind of text:

- Names and comments in code: [CODE.md](./CODE.md)
- Commits, pull requests, and issues: [GIT.md](./GIT.md)

## Shorten every text

Verbose text is a defect. After you write a text, read it again and ask: "Can I say this with fewer words?" If yes, rewrite it and ask again. Stop when each word is necessary.

- Remove words that repeat the label, the heading, or the context. Under the heading "Cookie", write "Expires in 3 days", not "The cookie expires in 3 days".
- Remove filler: "please", "simply", "just", "currently", "successfully", "in order to", "at this time", "note that", and "make sure to".
- Remove a sentence that tells the reader what they already know or can see.
- Use one sentence when one sentence is enough, and a label when a label is enough.
- Use the shorter word with the same meaning: "use", not "make use of", and "can", not "is able to".

Remove words, not information. A short text that loses a term, a number, or a cause that the reader needs is wrong.

## Tone

Write like a precise, friendly expert who respects the reader's time.

- Be precise, not dumbed down. Name the exact problem with the correct term: "Roblox rejected the cookie", not "Something went wrong with your account".
- Be simple. A new user must understand the text without help. Explain a term only when the user must act on it.
- Be friendly. Use a calm, direct voice. Say what happened and what to do. Do not blame, apologize, joke, or alarm.
- Keep the exact value, limit, code, or setting name that an advanced user needs. A new user can skip it, but must not need it to understand the text.
- Write to the user as "you" only when the text tells the user to do something or is about their own data. Name the account when the text is about a saved account.

## Words

- Use the [Glossary](#glossary) term for each concept that it names. Each term has one meaning, and each meaning has one term.
- Do not use a word that the glossary lists after "Not:" for that meaning, even when Roblox uses it. Roblox renames its features often. The glossary terms stay the same.
- When a text needs a concept that the glossary does not name, add the term to the glossary in the same change.
- Give an action the glossary verb in every place: the button, the menu item, the dialog, the progress label, the notification, the error, the log, and the comment.
- Use common words. Write "use", not "utilize", "start", not "initiate", and "help", not "facilitate".
- Use a word only as one part of speech. Do not use a noun as a verb, such as "to cookie an account".
- Use a verb to say what something does. Write "check the cookie", not "perform a check of the cookie".
- Do not use phrasal verbs, such as "set up", "carry out", or "find out", unless the glossary names them, such as "Turn on". Write "configure", "do", or "find".
- Do not use slang, idioms, jokes, or figures of speech.
- Do not use vague words, such as "stuff", "things", "various", "some", "handle", "deal with", or "etc.". Name the items.
- Keep a noun cluster to 3 words at most. Write "the expiry date of the cookie", not "the account cookie expiry date".

## Sentences

- Write one idea in each sentence.
- Keep an instruction to 20 words at most, and a description to 25 words at most.
- Use the active voice. Write "Roblox rejected the cookie", not "The cookie was rejected".
- Use the simple present, the simple past, or the simple future. Do not use "-ing" forms as verbs, except in progress labels such as "Saving…".
- Keep "the", "a", and "this". Only labels, headings, and button text may drop them.
- Do not use contractions or exclamation marks. Use US spelling, such as "canceled".
- Write a number with digits and its unit, such as "30 seconds" or "5 MB".
- Do not use semicolons, em dashes, or parentheses for a second idea. Write a second sentence.

## Capitalization

Use sentence case by default: capitalize only the first word and the words that are always capitalized. Keep every name in its own case.

Kinds of text:

- Use sentence case for UI text: buttons, menu items, headings, labels, descriptions, tooltips, notifications, placeholders, segmented options, and sidebar navigation items, such as "Remove account" and "Account details".
- Use title case only for the page names: Accounts, Social, Groups, Games, Marketplace, Logs Explorer, and Settings.
- Use sentence case for document headings, commit messages, and the titles of pull requests and issues, such as "Rename groups in the UI".
- Start each sentence of a comment or a document with a capital letter. When a sentence starts with a code name, such as in a Go doc comment, keep the case of the name.
- Write log messages in lowercase, except names such as Roblox and Chrome for Testing, as in "could not save the account password".

Words:

- Capitalize a glossary term only at the start of a label or sentence, as in "Friends" and "Remove friend". Keep the capitals of a term that the glossary writes with one, such as About, Overview, and Multi-client.
- Keep the capitals of proper nouns, such as product, service, and brand names: Roblox, Roblox Account Manager, Roblox Studio, RoValra, Chrome for Testing, Sober, Windows, and Linux. A proper noun keeps its capitals in a sentence-case label, as in "Close Roblox processes".
- Write acronyms and initialisms in capitals, such as ID, PIN, URL, and API, as in "Place ID". [CODE.md](./CODE.md#naming) gives the case of acronyms in code names.
- Write user-provided text, such as names, tags, and descriptions, exactly as the user or Roblox stores it.
- Write code names, tokens, codes, file names, and technical values in their exact case, such as `serverID`, `.ROBLOSECURITY`, `$YYYY`, and `AGENTS.md`.

## Instructions

An instruction tells the reader to do something, such as a recovery step in an error or a step in a document.

- Start the instruction with a verb in the imperative, such as "Restart Roblox."
- Write one instruction in each sentence. Join two actions only when the reader must do them at the same time.
- Put a condition before its instruction: "If the vault is locked, unlock it."
- Write steps that must happen in order as a numbered list.
- Put a warning before the step that it applies to. Start it with the command, then give the reason: "Do not close the app. The backup is not complete."

## Descriptions

A description tells the reader what something is or does, such as a setting description, a doc comment, or a pull request description.

- Put the most important information first.
- Write one topic in each paragraph, with at most 6 sentences.
- Use a list for 3 or more parallel items.
- Say what something does and why. Do not say how the code does it.

## UI text

UI text must be clear to a user who does not know how the app works, and precise enough for a power user. [DESIGN.md](./DESIGN.md) says where each text appears.

- Name the thing that the user sees, not how the app does it. Write "Could not join the server", not "The launch request returned an error".
- Keep the exact detail that a power user needs to act: the Roblox limit, the setting name, the ID, the file, or the code.
- Do not show internal terms: function names, endpoints, HTTP status text, error text from code, or API field names.
- Use a technical term only when it is in the glossary or when the user needs it to act, such as `.ROBLOSECURITY`.
- Keep labels to a few words and descriptions to one sentence.
- Start a button label or menu item with a verb. Name the object when the context does not make it clear.
- Name the main action of a dialog with a verb and an object, such as "Remove account". Do not use "OK" or "Yes".
- Give an action the same words in the button, the progress label, and the result, such as "Remove account", "Removing…", and "Account removed". A menu item and the dialog that it opens use the same words.
- Use these labels everywhere:
    - "Close dialog" for the close button of a dialog
    - "More actions" for an overflow button
    - "Clear search" for the clear button of a search field
    - "Show in Games" for opening a place in Games
- Write a loading label as "Loading" with the noun, such as "Loading badges…".
- Use the ellipsis character "…" only at the end of a progress label, and never three periods. Do not use it in button labels, menu items, placeholders, examples, or truncation markers.
- Separate inline facts with " · ", and put ":" before a detail, such as "Paid access: R$ 100". Do not use " - " as a dash. Write "and", not "&".
- Write tooltip text without a final period.

### Errors and notifications

- Write an error as "Could not" with a verb and the thing that failed, then the recovery, such as "Could not load the badges. Try again."
- Use these recovery phrases: "Try again.", "Try again later.", "Refresh to try again.", and "Refresh to check." for a change that Roblox did not confirm. Use a specific instruction when it helps more, such as "Unlock the vault first."
- Name the wait of a rate limit only from the `Retry-After` header of the response, such as "Roblox is limiting requests. Try again in 30 seconds." Without the header, or for a cooldown that an earlier response set, write "Try again later."
- Give each notification a short title and one sentence.
- Title a result in the past tense, such as "Accounts saved".
- Title a failure with the noun and "not" with the past participle, such as "Browser not opened".
- Title a page or pane that failed to load with the noun and "unavailable", such as "Badges unavailable".

## Logs

Logs are for developers and advanced users. They can be more technical than UI text. [ARCHITECTURE.md](./ARCHITECTURE.md#logging) says how to log, and [Capitalization](#capitalization) gives the case of log messages.

- Write a failure as "could not" with a verb and the thing, such as "could not save the account password". Write a result in the past tense, such as "vault locked".
- Keep the message short. Put details and technical terms, such as endpoint names, status codes, and Go error text, in attributes.

## Documents

These rules apply to `AGENTS.md` and every file in `docs/`.

- Give rules, and point to the code for its details, as [CODE.md](./CODE.md#self-documenting-code) describes.
- State each rule once, in the document that owns its topic. Link to it from other documents instead of repeating it.
- Start with a `#` title and one paragraph that says what the document covers and links to related documents.
- Use `##` for sections and `###` for subsections. Do not use deeper headings.
- Use only paragraphs, lists, numbered lists for ordered steps, checklists, links, inline code, code blocks, and italics. Do not use tables, bold text, HTML, quotes, or callouts.
- Write files, paths, commands, code names, and values in inline code.
- Indent a nested list by 4 spaces.
- Start an editable list with the italic line that [AGENTS.md](../AGENTS.md#changing-the-documentation) gives.
- End the document with its checklist, named after the document, such as "Code checklist". Write each item as a short statement that is true when the change is correct.

## Glossary

_Editable list: keep its entries current without confirmation, as [AGENTS.md](../AGENTS.md#changing-the-documentation) describes._

Each entry gives a term and its meaning. The words after "Not:" must not name that meaning. "Roblox API" gives the name that Roblox uses in code, as [CODE.md](./CODE.md#naming) describes.

### App and vault

- app: Roblox Account Manager. Not: application (in UI text), program, tool.
- vault: The encrypted, password-protected store of the accounts and their data. Not: database (in UI text), storage.
- master password: The password that unlocks the vault. Not: vault password, passphrase.
- account: A Roblox account that is saved in the vault. Not: alt, profile, login.
- saved account: An account, when the text must separate it from other users. Not: stored account, managed account.
- cookie: The `.ROBLOSECURITY` cookie that signs in an account. Not: token, session, auth cookie.
- tag: A label that the user gives to accounts to sort and filter them. Not: label, category.
- About: The Settings page that shows the version, the build, and the licenses of the app. Use it for no other meaning. Not: about (for a description).
- description: The text that a user, a group owner, or a creator writes about a user, a group, a game, or an item. Not: about, bio, summary.
- details: A list of facts about a user, a group, a game, an item, a server, or an account, such as "Account details". Not: information, info.
- Overview: The first tab of a profile, which shows its main sections. Not: home, summary.
- session: A device or a browser where an account is signed in to Roblox, as Account settings lists it. Not: login, device (for a session).
- launch session: One run of a client from start to end, as its log file records it. Logs Explorer lists them. Not: session (for a client run), run.
- browser: A Chrome for Testing window that the app opens for one account, with its own profile. Not: browser session.
- bookmark: A place that the user saved in the app, on the Games page. It changes nothing on Roblox. Not: favorite place, favorite (for a saved place).
- favorite game: A game that a user marked as a favorite on Roblox. Not: bookmark (for a Roblox favorite).

### Users

- user: Any Roblox account, outside a server. Not: person (in labels), member, profile.
- player: A user in a server. Not: user (in a server).
- display name: The name that a user selects and that Roblox shows above the username. Not: nickname.
- username: The unique name of a user, written after "@". Not: handle, login name.
- online status: Whether a user is offline, online, in a game, or in Studio. Not: presence.
- blocked user: A user that the account blocked on Roblox. Not: ignored user.
- account standing: How close Roblox considers an account to a ban, from "All good" to "Banned", as the Roblox Safety dashboard shows it. Roblox API: `account-standing`, and `status` for its value. Not: account status, risk score, safety score.
- violation: A rule break that Roblox recorded for an account. Not: strike, infraction, offense.
- restriction: A Roblox feature that an account cannot use for a time, such as chat in games. Roblox API: `features` and `intervention`. Not: timeout, feature ban.
- appeal: A request to Roblox to review a violation. Not: dispute, ticket.

### Social

- connection: Any social relationship between the account and a user, outgoing or incoming: friend, trusted friend, follower, following, or mutual. It never means friend. Not: friend (for all kinds).
- friend: A user who has a friend relationship with the account on Roblox. The list is "Friends". Not: connection (for a friend).
- trusted friend: A friend that the account and the user both marked as trusted. The list is "Trusted friends". Not: trusted connection.
- follower: A user who follows the account. The list is "Followers". Not: fan, subscriber.
- following: A user that the account follows. The list is "Following". Not: followed user, followings.
- mutual: A user who follows the account and whom the account follows. The app infers it from Followers and Following. The list and the badge are "Mutuals". Not: mutual follower, mutual friend, mutual connection.
- friends in common: Friends that the account and a user both have. Not: mutual friends.
- friend request: A request to become friends. Not: connection request, invite.
- trusted friend request: A request from a friend to become trusted friends. Not: trusted connection request, trusted request.
- incoming: Sent by a user to the account, such as an incoming friend request. Not: received, inbound.
- outgoing: Sent by the account to a user, such as an outgoing friend request. Not: sent (as an adjective), outbound, pending.

### Games

- game: A universe with all of its places, as users see it on Roblox. Not: experience, universe (in UI text).
- place: One place of a game: the root place or a subplace. Not: level, map, world.
- root place: The place that Roblox opens when a user joins the game. Not: start place, main place.
- subplace: A place of a game that is not the root place. Not: sub-place, child place.
- universe: The Roblox structure that holds the places of a game. Use it only in "Universe ID" and in comments about the Roblox API. In other text, write "game". Not: game (in comments about the API structure).
- server: One running copy of a place that players join. Not: instance, job, session.
- private server: A server that only the users that its owner invites can join. Not: VIP server.
- public game: A game that anyone can find and play. Roblox API: `activate` and `deactivate`. Not: active game, published game.
- vote: A like or dislike that an account gives a game on Roblox. Not: rating (for one vote).
- song: An audio asset that players hear in a game, as Roblox ranks it in the Top songs of the game. Not: track, music (for one song).
- event: A time-limited occasion that a game announces on Roblox, such as an update or a festival, with a start and an end. Roblox API: `virtual-events`. Not: virtual event, experience event.
- Place ID: The unique number of a place. Roblox API: `placeId`. Not: game ID.
- Server ID: The unique ID of a server. Roblox API: `jobId` or `gameId`. Not: job ID, instance ID, game ID.
- Universe ID: The unique number of the universe of a game. Roblox API: `universeId`. Not: game ID, experience ID.

### Groups

- group: A Roblox group. Not: community.
- member: A user in a group. Not: user (in a group).
- role: The rank of a member in a group. Not: rank (in UI text).
- owner: The user who owns a group or a private server. Not: creator (for a group).
- creator: The user or the group that made a game or an item. Not: owner (for a game or an item), author, developer.
- join request: A request from a user to join a group. Not: membership request.
- announcement: The post that a group pins to the top of its page, which replaced the shout on the Roblox website. Roblox API: `community-links` `shout`. Not: shout (for an announcement), news, post.
- forum: A topic of a group in which its members post. Roblox API: `forums` category. Not: forum category, board, channel.
- group chat: A Roblox chat with more than 2 users. Not: group (for a chat).

### Roblox programs

- Roblox: The Roblox Player, or the company and its service. The context makes the meaning clear. Not: the game client, RobloxPlayerBeta (in UI text).
- client: One running copy of the Roblox Player that an account uses. Not: instance, process (for a client), window.
- Multi-client: The setting that lets two or more clients run at the same time. Not: multi-instance, multiple clients.
- process: An operating system process, such as a Roblox Player process. Use it only for the OS level. Not: client (for an OS process), task.
- Roblox Studio: The Roblox editor. Write "Studio" after the first use, as in the online status "In Studio". Not: the editor.
- update: A newer version of the app. Not: upgrade, patch.
- instance: A Roblox engine object in a place or a model file, such as a `Part`, as Explorer shows it. Not: object, node (for an engine object).

### Actions

- Add: Put an existing item into the app or a list, such as an account, a link, or a favorite. Not: insert.
- Create: Make a new thing that did not exist before, such as a vault, a tag, or a group chat. Not: new (as a verb), make.
- Add friend: Send a friend request to a user. Not: send request, connect.
- Add trusted friend: Send a trusted friend request to a friend. Not: trust.
- Accept and Decline: Answer an incoming request. Not: approve, deny, reject, ignore.
- Cancel: Stop an action before it completes, or withdraw an outgoing request. Not: abort, revoke, withdraw.
- Remove: Take an account, a browser, or another item out of the app, or end a friendship. Not: unfriend, delete (for an account).
- Delete: Permanently erase data, such as a tag or a file. Not: erase, destroy, remove (for data).
- Edit: Change text in place, such as a description, a nickname, or the tags of an account. Not: modify.
- Change: Replace a password, an email, or a display name. Roblox or the vault checks the new value. Not: edit (for a credential), reset (for a password).
- Rename: Give an item a new name, such as an outfit, a private server, or a group chat. Not: change name, edit name.
- Manage: Open the controls that add, change, or delete many items of one kind, such as tags. Not: administer, configure.
- Save: Keep data or a change in the vault, on Roblox, or in a file that the app makes. Not: store, persist (in UI text).
- Download: Copy a file from Roblox or another service to the computer. Not: save (for a remote file), fetch.
- Open: Show a dialog, a page, a file, or a website. Not: view, launch (for a dialog or page).
- Quit: Stop the app. Not: exit, close (for the app).
- Follow and Unfollow: Start or stop following a user, or a game, whose updates Roblox then sends to the account. Not: subscribe, unsubscribe.
- Like and Dislike: Vote for or against a game on Roblox. "Remove like" and "Remove dislike" remove the vote. Not: upvote, downvote, thumbs up.
- Bookmark: Save a place as a bookmark in the app. "Remove bookmark" removes it. It never changes Roblox. Not: favorite (for a saved place), pin.
- Block and Unblock: Start or stop blocking a user on Roblox. Not: ignore, mute.
- Launch: Start Roblox with one or more accounts. Not: start, run, open (for Roblox).
- Join: Become a player in a server, or a member of a group. Not: enter, connect.
- Close: End Roblox processes, or close a window or dialog. Not: kill, terminate, exit.
- Clear: Empty a field, a search, a filter, or a selection. Not: reset (for input), delete (for input).
- Lock and Unlock: Change the vault state. Not: open (for the vault), sign out.
- Select: Mark an option, an item, or a user. Not: choose, pick.
- Check: Test something with Roblox or with a rule that the user sees, such as a cookie, a password, or a name with the Roblox text filter. Not: validate, verify.
- validate: In code only: test input from the UI or a file against format rules before use. Never use it in UI text. Not: check (for input rules in code).
- Show and Hide: Make something visible or not visible. Not: reveal, display, toggle.
- Refresh: Load data again. Not: reload, sync, update (for data).
- Turn on and Turn off: Change a switch. The states are "On" and "Off". Not: enable, disable, toggle.
- Dismiss: Hide a notification or a message. Not: close (for a notification).
- Put on and Take off: Change what the avatar wears. "Worn" names the state. Not: equip, unequip, wear.
- Update cookie: Give a saved account a new cookie that the user enters. Not: replace cookie.
- Renew cookie: Get a new cookie for an account from Roblox. It replaces the saved cookie. Not: refresh cookie.
- Expand: Show an image or a panel at a larger size. Not: view (for an image), enlarge.
- Copy: Put a value on the clipboard. Not: clone (for the clipboard).
- Open in browser: Open the page of a user, a game, a group, or an item on the Roblox website. Not: view on Roblox, visit.

### States that Roblox sets

These words name only a state that Roblox sets, never an action or state of the app.

- Verified: A status that Roblox gives, such as a verified email or a verified badge.
- Disabled: A state that Roblox sets, such as a disabled account.

## Writing checklist

Check each text that the change adds or changes. If an item fails, rewrite the text.

- [ ] Each concept uses its glossary term, and no word after "Not:" names that meaning.
- [ ] A concept that the glossary does not name has a new glossary entry.
- [ ] Each action has the same verb in each place.
- [ ] No word has a more common alternative. No slang, idioms, vague words, or phrasal verbs that the glossary does not name.
- [ ] No noun cluster has more than 3 words.
- [ ] Each sentence has one idea, uses the active voice and a simple tense, and keeps its articles.
- [ ] Instructions have 20 words or fewer. Descriptions have 25 words or fewer.
- [ ] Conditions come before their instructions. The most important information comes first.
- [ ] No contractions, exclamation marks, parentheses for a second idea, semicolons, or em dashes. US spelling. Numbers as digits with units.
- [ ] Each text uses the case that [Capitalization](#capitalization) gives, and each name keeps its own case.
- [ ] You read the text again, and no word can go without the loss of a fact or of clarity.
- [ ] Each fact that the reader needs to act is still there, such as an ID, a limit, a code, or a recovery step.
- [ ] The text is precise, simple, and friendly. It names the exact problem and does not blame, apologize, or alarm.
- [ ] UI text is clear to a new user, precise for an advanced user, and shows no internal terms.
- [ ] The text follows the rules for its kind: [UI text](#ui-text), [Logs](#logs), [Documents](#documents), [CODE.md](./CODE.md#comments), or [GIT.md](./GIT.md).

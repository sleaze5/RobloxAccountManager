<script lang="ts">
	import LoadMore from "../shared/LoadMore.svelte"
	import { tick, untrack } from "svelte"
	import arrowRightIcon from "@phosphor-icons/core/regular/arrow-right.svg?raw"
	import caretLeftIcon from "@phosphor-icons/core/regular/caret-left.svg?raw"
	import caretRightIcon from "@phosphor-icons/core/regular/caret-right.svg?raw"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import handshakeIcon from "@phosphor-icons/core/regular/handshake.svg?raw"
	import magnifyingGlassIcon from "@phosphor-icons/core/regular/magnifying-glass.svg?raw"
	import userPlusIcon from "@phosphor-icons/core/regular/user-plus.svg?raw"
	import usersIcon from "@phosphor-icons/core/regular/users.svg?raw"
	import warningIcon from "@phosphor-icons/core/regular/warning.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import atIcon from "@phosphor-icons/core/regular/at.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import userMinusIcon from "@phosphor-icons/core/regular/user-minus.svg?raw"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import SelectionActionsMenu from "../shared/SelectionActionsMenu.svelte"
	import SelectionModeButton from "../shared/SelectionModeButton.svelte"
	import SelectionToolbar from "../shared/SelectionToolbar.svelte"
	import prohibitIcon from "@phosphor-icons/core/regular/prohibit.svg?raw"
	import sealCheckIcon from "@phosphor-icons/core/regular/seal-check.svg?raw"
	import shieldCheckFillIcon from "@phosphor-icons/core/fill/shield-check-fill.svg?raw"
	import shieldCheckIcon from "@phosphor-icons/core/regular/shield-check.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import SkeletonList from "../shared/SkeletonList.svelte"
	import SkeletonMediaRow from "../shared/SkeletonMediaRow.svelte"
	import CheckboxMark from "../shared/CheckboxMark.svelte"
	import RefreshIcon from "../shared/RefreshIcon.svelte"
	import { OnlineStatusType, SessionState, SocialList } from "../backend/bridge"
	import { moderationLabel } from "../accounts/moderation.svelte"
	import type { GamePlace, SocialUser } from "../backend/bridge"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { onlineStatusDetail, onlineStatusLabel } from "../accounts/account-model"
	import AccountSwitcher from "../layout/AccountSwitcher.svelte"
	import { getPageVisibility } from "../layout/page-visibility"
	import { unsavedChangesGuard } from "../layout/unsaved-changes-guard"
	import WorkbenchSidebar from "../layout/WorkbenchSidebar.svelte"
	import { appSettings } from "../settings/settings-store.svelte"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import ProfileImage from "../shared/ProfileImage.svelte"
	import OnlineStatusLine from "../accounts/OnlineStatusLine.svelte"
	import Select from "../shared/Select.svelte"
	import { moveListFocus } from "../shared/move-shortcut"
	import { isMultiSelectGesture } from "../shared/list-selection.svelte"
	import { menuIn, menuOut } from "../shared/transitions"
	import SocialAvatar from "./SocialAvatar.svelte"
	import SocialMenu from "./SocialMenu.svelte"
	import SocialProfile from "./SocialProfile.svelte"
	import AvatarPage from "../avatar/AvatarPage.svelte"
	import InventoryPage from "../inventory/InventoryPage.svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import {
		bulkRemovalCopy,
		isBulkRemovalList,
		personName,
		playersView,
	} from "./social-store.svelte"
	import type {
		SocialListKind,
		SocialStore,
		SocialSubpage,
		SocialView,
	} from "./social-store.svelte"
	import { openPageLabel, setProfilePages } from "../shared/profile-pages"
	import type { ProfilePages } from "../shared/profile-pages"
	import StatusTrail from "../layout/StatusTrail.svelte"
	import type { RelationshipActionId } from "./relationship"

	let {
		store,
		accounts,
		notifications,
		onFillLaunch,
		onFillLaunchUser,
		onRelationshipAction,
		onEditNickname,
		onRemoveSelected,
		onShowCreations,
	}: {
		store: SocialStore
		accounts: AccountStore
		notifications: NotificationCenter
		onFillLaunch: (placeId: number, serverId: string) => void
		onFillLaunchUser: (user: SocialUser) => void
		onRelationshipAction: (person: SocialUser, action: RelationshipActionId) => void
		onEditNickname: (person: SocialUser, nickname: string) => void
		onRemoveSelected: () => void
		onShowCreations: (username: string) => void
	} = $props()

	const minimumSearchLength = 3,
		idSearch = /^id:\s*\d+$/i,
		listKinds: SocialListKind[] = [
			SocialList.SocialFriends,
			SocialList.SocialRequests,
			SocialList.SocialFollowers,
			SocialList.SocialFollowing,
		],
		views: Record<SocialView, { label: string; noun: string }> = {
			[SocialList.SocialFriends]: { label: "Friends", noun: "friends" },
			[SocialList.SocialFollowers]: { label: "Followers", noun: "followers" },
			[SocialList.SocialFollowing]: {
				label: "Following",
				noun: "followed users",
			},
			[SocialList.SocialRequests]: {
				label: "Requests",
				noun: "friend requests",
			},
			[playersView]: { label: "User search", noun: "users" },
		}

	const pageVisibility = getPageVisibility()
	let searchInput = $state<HTMLInputElement | undefined>(undefined),
		detailPane = $state<HTMLDivElement | undefined>(undefined),
		searchError = $state("")
	const account = $derived(accounts.selectedAccount),
		tabStopUserId = $derived(
			(
				store.people.find((person) => person.userId === store.selectedUserId) ??
				store.people[0]
			)?.userId,
		),
		subject = $derived(store.subject),
		owner = $derived(subject ? personName(subject) : `@${account.username}`),
		players = $derived(store.list === playersView),
		requestsOpen = $derived(store.list === SocialList.SocialRequests),
		current = $derived(views[store.list]),
		viewOptions = $derived([
			...listKinds
				.filter((list) => !subject || list !== SocialList.SocialRequests)
				.map((list) => ({
					value: list,
					label: views[list].label,
					group: "Lists",
				})),
			{ value: playersView, label: views[playersView].label, group: "Search" },
		]),
		filterText = $derived(store.query.trim()),
		total = $derived(store.page?.people?.length ?? 0),
		onlineCount = $derived(
			(store.page?.people ?? []).filter(
				(person) =>
					person.onlineStatus?.statusType ===
						OnlineStatusType.OnlineStatusTypeOnline ||
					person.onlineStatus?.statusType ===
						OnlineStatusType.OnlineStatusTypeInGame ||
					person.onlineStatus?.statusType ===
						OnlineStatusType.OnlineStatusTypeInStudio,
			).length,
		),
		selected = $derived(store.selected),
		accountModerated = $derived(account.state === SessionState.StateModerated),
		bulkCopy = $derived(
			isBulkRemovalList(store.list) ? bulkRemovalCopy[store.list] : null,
		),
		visibleUserIds = $derived(store.people.map((person) => person.userId)),
		selection = $derived(store.selection),
		selectionActions = $derived<MenuAction[]>([
			...(
				[
					{ field: "displayName", label: "Display names", icon: textTIcon },
					{ field: "username", label: "Usernames", icon: atIcon },
					{ field: "userId", label: "User IDs", icon: hashIcon },
					{ field: "profileLink", label: "Profile links", icon: linkIcon },
				] as const
			).map((copyOption) => ({
				label: copyOption.label,
				icon: copyOption.icon,
				section: "Copy, one per line",
				accessibleLabel: `Copy ${copyOption.label.toLowerCase()}`,
				onSelect: () => void store.copySelectedField(copyOption.field),
			})),
			...(store.canRemoveInBulk && bulkCopy
				? [
						{
							label: `${bulkCopy.action} ${bulkCopy.pluralNoun}`,
							icon: userMinusIcon,
							tone: "danger" as const,
							onSelect: onRemoveSelected,
						},
					]
				: []),
		])

	// Roblox rejects the social requests of a moderated account, so the page
	// shows its status instead of loading lists that would fail.
	$effect(() => {
		const accountId = account.id,
			selfUserId = Number(account.userId) || 0
		if (!accounts.vault.unlocked || !pageVisibility.isShown) return
		if (accountModerated) {
			untrack(() => store.closeAccount())
			return
		}
		untrack(() => store.show(accountId, selfUserId))
	})

	$effect(() => {
		const onlineStatus = appSettings.onlineStatus.social
		if (
			!appSettings.initialized ||
			!accounts.vault.unlocked ||
			!pageVisibility.isShown ||
			!onlineStatus.enabled
		) {
			return
		}
		const timer = window.setInterval(
			() => void store.refreshOnlineStatuses(),
			onlineStatus.intervalSeconds * 1000,
		)
		return () => window.clearInterval(timer)
	})

	$effect(() => {
		if (pageVisibility.isShown) return () => store.closeMenu()
	})

	async function changeView(view: SocialView): Promise<void> {
		store.showList(view)
		if (view !== playersView) return
		await tick()
		searchInput?.focus()
	}

	function search(): void {
		if (filterText.length < minimumSearchLength && !idSearch.test(filterText)) {
			searchError = players
				? `Enter at least ${minimumSearchLength} characters, or id: and a user ID.`
				: ""
			searchInput?.focus()
			return
		}
		searchError = ""
		const text = filterText
		unsavedChangesGuard.leave(() => store.searchPlayers(text))
	}

	const socialSubpages: SocialSubpage[] = ["avatar", "inventory"]

	const profilePages: ProfilePages = {
		get label() {
			return selected ? `${personName(selected)} pages` : "Profile pages"
		},
		get tabs() {
			return [
				{ id: "avatar", label: "Avatar" },
				{
					id: "inventory",
					label: "Inventory",
					unavailableReason: selected
						? store.inventoryUnavailableReason(selected.userId)
						: "",
				},
			]
		},
		get currentPage() {
			return store.subpage ?? ""
		},
		openPage: (page) => {
			const subpage = socialSubpages.find((knownSubpage) => knownSubpage === page)
			if (subpage) store.subpage = subpage
		},
		openOverview: () => void closeSubpage(),
	}
	setProfilePages(profilePages)

	async function closeSubpage(): Promise<void> {
		const closedSubpage = store.subpage
		store.subpage = null
		await tick()
		detailPane?.scrollTo({ top: 0 })
		detailPane
			?.querySelector<HTMLButtonElement>(
				`[data-subpage-button="${closedSubpage}"]`,
			)
			?.focus({ preventScroll: true })
	}

	function selectPerson(event: MouseEvent | KeyboardEvent, person: SocialUser): void {
		if (!isMultiSelectGesture(event)) {
			if (person.userId !== store.selectedUserId)
				unsavedChangesGuard.leave(() => store.select(person))
			return
		}
		const shownUserId = store.selectedUserId
		store.setSelecting(true)
		selection.add(
			shownUserId !== null && visibleUserIds.includes(shownUserId)
				? [shownUserId, person.userId]
				: [person.userId],
		)
	}

	function subtitle(person: SocialUser): string {
		return person.username ? `@${person.username}` : `ID ${person.userId}`
	}

	function rowLabel(person: SocialUser): string {
		const name = `${personName(person)}${person.hasVerifiedBadge ? ", verified" : ""}${person.username ? ` (@${person.username})` : ""}${person.trusted ? ", trusted friend" : ""}`
		if (person.request) return `${name}, friend request incoming`
		if (!person.onlineStatus) return name
		const detail = onlineStatusDetail(person.onlineStatus)
		return `${name}, ${onlineStatusLabel(person.onlineStatus)}${detail ? `: ${detail}` : ""}`
	}

	function emptyCopy(): { title: string; text: string } {
		switch (store.list) {
			case playersView:
				return { title: "No users found", text: "Try a different name." }
			case SocialList.SocialFollowers:
				return { title: "No followers", text: `Nobody follows ${owner} yet.` }
			case SocialList.SocialFollowing:
				return {
					title: "Not following anyone",
					text: `${owner} does not follow anyone yet.`,
				}
			case SocialList.SocialRequests:
				return {
					title: "No friend requests",
					text: `New friend requests to ${owner} appear here.`,
				}
			default:
				return subject
					? { title: "No friends", text: `${owner} has no friends yet.` }
					: {
							title: "No friends yet",
							text: `Friends that ${owner} adds on Roblox appear here.`,
						}
		}
	}

	function statusSummary(): string {
		const more = store.page?.nextCursor ? "+" : ""
		const online =
			store.list === SocialList.SocialFriends ? `, ${onlineCount} online` : ""
		return `${total}${more} ${current.noun}${online}`
	}

	notifyErrors("Action not completed", () => store.error)
	notifyErrors("List not loaded", () => store.loadError)
</script>

{#snippet personSummary(person: SocialUser, detail: string)}
	<span
		class={["flex w-full min-w-0 gap-2", detail ? "items-start" : "items-center"]}>
		<SocialAvatar
			imageUrl={person.imageUrl}
			onlineStatus={person.onlineStatus ?? undefined}
			className="size-9" />
		<span class="flex min-w-0 flex-col leading-snug">
			<strong
				class="flex min-w-0 items-center gap-1 text-sm font-semibold text-fg">
				<span class="truncate">{personName(person)}</span>
				{#if person.hasVerifiedBadge}<Icon
						svg={sealCheckIcon}
						class="shrink-0 text-fg-muted"
						size={12}
						aria-label="Verified" />{/if}
				{#if person.trusted}<Icon
						svg={shieldCheckFillIcon}
						class="shrink-0 animate-pop text-accent-strong"
						size={12}
						aria-label="Trusted friend" />{/if}
			</strong>
			<small
				class="truncate text-2xs text-fg-faint group-hover/row:text-fg-muted group-data-selected/row:text-fg-muted"
				>{subtitle(person)}</small>
			{#if detail && person.onlineStatus}<OnlineStatusLine
					onlineStatus={person.onlineStatus} />{/if}
		</span>
	</span>
{/snippet}

<main class="flex min-h-0 flex-1 flex-col bg-canvas" aria-label="Social">
	<div
		class="flex min-h-0 flex-1"
		style={`--sidebar-width: ${store.sidebarCollapsed ? 44 : store.sidebarWidth}px;`}>
		<WorkbenchSidebar
			label="Users"
			name="social"
			icon={handshakeIcon}
			bind:collapsed={store.sidebarCollapsed}
			bind:width={store.sidebarWidth}>
			{#snippet title()}Social{/snippet}
			{#snippet actions()}
				{#if !accountModerated}
					<SelectionModeButton
						noun={current.noun}
						isSelecting={selection.isSelecting}
						disabled={account.id === 0 ||
							!store.page ||
							store.removingSelected}
						onToggle={() => store.setSelecting(!selection.isSelecting)} />
				{/if}
				<button
					class="button-ghost"
					type="button"
					aria-label={store.loading ? "Refreshing list…" : "Refresh list"}
					aria-busy={store.loading}
					data-tooltip="Refresh list"
					data-tooltip-side="bottom-end"
					disabled={account.id === 0 || store.loading || accountModerated}
					onclick={() => void store.refresh()}>
					<RefreshIcon isRefreshing={store.loading} />
				</button>
			{/snippet}
			{#snippet tools()}
				{#if subject}
					{@const previous = store.trail.at(-2)}
					{@const backLabel = `Back to ${previous ? personName(previous) : `@${account.username}`}`}
					<nav
						class="flex h-7 min-w-0 animate-enter items-center gap-1 text-xs font-medium"
						aria-label="Browsing trail">
						<button
							class="button-ghost-sm"
							type="button"
							aria-label={backLabel}
							data-tooltip={backLabel}
							onclick={() =>
								unsavedChangesGuard.leave(() => store.back())}
							><Icon
								svg={caretLeftIcon}
								data-nudge="left"
								size={14}
								aria-hidden="true" /></button>
						<button
							class="max-w-24 shrink-0 truncate rounded-sm text-fg-faint transition-colors duration-100 hover:text-fg"
							type="button"
							aria-label={`Return to @${account.username}`}
							onclick={() =>
								unsavedChangesGuard.leave(() => store.back(0))}
							>@{account.username}</button>
						<Icon
							svg={caretRightIcon}
							class="shrink-0 text-fg-faint"
							size={12}
							aria-hidden="true" />
						{#if store.trail.length > 1}
							<span
								class="shrink-0 font-mono text-2xs text-fg-faint"
								aria-hidden="true">+{store.trail.length - 1}</span>
							<Icon
								svg={caretRightIcon}
								class="shrink-0 text-fg-faint"
								size={12}
								aria-hidden="true" />
						{/if}
						<span
							class="relative grid size-5 shrink-0 place-items-center overflow-hidden rounded-sm border border-line-strong bg-raised"
							aria-hidden="true"
							><ProfileImage url={subject.imageUrl} /></span>
						<span class="min-w-0 truncate text-fg" aria-current="page"
							>{personName(subject)}</span>
					</nav>
				{/if}
				<Select
					label="List"
					value={store.list}
					options={viewOptions}
					disabled={account.id === 0 || accountModerated}
					className="w-full"
					onChange={(view) => {
						if (view !== store.list) {
							unsavedChangesGuard.leave(() => void changeView(view))
						}
					}} />
				{#if store.showsTrustedFilter && store.page && !accountModerated}
					<div
						class="segmented animate-enter"
						role="group"
						aria-label="Show friends">
						<button
							type="button"
							aria-pressed={!store.trustedOnly}
							onclick={() => store.setTrustedOnly(false)}>
							All <span>{total}</span>
						</button>
						<button
							type="button"
							aria-pressed={store.trustedOnly}
							disabled={!store.page.people?.length ||
								store.page.unavailable?.includes("trusted")}
							onclick={() => store.setTrustedOnly(true)}>
							<Icon svg={shieldCheckIcon} size={14} aria-hidden="true" />
							Trusted friends <span>{store.trustedCount}</span>
						</button>
					</div>
				{/if}
				<form
					novalidate
					role="search"
					onsubmit={(event) => {
						event.preventDefault()
						search()
					}}>
					<div class="search-field" data-search-field>
						<Icon
							svg={magnifyingGlassIcon}
							size={16}
							aria-hidden="true" /><input
							type="search"
							placeholder={players
								? "Search users or id:123"
								: `Filter ${current.noun}`}
							aria-label={players
								? "Search Roblox users by username, display name, or id: and a user ID"
								: `Filter ${current.noun}, or press Enter to search Roblox users`}
							aria-invalid={searchError ? "true" : undefined}
							maxlength={50}
							disabled={account.id === 0 || accountModerated}
							bind:this={searchInput}
							bind:value={store.query}
							oninput={() =>
								(searchError = "")} />{#if store.query}<button
								type="button"
								aria-label="Clear search"
								onclick={() => {
									store.query = ""
									searchError = ""
									searchInput?.focus()
								}}
								><Icon
									svg={xIcon}
									size={14}
									aria-hidden="true" /></button
							>{/if}
					</div>
					{#if searchError}
						<p class="mt-1 text-xs text-danger-muted" role="alert">
							{searchError}
						</p>
					{/if}
				</form>
			{/snippet}
			<div class="relative grid min-h-0 flex-1 grid-rows-1">
				<div
					class={[
						"min-h-0 scrollbar-stable overflow-y-auto",
						((players && store.playerQuery) || selection.isSelecting) &&
							"pb-12",
					]}
					data-load-more-root
					role="group"
					aria-label={current.label}
					data-list
					aria-busy={store.loading || store.loadingMore}>
					{#if !store.page && store.loading}
						<SkeletonList
							label={players
								? "Searching Roblox"
								: `Loading ${current.noun}…`}>
							{#snippet row(index)}<SkeletonMediaRow {index} />{/snippet}
						</SkeletonList>
					{/if}
					{#each store.people as person (person.userId)}
						{@const active = store.selectedUserId === person.userId}
						{@const detail = person.onlineStatus
							? onlineStatusDetail(person.onlineStatus)
							: ""}
						{#if selection.isSelecting}
							{@const checked = selection.has(person.userId)}
							<label
								class={[
									"group/row list-row relative flex w-full cursor-pointer items-center gap-2 border-b border-line-subtle px-3",
									detail ? "h-16" : "h-12",
								]}
								data-selected={checked || undefined}>
								<span
									class={[
										"checkbox shrink-0",
										detail && "mt-2.5 self-start",
									]}>
									<input
										type="checkbox"
										data-list-item
										tabindex={person.userId === tabStopUserId
											? 0
											: -1}
										aria-label={`Select ${rowLabel(person)}`}
										{checked}
										disabled={store.removingSelected}
										onkeydown={moveListFocus}
										onchange={() =>
											selection.toggle(person.userId)} />
									<CheckboxMark />
								</span>
								{@render personSummary(person, detail)}
							</label>
						{:else}
							<button
								class={[
									"group/row list-row relative flex w-full flex-col justify-center border-b border-line-subtle px-3 text-left",
									detail ? "h-16" : "h-12",
								]}
								data-selected={active || undefined}
								data-open={store.menu?.person.userId ===
									person.userId || undefined}
								type="button"
								aria-current={active ? "true" : undefined}
								aria-haspopup="menu"
								data-list-item
								tabindex={person.userId === tabStopUserId ? 0 : -1}
								aria-label={rowLabel(person)}
								onclick={(event) => selectPerson(event, person)}
								oncontextmenu={(event) =>
									store.openMenu(event, person, false)}
								onkeydown={(event) => {
									if (
										event.key === "ContextMenu" ||
										(event.shiftKey && event.key === "F10")
									)
										store.openMenu(event, person, false)
									if (
										(event.key === " " || event.key === "Enter") &&
										isMultiSelectGesture(event)
									) {
										event.preventDefault()
										selectPerson(event, person)
									}
									moveListFocus(event)
								}}>
								{@render personSummary(person, detail)}
							</button>
						{/if}
					{/each}
					{#if !players && filterText.length >= minimumSearchLength}
						<button
							class="list-row flex h-10 w-full items-center gap-2 border-b border-line-subtle px-3 text-left text-xs text-fg-muted"
							type="button"
							onclick={search}>
							<Icon
								svg={magnifyingGlassIcon}
								class="shrink-0"
								size={16}
								aria-hidden="true" />
							<span class="min-w-0 flex-1 truncate"
								>Search users for <strong class="font-medium text-fg"
									>"{filterText}"</strong
								></span>
							<Icon
								svg={arrowRightIcon}
								class="shrink-0"
								data-nudge="right"
								size={14}
								aria-hidden="true" />
						</button>
					{/if}
					{#if store.page?.nextCursor && (players || !store.query)}
						<LoadMore
							pageKey={store.page?.nextCursor}
							label={`Load more ${current.noun}`}
							loadingLabel={`Loading more ${current.noun}…`}
							isLoadingMore={store.loadingMore}
							hasFailed={!!store.loadError}
							isDisabled={store.loading}
							onLoadMore={() => void store.load(true)} />
					{/if}
				</div>
				{#if selection.isSelecting}
					<SelectionToolbar
						label="Selected users"
						selectedCount={selection.selectedCount}
						isAllShownSelected={selection.areAllSelected(visibleUserIds)}
						canSelectAll={visibleUserIds.length > 0}
						isBusy={store.removingSelected}
						onToggleAll={() => selection.toggleAll(visibleUserIds)}
						onStop={() => store.setSelecting(false)}>
						<SelectionActionsMenu
							noun="users"
							selectedCount={selection.selectedCount}
							actions={selectionActions}
							isBusy={store.removingSelected} />
					</SelectionToolbar>
				{/if}
				{#if players && store.playerQuery && !selection.isSelecting}
					<div
						class="pointer-events-none absolute inset-x-0 bottom-2 flex justify-center">
						<button
							class="pointer-events-auto button bg-raised shadow-float hover:bg-raised-hover"
							type="button"
							in:menuIn
							out:menuOut
							onclick={() =>
								unsavedChangesGuard.leave(() => {
									store.clearPlayers()
									searchError = ""
									searchInput?.focus()
								})}>
							<Icon svg={xIcon} size={14} aria-hidden="true" />
							<span>Clear search</span>
						</button>
					</div>
				{/if}
			</div>
		</WorkbenchSidebar>
		<div
			class={[
				"@container min-w-0 flex-1",
				selected && store.subpage
					? "overflow-hidden"
					: "overflow-x-hidden overflow-y-auto",
			]}
			bind:this={detailPane}>
			{#if selected && store.subpage === "avatar"}
				{#key `${account.id}:${selected.userId}`}
					<AvatarPage
						{accounts}
						{notifications}
						accountId={account.id}
						userId={selected.userId}
						username={selected.username || String(selected.userId)} />
				{/key}
			{:else if selected && store.subpage === "inventory"}
				{#key `${account.id}:${selected.userId}`}
					<InventoryPage
						{accounts}
						{notifications}
						accountId={account.id}
						userId={selected.userId}
						username={selected.username || String(selected.userId)}
						bind:sidebarWidth={store.inventorySidebarWidth} />
				{/key}
			{:else if selected}
				{#key selected.userId}
					<div class="animate-enter">
						<SocialProfile
							{store}
							{accounts}
							person={selected}
							{onFillLaunch}
							{onFillLaunchUser}
							onEditNickname={(nickname) =>
								onEditNickname(selected, nickname)}
							{onRelationshipAction}
							onOpenSubpage={(subpage) => (store.subpage = subpage)}
							{onShowCreations} />
					</div>
				{/key}
			{:else}
				{@const empty = emptyCopy()}
				<div class="empty-state h-full" role="status">
					{#if accountModerated}<Icon
							svg={prohibitIcon}
							class="text-danger-muted"
							size={28}
							aria-hidden="true" />
						<h2>
							@{account.username} is {moderationLabel(
								account.moderation,
							).toLowerCase()}
						</h2>
						<p>
							Roblox blocks friends and user search for this account.
							Select another account in the status bar.
						</p>
					{:else if account.id === 0 && accounts.loadingAccounts}<Icon
							svg={circleNotchIcon}
							class="spinner"
							size={28}
							aria-hidden="true" />
						<h2>Loading accounts…</h2>
					{:else if account.id === 0}<Icon
							svg={usersIcon}
							size={28}
							aria-hidden="true" />
						<h2>No accounts yet</h2>
						<p>Add an account in Accounts to browse friends and users.</p>
					{:else if players && !store.playerQuery}<Icon
							svg={magnifyingGlassIcon}
							size={28}
							aria-hidden="true" />
						<h2>Search Roblox users</h2>
						<p>Enter a username or display name, then press Enter.</p>
					{:else if !store.page && store.loading}<Icon
							svg={circleNotchIcon}
							class="spinner"
							size={28}
							aria-hidden="true" />
						<h2>
							{players ? "Searching Roblox…" : `Loading ${current.noun}…`}
						</h2>
					{:else if !store.page && store.loadError}<Icon
							svg={warningIcon}
							size={28}
							aria-hidden="true" />
						<h2>
							{players ? "User search unavailable" : "List unavailable"}
						</h2>
						<button
							class="button"
							type="button"
							onclick={() => void store.load()}>Try again</button>
					{:else if total === 0}<Icon
							svg={players
								? magnifyingGlassIcon
								: requestsOpen
									? userPlusIcon
									: handshakeIcon}
							size={28}
							aria-hidden="true" />
						<h2>{empty.title}</h2>
						<p>{empty.text}</p>
					{:else if store.people.length === 0}<Icon
							svg={magnifyingGlassIcon}
							size={28}
							aria-hidden="true" />
						<h2>No matches</h2>
						<p>Press Enter to search all of Roblox instead.</p>
					{:else}<Icon
							svg={requestsOpen ? userPlusIcon : handshakeIcon}
							size={28}
							aria-hidden="true" />
						<h2>
							{requestsOpen ? "Select a friend request" : "Select a user"}
						</h2>
						<p>
							{requestsOpen
								? "Select a request to see who sent it, then accept or decline it."
								: "Select a user to see their profile. Select a friend or follower count to browse that list."}
						</p>
					{/if}
				</div>
			{/if}
		</div>
	</div>
	<footer
		class="flex h-6 shrink-0 items-center justify-between border-t border-line-subtle bg-surface pl-3 text-2xs text-fg-faint"
		aria-label="Social status">
		<div class="flex min-w-0 items-center gap-1">
			<AccountSwitcher store={accounts} />
			<StatusTrail
				parts={selected
					? [personName(selected), openPageLabel(profilePages)].filter(
							Boolean,
						)
					: []} />
		</div>
		{#if store.page}
			<span class="ml-auto truncate pr-3" aria-live="polite"
				>{statusSummary()}</span>
		{/if}
	</footer>
</main>

{#if store.menu}
	<SocialMenu {store} menu={store.menu} {onFillLaunch} {onRelationshipAction} />
{/if}

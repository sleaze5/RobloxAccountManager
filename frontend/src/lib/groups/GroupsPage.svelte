<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import LoadMore from "../shared/LoadMore.svelte"
	import arrowRightIcon from "@phosphor-icons/core/regular/arrow-right.svg?raw"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import magnifyingGlassIcon from "@phosphor-icons/core/regular/magnifying-glass.svg?raw"
	import sealCheckIcon from "@phosphor-icons/core/regular/seal-check.svg?raw"
	import starFillIcon from "@phosphor-icons/core/fill/star-fill.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import warningIcon from "@phosphor-icons/core/regular/warning.svg?raw"
	import signOutIcon from "@phosphor-icons/core/regular/sign-out.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { GroupSummary } from "../backend/bridge"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import AccountSwitcher from "../layout/AccountSwitcher.svelte"
	import WorkbenchSidebar from "../layout/WorkbenchSidebar.svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import CheckboxMark from "../shared/CheckboxMark.svelte"
	import ConfirmationDialog from "../shared/ConfirmationDialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import { isMultiSelectGesture } from "../shared/list-selection.svelte"
	import { moveListFocus } from "../shared/move-shortcut"
	import SelectionActionsMenu from "../shared/SelectionActionsMenu.svelte"
	import SelectionModeButton from "../shared/SelectionModeButton.svelte"
	import SearchResultsBar from "../shared/SearchResultsBar.svelte"
	import SelectionToolbar from "../shared/SelectionToolbar.svelte"
	import RefreshIcon from "../shared/RefreshIcon.svelte"
	import { matchesSearch, searchTerms } from "../shared/search"
	import SkeletonList from "../shared/SkeletonList.svelte"
	import SkeletonMediaRow from "../shared/SkeletonMediaRow.svelte"
	import GroupContextMenu from "./GroupContextMenu.svelte"
	import GroupGamesPage from "./GroupGamesPage.svelte"
	import GroupIcon from "./GroupIcon.svelte"
	import GroupItemsPage from "./GroupItemsPage.svelte"
	import GroupJoinRequestsPage from "./GroupJoinRequestsPage.svelte"
	import GroupMembersPage from "./GroupMembersPage.svelte"
	import GroupProfileView from "./GroupProfileView.svelte"
	import GroupSettingsPage from "./GroupSettingsPage.svelte"
	import { primaryGroupConfirmation } from "./group-confirmations"
	import { minGroupSearchLength } from "./groups-store.svelte"
	import type { GroupsStore, GroupSubpage } from "./groups-store.svelte"
	import { openPageLabel, setProfilePages } from "../shared/profile-pages"
	import type { ProfilePages } from "../shared/profile-pages"
	import StatusTrail from "../layout/StatusTrail.svelte"
	import { tick, untrack } from "svelte"

	let {
		store,
		accounts,
		notifications,
		onShowCreations,
	}: {
		store: GroupsStore
		accounts: AccountStore
		notifications: NotificationCenter
		onShowCreations: (groupName: string) => void
	} = $props()

	const compactNumbers = new Intl.NumberFormat("en-US", {
		notation: "compact",
		maximumFractionDigits: 1,
	})
	function memberCountText(group: GroupSummary): string {
		return `${compactNumbers.format(group.memberCount)} ${group.memberCount === 1 ? "member" : "members"}`
	}

	let searchInput = $state<HTMLInputElement | undefined>(undefined),
		detailPane = $state<HTMLElement | undefined>(undefined)

	const isSearchMode = $derived(store.mode === "search"),
		hasSearch = $derived(isSearchMode && !!store.searchedText),
		account = $derived(accounts.selectedAccount),
		terms = $derived(isSearchMode ? [] : searchTerms(store.query)),
		myGroups = $derived(store.myGroups?.groups ?? []),
		shownMyGroups = $derived(
			terms.length === 0
				? myGroups
				: myGroups.filter((userGroup) =>
						matchesSearch(
							terms,
							`${userGroup.group.name} ${userGroup.role.name}`,
						),
					),
		),
		shownPendingGroups = $derived(
			terms.length === 0
				? store.pendingGroups
				: store.pendingGroups.filter((group) =>
						matchesSearch(terms, group.name),
					),
		),
		rows = $derived<{ group: GroupSummary; detail: string }[]>(
			isSearchMode
				? store.searchResults.map((group) => ({
						group,
						detail: memberCountText(group),
					}))
				: [
						...shownMyGroups.map((userGroup) => ({
							group: userGroup.group,
							detail: `${userGroup.role.name} · Rank ${userGroup.role.rank}`,
						})),
						...shownPendingGroups.map((group) => ({
							group,
							detail: `Join request sent · ${memberCountText(group)}`,
						})),
					],
		),
		isListLoading = $derived(
			isSearchMode
				? store.isSearching && store.searchResults.length === 0
				: store.isLoadingMyGroups && !store.myGroups,
		),
		listError = $derived(isSearchMode ? store.searchError : store.myGroupsError),
		tabStopGroupId = $derived(
			(rows.find((row) => row.group.groupId === store.selectedGroupId) ?? rows[0])
				?.group.groupId,
		),
		shownGroupIds = $derived(rows.map((row) => row.group.groupId)),
		selection = $derived(store.selection),
		leavableSelectedGroupIds = $derived(
			selection.selectedKeys.filter((groupId) => store.canLeave(groupId)),
		),
		selectionActions = $derived<MenuAction[]>([
			...(
				[
					{ field: "name", label: "Names", icon: textTIcon },
					{ field: "groupId", label: "Group IDs", icon: hashIcon },
					{ field: "link", label: "Group links", icon: linkIcon },
				] as const
			).map((copyOption) => ({
				label: copyOption.label,
				icon: copyOption.icon,
				section: "Copy, one per line",
				accessibleLabel: `Copy ${copyOption.label.toLowerCase()}`,
				onSelect: () =>
					void store.copySelectedField(
						rows.map((row) => row.group),
						copyOption.field,
					),
			})),
			...(leavableSelectedGroupIds.length > 0
				? [
						{
							label:
								leavableSelectedGroupIds.length > 1
									? `Leave ${leavableSelectedGroupIds.length} groups`
									: "Leave group",
							icon: signOutIcon,
							tone: "danger" as const,
							disabled:
								store.isLeavingGroups || store.pendingAction !== null,
							onSelect: () =>
								(leavingGroupIds = leavableSelectedGroupIds),
						},
					]
				: []),
		])
	let leavingGroupIds = $state<number[] | null>(null)

	// A selected group that the list no longer shows, such as after a new
	// search, leaves the selection.
	$effect(() => {
		const remaining = shownGroupIds
		untrack(() => selection.keepOnly(remaining))
	})

	$effect(() => {
		if (accounts.vault.unlocked) store.bindAccount(account.id)
	})

	// A new group or subpage starts at the top of the detail pane.
	$effect(() => {
		void store.selectedGroupId
		void store.subpage
		detailPane?.scrollTo({ top: 0 })
	})

	const groupSubpages: GroupSubpage[] = [
		"members",
		"games",
		"items",
		"joinRequests",
		"settings",
	]

	const profilePages: ProfilePages = {
		get label() {
			return `${store.profile?.details.group.name ?? "Group"} pages`
		},
		get tabs() {
			return [
				{ id: "members", label: "Members" },
				{ id: "games", label: "Games" },
				{ id: "items", label: "Items" },
				...(store.profile?.membership.permissions.canAcceptJoinRequests
					? [{ id: "joinRequests", label: "Join requests" }]
					: []),
				...(store.profile?.membership.permissions.canConfigure
					? [{ id: "settings", label: "Settings" }]
					: []),
			]
		},
		get currentPage() {
			return store.subpage ?? ""
		},
		openPage: (page) => {
			const subpage = groupSubpages.find((knownSubpage) => knownSubpage === page)
			if (subpage) store.subpage = subpage
		},
		openOverview: () => void closeSubpage(),
	}
	setProfilePages(profilePages)

	async function closeSubpage(): Promise<void> {
		const closedSubpage = store.subpage
		store.subpage = null
		await tick()
		detailPane
			?.querySelector<HTMLButtonElement>(
				`[data-subpage-button="${closedSubpage}"]`,
			)
			?.focus({ preventScroll: true })
	}

	function selectGroup(event: MouseEvent | KeyboardEvent, groupId: number): void {
		if (!isMultiSelectGesture(event)) {
			store.showGroup(groupId)
			return
		}
		const shownGroupId = store.selectedGroupId
		store.closeMenu()
		selection.setSelecting(true)
		selection.add(
			shownGroupId && shownGroupIds.includes(shownGroupId)
				? [shownGroupId, groupId]
				: [groupId],
		)
	}

	async function leaveGroups(groupIds: number[]): Promise<void> {
		await store.leaveGroups(groupIds)
		leavingGroupIds = null
	}

	function leaveDescription(groupIds: number[]): string {
		if (groupIds.length > 1)
			return `This account will leave ${groupIds.length} groups and lose its roles in them. Joining again may need approval.`
		const name = myGroups.find(
			(userGroup) => userGroup.group.groupId === groupIds[0],
		)?.group.name
		return `This account will leave ${name ?? "the group"} and lose its role. Joining again may need approval.`
	}

	function submitSearch(): void {
		if (store.query.trim().length >= minGroupSearchLength) void store.search()
		else searchInput?.focus()
	}

	notifyErrors("Groups not loaded", () => listError)

	let primaryChange = $state<{ group: GroupSummary; isPrimary: boolean } | null>(null)

	async function changePrimaryGroup(
		groupId: number,
		isPrimary: boolean,
	): Promise<void> {
		const isSaved = await (isPrimary
			? store.removePrimary(groupId)
			: store.makePrimary(groupId))
		if (isSaved) primaryChange = null
	}
</script>

{#snippet groupSummary(group: GroupSummary, detail: string)}
	<GroupIcon url={group.iconUrl} />
	<span class="flex min-w-0 flex-col leading-snug">
		<strong
			class="inline-flex min-w-0 items-center gap-1 text-xs font-semibold text-fg"
			><span class="truncate">{group.name}</span>{#if group.hasVerifiedBadge}<Icon
					svg={sealCheckIcon}
					class="shrink-0 text-fg-muted"
					size={12}
					aria-label="Verified group" />{/if}{#if store.myGroups?.primaryGroupId === group.groupId}<Icon
					svg={starFillIcon}
					class="shrink-0 animate-pop text-accent-strong"
					size={12}
					aria-label="Primary group" />{/if}</strong>
		<span class="truncate text-2xs text-fg-muted">{detail}</span>
	</span>
{/snippet}

<main class="flex min-h-0 flex-1 flex-col bg-canvas" aria-label="Groups">
	<div
		class="flex min-h-0 flex-1"
		style={`--sidebar-width: ${store.sidebarCollapsed ? 44 : store.sidebarWidth}px;`}>
		<WorkbenchSidebar
			label="Group list"
			name="groups"
			icon={usersThreeIcon}
			count={isSearchMode ? undefined : myGroups.length}
			bind:collapsed={store.sidebarCollapsed}
			bind:width={store.sidebarWidth}>
			{#snippet title()}Groups
				{#if !isSearchMode && store.myGroups}<span class="heading-count"
						>{myGroups.length}</span
					>{/if}{/snippet}
			{#snippet actions()}
				<SelectionModeButton
					noun="groups"
					isSelecting={selection.isSelecting}
					disabled={rows.length === 0 && !selection.isSelecting}
					onToggle={() => {
						store.closeMenu()
						selection.setSelecting(!selection.isSelecting)
					}} />
				<button
					class="button-ghost"
					type="button"
					aria-label={store.isLoadingMyGroups
						? "Refreshing groups…"
						: "Refresh groups"}
					data-tooltip="Refresh groups"
					aria-busy={store.isLoadingMyGroups}
					disabled={store.isLoadingMyGroups || isSearchMode}
					onclick={() => void store.refreshMyGroups()}>
					<RefreshIcon isRefreshing={store.isLoadingMyGroups} />
				</button>
			{/snippet}
			{#snippet tools()}
				<form
					novalidate
					class="flex items-center gap-1"
					role="search"
					onsubmit={(event) => {
						event.preventDefault()
						if (isSearchMode) submitSearch()
					}}>
					<div class="search-field">
						<Icon
							svg={magnifyingGlassIcon}
							size={16}
							aria-hidden="true" /><input
							type="search"
							placeholder={isSearchMode
								? "Search Roblox groups"
								: "Filter my groups"}
							aria-label={isSearchMode
								? "Search Roblox groups by name, or by group ID with id:"
								: "Filter my groups by name or role"}
							maxlength={50}
							autocomplete="off"
							spellcheck="false"
							bind:this={searchInput}
							data-groups-search
							bind:value={store.query} />{#if store.query}<button
								type="button"
								aria-label="Clear search"
								onclick={() => {
									store.query = ""
									searchInput?.focus()
								}}
								><Icon
									svg={xIcon}
									size={14}
									aria-hidden="true" /></button
							>{/if}
					</div>
					{#if isSearchMode}
						<button
							class="button-icon size-8 shrink-0"
							type="submit"
							aria-label="Search Roblox groups"
							aria-busy={store.isSearching}
							data-tooltip="Search Roblox groups"
							data-tooltip-side="bottom-end">
							{#if store.isSearching}<Icon
									svg={circleNotchIcon}
									class="spinner"
									size={16}
									aria-hidden="true" />{:else}<Icon
									svg={arrowRightIcon}
									size={16}
									aria-hidden="true" />{/if}
						</button>
					{/if}
				</form>
				<div class="segmented" role="group" aria-label="Show groups">
					<button
						type="button"
						aria-pressed={!isSearchMode}
						onclick={() => store.show("mine")}>
						<Icon svg={usersThreeIcon} size={14} aria-hidden="true" />My
						groups
					</button>
					<button
						type="button"
						aria-pressed={isSearchMode}
						onclick={() => {
							store.show("search")
							searchInput?.focus()
						}}>
						<Icon
							svg={magnifyingGlassIcon}
							size={14}
							aria-hidden="true" />Search
					</button>
				</div>
			{/snippet}
			<div class="relative grid min-h-0 flex-1 grid-rows-1">
				<div
					class={[
						"min-h-0 scrollbar-stable overflow-y-auto",
						(selection.isSelecting || hasSearch) && "pb-12",
					]}
					role="group"
					aria-label={isSearchMode ? "Group search results" : "My groups"}
					data-list
					aria-busy={isListLoading}
					data-load-more-root>
					{#if isListLoading}
						<SkeletonList
							label={isSearchMode
								? "Searching groups…"
								: "Loading groups…"}>
							{#snippet row(index)}<SkeletonMediaRow {index} />{/snippet}
						</SkeletonList>
					{:else if rows.length > 0}
						{#each rows as row (row.group.groupId)}
							{const isSelected = $derived(
								store.selectedGroupId === row.group.groupId,
							)}
							{#if selection.isSelecting}
								{const isChecked = $derived(
									selection.has(row.group.groupId),
								)}
								<label
									class="list-row relative flex h-12 w-full cursor-pointer items-center gap-2 border-b border-line-subtle px-3"
									data-selected={isChecked || undefined}>
									<span class="checkbox shrink-0">
										<input
											type="checkbox"
											data-list-item
											tabindex={row.group.groupId ===
											tabStopGroupId
												? 0
												: -1}
											aria-label={`Select ${row.group.name}`}
											checked={isChecked}
											onkeydown={moveListFocus}
											onchange={() =>
												selection.toggle(row.group.groupId)} />
										<CheckboxMark />
									</span>
									{@render groupSummary(row.group, row.detail)}
								</label>
							{:else}
								<button
									class="list-row relative flex h-12 w-full items-center gap-2 border-b border-line-subtle px-3 text-left"
									type="button"
									data-selected={isSelected || undefined}
									data-open={store.menu?.group.groupId ===
										row.group.groupId || undefined}
									aria-current={isSelected ? "true" : undefined}
									aria-haspopup="menu"
									data-list-item
									tabindex={row.group.groupId === tabStopGroupId
										? 0
										: -1}
									onclick={(event) =>
										selectGroup(event, row.group.groupId)}
									oncontextmenu={(event) =>
										store.openMenu(event, row.group, false)}
									onkeydown={(event) => {
										if (
											event.key === "ContextMenu" ||
											(event.shiftKey && event.key === "F10")
										)
											store.openMenu(event, row.group, false)
										if (
											(event.key === " " ||
												event.key === "Enter") &&
											isMultiSelectGesture(event)
										) {
											event.preventDefault()
											selectGroup(event, row.group.groupId)
										}
										moveListFocus(event)
									}}>
									{@render groupSummary(row.group, row.detail)}
								</button>
							{/if}
						{/each}
						{#if isSearchMode && store.searchCursor}
							<LoadMore
								pageKey={store.searchResults.length}
								label="Load more results"
								loadingLabel="Loading more results…"
								isLoadingMore={store.isSearching}
								hasFailed={!!store.searchError}
								onLoadMore={() => void store.loadMoreSearchResults()} />
						{/if}
					{/if}
				</div>
				{#if selection.isSelecting}
					<SelectionToolbar
						label="Selected groups"
						selectedCount={selection.selectedCount}
						isAllShownSelected={selection.areAllSelected(shownGroupIds)}
						canSelectAll={shownGroupIds.length > 0}
						onToggleAll={() => selection.toggleAll(shownGroupIds)}
						onStop={() => selection.setSelecting(false)}>
						<SelectionActionsMenu
							noun="groups"
							selectedCount={selection.selectedCount}
							actions={selectionActions} />
					</SelectionToolbar>
				{:else if hasSearch}
					<SearchResultsBar
						count={rows.length}
						hasMore={!!store.searchCursor}
						onClear={() => {
							store.clearSearch()
							searchInput?.focus()
						}} />
				{/if}
			</div>
		</WorkbenchSidebar>
		<div
			class={[
				"@container min-w-0 flex-1 border-l border-line-subtle",
				store.subpage ? "overflow-hidden" : "overflow-x-hidden overflow-y-auto",
			]}
			bind:this={detailPane}>
			{#if !store.selectedGroupId && !isListLoading && rows.length === 0}
				{#if listError}
					<div class="empty-state h-full">
						<Icon svg={warningIcon} size={28} aria-hidden="true" />
						<h2>Groups unavailable</h2>
						<button
							class="button"
							type="button"
							onclick={() =>
								void (isSearchMode
									? store.search()
									: store.refreshMyGroups())}>Try again</button>
					</div>
				{:else}
					<div class="empty-state h-full" role="status">
						<Icon
							svg={isSearchMode ? magnifyingGlassIcon : usersThreeIcon}
							size={28}
							aria-hidden="true" />
						{#if isSearchMode}
							<h2>
								{store.searchedText
									? "No matching groups"
									: "Search Roblox groups"}
							</h2>
							<p>
								{store.searchedText
									? "No group matches this search. Try another name or ID."
									: "Enter at least 2 characters of a group name, or a group ID like id:1234."}
							</p>
						{:else if terms.length > 0}
							<h2>No matching groups</h2>
							<p>Change the search to find a group.</p>
							<button
								class="button"
								type="button"
								onclick={() => {
									store.query = ""
									searchInput?.focus()
								}}>Clear search</button>
						{:else}
							<h2>No groups yet</h2>
							<p>
								@{account.username} is not in any group. Search to find one.
							</p>
							<button
								class="button"
								type="button"
								onclick={() => {
									store.show("search")
									searchInput?.focus()
								}}>Search groups</button>
						{/if}
					</div>
				{/if}
			{:else if !store.selectedGroupId}
				<div class="empty-state h-full" role="status">
					<Icon svg={usersThreeIcon} size={28} aria-hidden="true" />
					<h2>Select a group</h2>
					<p>
						Select a group from the list, or search Roblox groups by name or
						ID.
					</p>
				</div>
			{:else if store.subpage === "members"}
				{#key `${store.accountId}:${store.selectedGroupId}`}
					<GroupMembersPage {store} {notifications} />
				{/key}
			{:else if store.subpage === "games"}
				{#key `${store.accountId}:${store.selectedGroupId}`}
					<GroupGamesPage {store} />
				{/key}
			{:else if store.subpage === "items"}
				{#key `${store.accountId}:${store.selectedGroupId}`}
					<GroupItemsPage
						{store}
						{accounts}
						{notifications}
						{onShowCreations} />
				{/key}
			{:else if store.subpage === "joinRequests"}
				{#key `${store.accountId}:${store.selectedGroupId}`}
					<GroupJoinRequestsPage {store} {notifications} />
				{/key}
			{:else if store.subpage === "settings"}
				{#key `${store.accountId}:${store.selectedGroupId}`}
					<GroupSettingsPage {store} />
				{/key}
			{:else}
				{#key store.selectedGroupId}
					<div class="animate-enter">
						<GroupProfileView {store} />
					</div>
				{/key}
			{/if}
		</div>
	</div>
	<footer class="status-strip justify-between" aria-label="Group list">
		<div class="flex min-w-0 items-center gap-1">
			<AccountSwitcher store={accounts} />
			<StatusTrail
				parts={store.selectedGroupId && store.profile
					? [
							store.profile.details.group.name,
							openPageLabel(profilePages),
						].filter(Boolean)
					: []} />
		</div>
	</footer>
</main>

{#if store.menu}
	<GroupContextMenu
		{store}
		menu={store.menu}
		onLeave={(groupIds) => (leavingGroupIds = groupIds)}
		onChangePrimary={(group, isPrimary) =>
			(primaryChange = { group, isPrimary })} />
{/if}

{#if primaryChange}
	{const { group, isPrimary } = $derived(primaryChange)}
	<ConfirmationDialog
		{...primaryGroupConfirmation(group.name, isPrimary)}
		tone="primary"
		account={store.account}
		isWorking={store.pendingAction !== null}
		onConfirm={() => void changePrimaryGroup(group.groupId, isPrimary)}
		onCancel={() => (primaryChange = null)} />
{/if}

{#if leavingGroupIds}
	{const groupIds = $derived(leavingGroupIds)}
	<ConfirmationDialog
		title={groupIds.length > 1
			? `Leave ${groupIds.length} groups?`
			: "Leave group?"}
		description={leaveDescription(groupIds)}
		confirmLabel={groupIds.length > 1
			? `Leave ${groupIds.length} groups`
			: "Leave group"}
		progressLabel="Leaving…"
		account={store.account}
		isWorking={store.isLeavingGroups}
		onConfirm={() => void leaveGroups(groupIds)}
		onCancel={() => (leavingGroupIds = null)} />
{/if}

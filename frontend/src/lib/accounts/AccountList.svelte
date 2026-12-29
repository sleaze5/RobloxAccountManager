<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import LoadMore from "../shared/LoadMore.svelte"
	import CheckboxMark from "../shared/CheckboxMark.svelte"
	import dotsSixVerticalIcon from "@phosphor-icons/core/regular/dots-six-vertical.svg?raw"
	import starFillIcon from "@phosphor-icons/core/fill/star-fill.svg?raw"
	import warningCircleIcon from "@phosphor-icons/core/regular/warning-circle.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import SkeletonMediaRow from "../shared/SkeletonMediaRow.svelte"
	import SkeletonList from "../shared/SkeletonList.svelte"
	import { tick } from "svelte"
	import { isMoveShortcut, moveListFocus } from "../shared/move-shortcut"
	import type { WorkspaceState } from "../layout/workspace-state.svelte"
	import { unsavedChangesGuard } from "../layout/unsaved-changes-guard"
	import AccountAvatar from "./AccountAvatar.svelte"
	import type { AccountStore } from "./account-store.svelte"
	import { SessionState } from "../backend/bridge"
	import {
		onlineStatusDetail,
		onlineStatusLabel,
		sessionAttentionLabel,
	} from "./account-model"
	import ModerationLine from "./ModerationLine.svelte"
	import { moderationLabel } from "./moderation.svelte"
	import OnlineStatusLine from "./OnlineStatusLine.svelte"
	import VoiceSuspensionIcon from "./VoiceSuspensionIcon.svelte"
	import StandingLine from "./StandingLine.svelte"
	import { isStandingBelowAllGood, standingLabel } from "./account-standing"

	interface DropTarget {
		accountId: number
		after: boolean
	}

	let {
			store,
			workspace,
		}: {
			store: AccountStore
			workspace: WorkspaceState
		} = $props(),
		draggedAccountId = $state<number | null>(null),
		dropTarget = $state<DropTarget | null>(null),
		moveAnnouncement = $state("")

	function selectAccount(accountId: number, toggle = false): void {
		workspace.closeAccountMenus()
		const isOnlySelected =
			!store.multipleSelected && store.selectedAccount.id === accountId
		if (isOnlySelected) return
		unsavedChangesGuard.leave(() => {
			if (toggle) store.toggleAccount(accountId)
			else store.selectAccount(accountId)
		})
	}

	function openContextMenu(
		event: MouseEvent | KeyboardEvent,
		accountId: number,
	): void {
		if (!store.selectedAccountIds.includes(accountId)) {
			unsavedChangesGuard.leave(() => store.selectAccount(accountId))
		}
		// The menu opens only when the account is selected now, not after a
		// confirmation to discard unsaved changes.
		if (store.selectedAccountIds.includes(accountId)) {
			workspace.openAccountContextMenu(event, accountId, false)
		}
	}

	function handleContextKey(event: KeyboardEvent, accountId: number): void {
		if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) {
			openContextMenu(event, accountId)
		}
	}

	function startDrag(event: DragEvent, accountId: number): void {
		if (store.busy || store.multipleSelected || store.accounts.length < 2) {
			event.preventDefault()
			return
		}
		draggedAccountId = accountId
		dropTarget = null
		workspace.closeAccountMenus()
		if (event.dataTransfer) {
			event.dataTransfer.effectAllowed = "move"
			event.dataTransfer.setData("text/plain", String(accountId))
		}
	}

	function updateDropTarget(event: DragEvent, accountId: number): void {
		if (
			store.multipleSelected ||
			draggedAccountId === null ||
			draggedAccountId === accountId
		) {
			return
		}
		if (!(event.currentTarget instanceof HTMLElement)) {
			return
		}

		event.preventDefault()
		if (event.dataTransfer) {
			event.dataTransfer.dropEffect = "move"
		}
		const bounds = event.currentTarget.getBoundingClientRect()
		dropTarget = {
			accountId,
			after: event.clientY >= bounds.top + bounds.height / 2,
		}
	}

	function finishDrag(): void {
		draggedAccountId = null
		dropTarget = null
	}

	function dropAccount(event: DragEvent, accountId: number): void {
		event.preventDefault()
		const sourceID = draggedAccountId,
			after = dropTarget?.accountId === accountId && dropTarget.after
		finishDrag()
		if (store.multipleSelected || sourceID === null || sourceID === accountId) {
			return
		}
		void store.moveAccount(sourceID, accountId, after)
	}

	async function moveWithKeyboard(
		event: KeyboardEvent,
		accountId: number,
	): Promise<void> {
		if (!isMoveShortcut(event)) return
		event.preventDefault()
		if (store.busy || store.multipleSelected) return
		const button = event.currentTarget as HTMLElement,
			down = event.key === "ArrowDown",
			index = store.accounts.findIndex((account) => account.id === accountId),
			target = store.accounts[index + (down ? 1 : -1)]
		if (!target) return
		const moving = store.moveAccount(accountId, target.id, down)
		await tick()
		button.focus()
		await moving
		const position =
			store.accounts.findIndex((account) => account.id === accountId) + 1
		if (position > 0) {
			moveAnnouncement = `Moved to position ${position} of ${store.accountTotal}`
		}
	}

	const tabStopAccountId = $derived(
		(
			store.accounts.find((account) =>
				store.selectedAccountIds.includes(account.id),
			) ?? store.accounts[0]
		)?.id,
	)

	notifyErrors("Accounts not loaded", () => store.accountListError)
</script>

<div
	class={[
		"relative min-h-0 scrollbar-stable overflow-y-auto",
		store.isAccountSelectionShown && "pb-12",
	]}
	data-list
	aria-busy={store.loadingAccounts || store.loadingMore}
	data-load-more-root>
	{#each store.accounts as account (account.id)}
		{const moderated = $derived(account.state === SessionState.StateModerated)}
		{const attention = $derived(
			moderated ? "" : sessionAttentionLabel(account.state),
		)}
		{const hasStandingWarning = $derived(
			!moderated && !attention && isStandingBelowAllGood(account.standing),
		)}
		{const detail = $derived(
			moderated || attention || hasStandingWarning
				? ""
				: onlineStatusDetail(account.onlineStatus),
		)}
		{const tall = $derived(
			moderated || !!attention || hasStandingWarning || !!detail,
		)}
		<div
			class={[
				"group/row list-row relative flex w-full items-center gap-2 border-b border-line-subtle text-left",
				tall ? "h-16" : "h-12",
				draggedAccountId === account.id && "opacity-45",
				dropTarget?.accountId === account.id &&
					(dropTarget.after ? "shadow-drop-after" : "shadow-drop-before"),
			]}
			data-selected={store.selectedAccountIds.includes(account.id) || undefined}
			data-account-row
			role="group"
			aria-label={`@${account.username}`}
			oncontextmenu={(event) => openContextMenu(event, account.id)}
			ondragover={(event) => updateDropTarget(event, account.id)}
			ondrop={(event) => dropAccount(event, account.id)}>
			{#if store.isAccountSelectionShown}
				<span class={["checkbox ml-2", tall && "mt-4 self-start"]}>
					<input
						type="checkbox"
						aria-label={`Select @${account.username}`}
						checked={store.selectedAccountIds.includes(account.id)}
						onkeydown={(event) => handleContextKey(event, account.id)}
						onchange={(event) => {
							selectAccount(account.id, true)
							// The last selected account stays selected, so its
							// box shows the selection again.
							event.currentTarget.checked =
								store.selectedAccountIds.includes(account.id)
							if (!store.isAccountSelectionShown) {
								event.currentTarget
									.closest("[data-account-row]")
									?.querySelector<HTMLButtonElement>("button")
									?.focus()
							}
						}} />
					<CheckboxMark />
				</span>
			{:else}
				<span
					class={[
						"grid h-7 w-5 shrink-0 cursor-grab place-items-center pl-2 text-fg-faint active:cursor-grabbing",
						tall && "mt-2.5 self-start",
					]}
					draggable={!store.busy && store.accounts.length > 1}
					aria-hidden="true"
					ondragstart={(event) => startDrag(event, account.id)}
					ondragend={finishDrag}>
					<Icon svg={dotsSixVerticalIcon} size={14} aria-hidden="true" />
				</span>
			{/if}
			<button
				class="flex h-full min-w-0 flex-1 flex-col justify-center pr-2 text-left"
				data-account-select
				data-list-item
				tabindex={account.id === tabStopAccountId ? 0 : -1}
				type="button"
				aria-pressed={store.selectedAccountIds.includes(account.id)}
				aria-haspopup="menu"
				aria-keyshortcuts="Control+Shift+ArrowUp Control+Shift+ArrowDown"
				aria-label={`${account.displayName} (@${account.username}), ${moderated ? moderationLabel(account.moderation) : onlineStatusLabel(account.onlineStatus)}${attention ? `, ${attention}` : ""}${hasStandingWarning ? `, standing ${standingLabel(account.standing)}` : ""}${account.favorite ? ", favorite" : ""}${account.voiceSuspension ? ", voice chat suspended" : ""}`}
				onclick={(event) =>
					selectAccount(
						account.id,
						event.ctrlKey || event.metaKey || store.isSelectingAccounts,
					)}
				onkeydown={(event) => {
					handleContextKey(event, account.id)
					void moveWithKeyboard(event, account.id)
					moveListFocus(event)
					if (
						(event.key === " " || event.key === "Enter") &&
						(event.ctrlKey || event.metaKey)
					) {
						event.preventDefault()
						selectAccount(account.id, true)
					}
				}}
				ondragstart={(event) => event.preventDefault()}>
				<span
					class={[
						"flex w-full min-w-0 gap-2",
						tall ? "items-start" : "items-center",
					]}>
					<AccountAvatar
						{account}
						className="size-9 text-xs"
						showOnlineStatus={!moderated} />
					<span class="block min-w-0 flex-1">
						<strong
							class="mb-0.5 flex min-w-0 items-center gap-1 text-sm font-semibold text-fg">
							<span class="truncate">{account.displayName}</span>
							{#if account.favorite}<Icon
									svg={starFillIcon}
									class="shrink-0 animate-pop text-accent-strong"
									size={12}
									aria-hidden="true" />{/if}
							{#if account.voiceSuspension}<VoiceSuspensionIcon
									voiceSuspension={account.voiceSuspension}
									onVerify={() =>
										store.verifyVoiceSuspension(account.id)} />{/if}
						</strong>
						<small
							class="block truncate text-2xs text-fg-faint group-hover/row:text-fg-muted group-data-selected/row:text-fg-muted"
							>@{account.username}</small>
						{#if moderated}<ModerationLine
								moderation={account.moderation} />{:else if attention}<small
								class="flex w-full min-w-0 items-center gap-1 text-2xs font-medium text-warning"
								><Icon
									svg={warningCircleIcon}
									class="shrink-0 animate-pop"
									size={12}
									aria-hidden="true" /><span class="truncate"
									>{attention}</span
								></small
							>{:else if hasStandingWarning}<StandingLine
								level={account.standing} />{:else if detail}<OnlineStatusLine
								onlineStatus={account.onlineStatus} />{/if}
					</span>
				</span>
			</button>
		</div>
	{:else}
		{#if store.loadingAccounts}
			<SkeletonList label="Loading accounts…" rowCount={6}>
				{#snippet row(index)}<SkeletonMediaRow {index} />{/snippet}
			</SkeletonList>
		{:else}
			<div
				class="flex h-24 flex-col items-center justify-center gap-0.5 text-xs text-fg-faint">
				{#if !store.vault.unlocked}
					<span>Unlock the vault to see accounts.</span>
				{:else if !store.accountListError && (store.query || store.selectedTagIds.length > 0)}
					<strong class="font-medium text-fg-muted"
						>No matching accounts</strong>
				{/if}
			</div>
		{/if}
	{/each}
	{#if store.nextCursor}
		<LoadMore
			pageKey={store.accounts.length}
			label="Load more accounts"
			loadingLabel="Loading more accounts…"
			isLoadingMore={store.loadingMore}
			hasFailed={!!store.error}
			isDisabled={store.loadingAccounts}
			onLoadMore={() => void store.loadMore()} />
	{/if}
	<span class="sr-only" aria-live="polite">{moveAnnouncement}</span>
</div>

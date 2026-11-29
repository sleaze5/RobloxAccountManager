<script lang="ts">
	import { tick } from "svelte"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import CandidateList from "../accounts/CandidateList.svelte"
	import type { CandidateListItem } from "../accounts/candidate-model"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import type { ImportPreview, ImportPreviewItem } from "../backend/bridge"
	import { replayValidationNudge } from "../shared/transitions"
	import Dialog from "../shared/Dialog.svelte"

	let { store, onClose }: { store: AccountStore; onClose: () => void } = $props(),
		cookieInput = $state(""),
		preview = $state<ImportPreview | null>(null),
		selectedIndexes = $state<number[]>([]),
		operation = $state<"check" | "save" | null>(null),
		card = $state<HTMLDivElement>(),
		cookieField = $state<HTMLTextAreaElement>(),
		saveAccountsButton = $state<HTMLButtonElement>(),
		selectedCount = $derived(selectedIndexes.length),
		selectedUpdateCount = $derived(
			selectedIndexes.filter((index) =>
				preview?.items?.some(
					(previewItem) =>
						previewItem.index === index && previewItem.updatesExisting,
				),
			).length,
		),
		selectedCreateCount = $derived(selectedCount - selectedUpdateCount),
		allReadySelected = $derived(
			preview !== null &&
				preview.readyCount > 0 &&
				selectedCount === preview.readyCount,
		)
	const candidateItems = $derived<CandidateListItem[]>(
		(preview?.items ?? []).map((previewItem) => ({
			avatarUrl: previewItem.avatarUrl,
			displayName: accountName(previewItem),
			duplicateText: previewItem.sameAccountAsIndex
				? `Same account as cookie #${previewItem.sameAccountAsIndex}`
				: undefined,
			error: previewItem.authenticated ? undefined : previewItem.errorMessage,
			id: String(previewItem.index),
			indexLabel: `${previewItem.index}.`,
			robloxUserId: previewItem.robloxUserId,
			selectable: previewItem.ready,
			selectionLabel: selectionLabel(previewItem),
			status: previewItem.updatesExisting
				? groupIsSelected(previewItem)
					? "Update cookie"
					: "Already added"
				: undefined,
			username: previewItem.username,
			moderation: previewItem.moderation,
		})),
	)

	function close(): void {
		if (store.busy) {
			return
		}

		discardPreview()
		store.clearError()
		cookieInput = ""
		onClose()
	}

	function discardPreview(): void {
		const batchId = preview?.batchId
		preview = null
		selectedIndexes = []
		if (batchId) {
			void store.discardValidatedCookies(batchId)
		}
	}

	function updateInput(value: string): void {
		if (value === cookieInput) {
			return
		}
		discardPreview()
		store.clearError()
		cookieInput = value
	}

	async function checkCookie(): Promise<void> {
		if (store.busy) {
			return
		}

		const oldBatchId = preview?.batchId
		preview = null
		operation = "check"
		try {
			if (oldBatchId) {
				await store.discardValidatedCookies(oldBatchId)
			}
			preview = await store.validateCookies(cookieInput)
			selectedIndexes = defaultSelectedIndexes(preview)
			if (!preview) {
				replayValidationNudge(card)
			}
		} finally {
			operation = null
		}
		// The checked controls were disabled, so the focus moves on to the next
		// step: saving the accounts, or else fixing the cookies.
		await tick()
		;(saveAccountsButton && !saveAccountsButton.disabled
			? saveAccountsButton
			: cookieField
		)?.focus()
	}

	async function addValidated(): Promise<void> {
		if (!preview?.batchId || selectedCount < 1) {
			return
		}

		operation = "save"
		try {
			if (
				await store.saveValidatedCookies(preview.batchId, [...selectedIndexes])
			) {
				preview = null
				selectedIndexes = []
				cookieInput = ""
				onClose()
				return
			}
			preview = null
			selectedIndexes = []
		} finally {
			operation = null
		}
	}

	function accountName(item: ImportPreviewItem): string {
		return item.displayName?.trim() || item.username || "Unknown account"
	}

	function selectionGroup(item: ImportPreviewItem): number {
		return item.sameAccountAsIndex || item.index
	}

	function defaultSelectedIndexes(importPreview: ImportPreview | null): number[] {
		const groups = new Set<number>(),
			indexes: number[] = []
		for (const item of importPreview?.items ?? []) {
			if (!item.ready) {
				continue
			}
			const group = selectionGroup(item)
			if (groups.has(group)) {
				continue
			}
			groups.add(group)
			indexes.push(item.index)
		}
		return indexes
	}

	function groupIsSelected(item: ImportPreviewItem): boolean {
		const group = selectionGroup(item)
		return selectedIndexes.some((index) => {
			const selectedItem = preview?.items?.find(
				(candidate) => candidate.index === index,
			)
			return selectedItem !== undefined && selectionGroup(selectedItem) === group
		})
	}

	function selectionLabel(item: ImportPreviewItem): string {
		if (!item.ready) {
			return `Cookie ${item.index} cannot be selected`
		}
		if (item.sameAccountAsIndex) {
			return `Use cookie ${item.index} instead of cookie ${item.sameAccountAsIndex}`
		}
		if (item.updatesExisting) {
			return `Update @${item.username} with cookie ${item.index}`
		}
		return `Add account from cookie ${item.index}`
	}

	function saveActionLabel(): string {
		if (operation === "save") {
			return "Saving…"
		}
		if (selectedUpdateCount > 0 && selectedCreateCount > 0) {
			return `Apply ${selectedCount} changes`
		}
		if (selectedUpdateCount === 1) {
			return "Update cookie"
		}
		if (selectedUpdateCount > 1) {
			return `Update ${selectedUpdateCount} cookies`
		}
		return `Add ${selectedCount} ${selectedCount === 1 ? "account" : "accounts"}`
	}

	function toggleAccount(index: number, selected: boolean): void {
		const item = preview?.items?.find(
			(candidate) => candidate.index === index && candidate.ready,
		)
		if (!item || !preview) {
			return
		}
		if (!selected) {
			selectedIndexes = selectedIndexes.filter(
				(selectedIndex) => selectedIndex !== index,
			)
			return
		}

		const group = selectionGroup(item),
			items = preview.items ?? []
		selectedIndexes = [
			...selectedIndexes.filter((selectedIndex) => {
				const selectedItem = items.find(
					(candidate) => candidate.index === selectedIndex,
				)
				return (
					selectedItem === undefined || selectionGroup(selectedItem) !== group
				)
			}),
			index,
		].sort((left, right) => left - right)
	}

	function toggleAllAccounts(): void {
		if (!preview) {
			return
		}
		selectedIndexes = allReadySelected ? [] : defaultSelectedIndexes(preview)
	}

	notifyErrors(
		() => store.errorTitle,
		() => store.error,
	)
</script>

<Dialog class="max-w-xl" aria-labelledby="add-account-title" bind:card>
	<form
		novalidate
		onsubmit={(event) => {
			event.preventDefault()
			void checkCookie()
		}}>
		<div class="dialog-heading">
			<div>
				<h2 id="add-account-title">Paste cookies</h2>
				<p>
					Paste one .ROBLOSECURITY cookie per line, as a raw value, a cookie
					pair, or a Cookie header.
				</p>
			</div>
			<button
				type="button"
				aria-label="Close dialog"
				disabled={store.busy}
				onclick={close}>
				<Icon svg={xIcon} size={14} aria-hidden="true" />
			</button>
		</div>
		<label class="dialog-field">
			<span>.ROBLOSECURITY cookies</span>
			<textarea
				value={cookieInput}
				autocomplete="off"
				spellcheck="false"
				placeholder="Paste one cookie per line"
				disabled={store.busy}
				required
				bind:this={cookieField}
				oninput={(event) => updateInput(event.currentTarget.value)}></textarea>
		</label>
		{#if preview}
			<CandidateList
				items={candidateItems}
				selected={selectedIndexes.map(String)}
				selectionTotal={preview.readyCount}
				disabled={store.busy}
				onToggle={(id, selected) => toggleAccount(Number(id), selected)}
				onToggleAll={toggleAllAccounts} />
		{/if}
		<div class="dialog-actions">
			<button class="button" type="button" disabled={store.busy} onclick={close}
				>Cancel</button>
			{#if preview?.batchId && preview.readyCount > 0}
				<button class="button" type="submit" disabled={store.busy}>
					{operation === "check" ? "Checking…" : "Check"}
				</button>
				<button
					class="button-primary"
					type="button"
					disabled={store.busy || selectedCount === 0}
					bind:this={saveAccountsButton}
					onclick={() => void addValidated()}>
					{saveActionLabel()}
				</button>
			{:else}
				<button
					class="button-primary"
					type="submit"
					disabled={store.busy || !cookieInput.trim()}>
					{operation === "check" ? "Checking…" : "Check"}
				</button>
			{/if}
		</div>
	</form>
</Dialog>

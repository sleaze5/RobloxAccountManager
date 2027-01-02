<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import Dialog from "../shared/Dialog.svelte"
	import ProfileSummary from "../shared/ProfileSummary.svelte"
	import type { Account } from "../accounts/account-model"
	import {
		bulkRemovalCopy,
		isBulkRemovalList,
		personName,
	} from "../social/social-store.svelte"
	import type { SocialStore } from "../social/social-store.svelte"

	let {
		store,
		account,
		onClose,
	}: { store: SocialStore; account: Account; onClose: () => void } = $props()

	const copy = $derived(
			isBulkRemovalList(store.list) ? bulkRemovalCopy[store.list] : null,
		),
		people = $derived(store.selectedPeople),
		count = $derived(store.selection.selectedCount),
		previewLimit = 5

	function close(): void {
		if (store.removingSelected) return
		store.removeSelectedError = ""
		onClose()
	}

	async function remove(): Promise<void> {
		if (await store.removeSelected()) onClose()
	}

	notifyErrors("Connections not removed", () => store.removeSelectedError)
</script>

{#if copy}
	<Dialog
		class="max-w-sm text-left"
		role="alertdialog"
		aria-labelledby="remove-connections-title"
		aria-describedby="remove-connections-description">
		<div class="dialog-heading mb-2">
			<div>
				<h2 id="remove-connections-title">
					{copy.action}
					{count}
					{count === 1 ? copy.singularNoun : copy.pluralNoun}?
				</h2>
				<p id="remove-connections-description">
					@{account.username} will {copy.action.toLowerCase()} the {copy.pluralNoun}
					below.
					{copy.consequence}
				</p>
			</div>
			<button
				type="button"
				aria-label="Close dialog"
				disabled={store.removingSelected}
				onclick={close}>
				<Icon svg={xIcon} size={14} aria-hidden="true" />
			</button>
		</div>
		<ul class="mt-3 flex flex-col border-y border-line-subtle">
			{#each people.slice(0, previewLimit) as person (person.userId)}
				<li class="flex py-1.5 not-first:border-t not-first:border-line-subtle">
					<ProfileSummary
						kind="User"
						imageUrl={person.imageUrl}
						title={personName(person)}
						subtitle={person.username
							? `@${person.username}`
							: `ID ${person.userId}`}
						hasVerifiedBadge={person.hasVerifiedBadge}
						isCompact />
				</li>
			{/each}
			{#if count > previewLimit}
				<li
					class="flex h-9 items-center border-t border-line-subtle text-xs text-fg-muted">
					and {count - previewLimit} more
				</li>
			{/if}
		</ul>
		<div class="dialog-actions">
			<button
				class="button"
				type="button"
				disabled={store.removingSelected}
				onclick={close}>Cancel</button>
			<button
				class="button-danger"
				type="button"
				aria-busy={store.removingSelected}
				disabled={store.removingSelected || count === 0}
				onclick={() => void remove()}>
				{store.removingSelected ? copy.progress : `${copy.action} ${count}`}
			</button>
		</div>
	</Dialog>
{/if}

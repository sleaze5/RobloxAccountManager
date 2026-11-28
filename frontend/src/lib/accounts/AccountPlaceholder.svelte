<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import dotsThreeIcon from "@phosphor-icons/core/regular/dots-three.svg?raw"
	import magnifyingGlassIcon from "@phosphor-icons/core/regular/magnifying-glass.svg?raw"
	import plusIcon from "@phosphor-icons/core/regular/plus.svg?raw"
	import userPlusIcon from "@phosphor-icons/core/regular/user-plus.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import warningIcon from "@phosphor-icons/core/regular/warning.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import type { WorkspaceState } from "../layout/workspace-state.svelte"
	import type { AccountStore } from "./account-store.svelte"
	import AddAccountMenu from "./AddAccountMenu.svelte"

	let {
		store,
		workspace,
		onAddAccount,
		onBrowser,
		onImportFile,
	}: {
		store: AccountStore
		workspace: WorkspaceState
		onAddAccount: () => void
		onBrowser: () => void
		onImportFile: () => void
	} = $props()
	const menuOpen = $derived(workspace.activeAccountMenu === "empty-add-account")
	let trigger = $state<HTMLButtonElement>()

	function pasteCookie(): void {
		workspace.closeAccountMenus()
		onAddAccount()
	}

	function openBrowser(): void {
		workspace.closeAccountMenus()
		onBrowser()
	}

	function importFile(): void {
		workspace.closeAccountMenus()
		onImportFile()
	}
	const noAccounts = $derived(
		store.accounts.length === 0 &&
			!store.query &&
			store.selectedTagIds.length === 0,
	)
	const noMatches = $derived(!noAccounts && store.accounts.length === 0)

	function clearFilters(): void {
		store.setQuery("")
		store.clearSelectedTags()
		document.querySelector<HTMLInputElement>("[data-account-search]")?.focus()
	}

	notifyErrors("Accounts not loaded", () => store.accountListError)
</script>

{#if store.multipleSelected}
	<div class="empty-state min-h-full animate-enter">
		<Icon svg={usersThreeIcon} size={28} aria-hidden="true" />
		<h2>{store.selectedAccountIds.length} accounts selected</h2>
		<p>Launch starts every selected account.</p>
		<div class="flex gap-2">
			<button
				class="button"
				type="button"
				aria-haspopup="menu"
				aria-expanded={workspace.accountContextMenu !== null}
				onclick={(event) =>
					workspace.openAccountContextMenu(
						event,
						store.selectedAccountIds[0],
						false,
					)}>
				<Icon svg={dotsThreeIcon} size={16} aria-hidden="true" />More actions
			</button>
			<button
				class="button"
				type="button"
				onclick={() => {
					store.reduceSelectionToTopAccount()
					workspace.closeAccountMenus()
					document
						.querySelector<HTMLButtonElement>("[data-account-select]")
						?.focus()
				}}>
				Clear selection
			</button>
		</div>
	</div>
{:else if store.vault.unlocked && !store.loadingAccounts}
	<div class="empty-state min-h-full animate-enter">
		{#if store.accountListError && store.accounts.length === 0}
			<Icon svg={warningIcon} size={28} aria-hidden="true" />
			<h2>Accounts unavailable</h2>
			<button
				class="button"
				type="button"
				onclick={() => void store.refreshAccounts()}>Try again</button>
		{:else if noAccounts}
			<Icon svg={userPlusIcon} size={28} aria-hidden="true" />
			<h2>No accounts yet</h2>
			<p>Sign in with a browser, paste a cookie, or import an export file.</p>
			<div class="relative" data-account-menu>
				<button
					bind:this={trigger}
					class="button-primary"
					type="button"
					aria-haspopup="menu"
					aria-expanded={menuOpen}
					disabled={store.busy}
					onclick={() => workspace.toggleAccountMenu("empty-add-account")}>
					<Icon svg={plusIcon} size={16} aria-hidden="true" />Add account
				</button>
				{#if menuOpen}
					<AddAccountMenu
						disabled={store.busy}
						anchor={trigger}
						onPasteCookie={pasteCookie}
						onBrowser={openBrowser}
						onImportFile={importFile} />
				{/if}
			</div>
		{:else if noMatches}
			<Icon svg={magnifyingGlassIcon} size={28} aria-hidden="true" />
			<h2>No matching accounts</h2>
			<p>Change the search or tag filter to find an account.</p>
			<button class="button" type="button" onclick={clearFilters}>
				Clear search and filters
			</button>
		{/if}
	</div>
{/if}

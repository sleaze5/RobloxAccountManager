<script lang="ts">
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { accountPageLabels } from "../accounts/account-pages"
	import StatusTrail from "./StatusTrail.svelte"
	import { getWorkspace } from "./workspace-state.svelte"

	let { store }: { store: AccountStore } = $props()

	const workspace = getWorkspace(),
		selectedPosition = $derived(
			store.accounts.findIndex(
				(account) => account.id === store.selectedAccount.id,
			) + 1,
		)
</script>

<footer class="status-strip">
	{#if !store.multipleSelected && selectedPosition > 0}
		<span class="shrink-0" aria-live="polite">Account #{selectedPosition}</span>
		<StatusTrail
			parts={workspace.accountPage === "profile"
				? []
				: [accountPageLabels[workspace.accountPage]]} />
	{/if}
</footer>

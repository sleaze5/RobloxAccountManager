<script lang="ts">
	import { onMount } from "svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import type { AccountStore } from "./account-store.svelte"
	import AccountStandingPanel from "./AccountStandingPanel.svelte"
	import { AccountStandingState } from "./account-standing-state.svelte"

	// ModeratedAccountStanding shows the standing and violations of a moderated
	// account on its profile, because its account settings are unavailable.
	// Roblox lets a banned account read them and appeal.
	let {
		store,
		notifications,
	}: { store: AccountStore; notifications: NotificationCenter } = $props()

	let standingState = $state<AccountStandingState | null>(null)

	onMount(() => {
		const standing = new AccountStandingState(store.selectedAccount.id, store)
		standingState = standing
		if (!standing.standing || !standing.isFresh) void standing.refresh()
		return () => standing.dispose()
	})
</script>

<section class="flex flex-col gap-4" aria-labelledby="moderated-standing-title">
	<h3 id="moderated-standing-title" class="sr-only">Account standing</h3>
	{#if standingState}
		<AccountStandingPanel
			standing={standingState}
			account={store.selectedAccount}
			{notifications} />
	{/if}
</section>

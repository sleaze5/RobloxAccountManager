<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import copyIcon from "@phosphor-icons/core/regular/copy.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import { copyValue } from "../shared/clipboard"
	import { tick } from "svelte"
	import Dialog from "../shared/Dialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import NearestServerRoute from "../layout/NearestServerRoute.svelte"
	import type { NearestServerSearch } from "../layout/nearest-server-search.svelte"

	const notifications = getNotificationCenter()

	let {
		search,
		onUseServer,
		onClose,
	}: {
		search: NearestServerSearch
		onUseServer: (serverId: string) => void
		onClose: () => void
	} = $props()

	let useServerButton = $state<HTMLButtonElement>()

	const activeRegion = $derived(
			search.regionChecks[search.activeRegionIndex]?.nearbyRegion.region,
		),
		announcement = $derived(
			search.phase === "checking" && activeRegion
				? `Checking servers in ${activeRegion.name}`
				: "",
		)

	function useServer(): void {
		if (search.phase !== "found") return
		onUseServer(search.foundServerId)
	}

	$effect(() => {
		if (search.phase !== "found") return
		void tick().then(() => useServerButton?.focus())
	})

	notifyErrors("Server not found", () =>
		search.phase === "failed"
			? search.error
			: search.phase !== "exhausted"
				? ""
				: search.regionChecks.length === 0
					? "RoValra has no servers of this place now. Try again later."
					: `No open server in ${search.regionChecks.length} ${search.regionChecks.length === 1 ? "region" : "regions"}. Try again later.`,
	)
</script>

<Dialog
	class="max-w-md"
	tabindex={-1}
	aria-labelledby="nearest-server-title"
	onkeydown={(event) => {
		if (event.key === "Escape") {
			event.preventDefault()
			event.stopPropagation()
			onClose()
		}
	}}>
	<div class="dialog-heading">
		<div>
			<h2 id="nearest-server-title">Find nearest server</h2>
		</div>
		<button type="button" aria-label="Cancel server search" onclick={onClose}>
			<Icon svg={xIcon} size={14} aria-hidden="true" />
		</button>
	</div>

	<NearestServerRoute {search} />

	<span class="sr-only" role="status">{announcement}</span>

	<div class="dialog-actions items-center">
		<p class="mr-auto flex items-center gap-1 text-xs text-fg-muted">
			Powered by
			<button
				class="inline-flex items-center gap-1 rounded-sm font-medium text-fg underline-offset-2 hover:underline"
				type="button"
				aria-label="Powered by RoValra, copy RoValra website link"
				data-tooltip="Copy RoValra website link"
				onclick={() =>
					void copyValue(
						notifications,
						"https://www.rovalra.com/",
						"RoValra website link",
					)}
				>RoValra<Icon svg={copyIcon} size={12} aria-hidden="true" /></button>
		</p>
		{#if search.phase === "exhausted"}
			<button class="button" type="button" onclick={onClose}>Close</button>
			<button
				class="button-primary"
				type="button"
				onclick={() => void search.start()}>Search again</button>
		{:else if search.phase === "failed"}
			<button class="button" type="button" onclick={onClose}>Cancel</button>
			<button
				class="button-primary"
				type="button"
				onclick={() => void search.retry()}>Try again</button>
		{:else if search.phase === "found"}
			<button
				class="button"
				type="button"
				onclick={() => void search.skipFoundServer()}>Skip server</button>
			<button
				bind:this={useServerButton}
				class="button-primary"
				type="button"
				onclick={useServer}>Use server</button>
		{:else}
			<button class="button" type="button" onclick={onClose}>Cancel</button>
			<button class="button-primary" type="button" disabled>Searching…</button>
		{/if}
	</div>
</Dialog>

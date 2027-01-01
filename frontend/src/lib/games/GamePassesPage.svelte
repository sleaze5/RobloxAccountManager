<script lang="ts">
	import ProfilePageHeader from "../shared/ProfilePageHeader.svelte"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import checkCircleFillIcon from "@phosphor-icons/core/fill/check-circle-fill.svg?raw"
	import clockIcon from "@phosphor-icons/core/regular/clock.svg?raw"
	import funnelIcon from "@phosphor-icons/core/regular/funnel.svg?raw"
	import prohibitIcon from "@phosphor-icons/core/regular/prohibit.svg?raw"
	import ticketIcon from "@phosphor-icons/core/regular/ticket.svg?raw"
	import userPlusIcon from "@phosphor-icons/core/regular/user-plus.svg?raw"
	import warningIcon from "@phosphor-icons/core/regular/warning.svg?raw"
	import { tick, untrack } from "svelte"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import type { GamePass } from "../backend/bridge"
	import { formatRobux, salePriceLabel } from "../inventory/inventory-prices"
	import sealPercentIcon from "@phosphor-icons/core/regular/seal-percent.svg?raw"
	import { itemGridClass } from "../inventory/item-grid"
	import Icon from "../shared/Icon.svelte"
	import ItemTile from "../shared/ItemTile.svelte"
	import type { ItemTileBadge } from "../shared/ItemTile.svelte"
	import RefreshIcon from "../shared/RefreshIcon.svelte"
	import SkeletonTile from "../shared/SkeletonTile.svelte"
	import DeveloperProductList from "./DeveloperProductList.svelte"
	import GamePassDialog from "./GamePassDialog.svelte"
	import type { GamesStore, StoreView } from "./games-store.svelte"

	let {
		store,
		accounts,
	}: {
		store: GamesStore
		accounts: AccountStore
	} = $props()

	type GamePassFilter = "all" | "owned" | "unowned"

	const place = untrack(() => store.selected!),
		universeGamePasses = untrack(() =>
			store.gamePassesFor(place.universeId, accounts),
		),
		universeDeveloperProducts = untrack(() =>
			store.developerProductsFor(place.universeId),
		),
		filterID = $props.id(),
		views: { id: StoreView; label: string; tooltip: string }[] = [
			{
				id: "gamePasses",
				label: "Game passes",
				tooltip: "Passes that an account buys once and keeps",
			},
			{
				id: "developerProducts",
				label: "Developer products",
				tooltip: "Items that players buy inside the game",
			},
		],
		numbers = new Intl.NumberFormat(),
		skeletonTileIndexes = Array.from({ length: 12 }, (_, index) => index)
	let list = $state<HTMLUListElement | undefined>(undefined),
		filter = $state<GamePassFilter>("all"),
		shown = $state<GamePass | null>(null)
	const view = $derived(store.storeView),
		isRefreshing = $derived(
			view === "gamePasses"
				? universeGamePasses.loading
				: universeDeveloperProducts.loading,
		),
		account = $derived(accounts.selectedAccount),
		hasOwnership = $derived(universeGamePasses.hasOwnershipFor(account.id)),
		gamePasses = $derived(universeGamePasses.gamePasses ?? []),
		ownedCount = $derived(gamePasses.filter((gamePass) => gamePass.isOwned).length),
		shownGamePasses = $derived(
			!hasOwnership || filter === "all"
				? gamePasses
				: gamePasses.filter(
						(gamePass) => gamePass.isOwned === (filter === "owned"),
					),
		),
		filterOptions: { id: GamePassFilter; label: string }[] = [
			{ id: "all", label: "All" },
			{ id: "owned", label: "Owned" },
			{ id: "unowned", label: "Not owned" },
		]

	// Reads the ID alone, so it runs only on account change, before the first
	// load.
	const accountId = $derived(account.id)
	$effect(() => {
		const shownAccountId = accountId
		untrack(() => {
			shown = null
			filter = "all"
			universeGamePasses.showAccount(shownAccountId)
		})
	})

	$effect(() => {
		const shownView = view
		untrack(() => {
			if (shownView === "gamePasses") void universeGamePasses.load()
			else void universeDeveloperProducts.load()
		})
	})

	function refresh(): void {
		if (view === "gamePasses") void universeGamePasses.refresh()
		else void universeDeveloperProducts.refresh()
	}

	// Scroll the pass opened from Inventory into view once, when the list first
	// loads. The page remounts on each navigation from Inventory.
	let hasRevealedHighlight = false
	$effect(() => {
		const highlightedGamePassId = store.highlightedGamePassId
		if (
			hasRevealedHighlight ||
			!highlightedGamePassId ||
			!universeGamePasses.gamePasses
		) {
			return
		}
		hasRevealedHighlight = true
		untrack(async () => {
			filter = "all"
			await tick()
			list?.querySelector(
				`[data-game-pass="${highlightedGamePassId}"]`,
			)?.scrollIntoView({ block: "center" })
		})
	})

	// The marks of a pass's tile, in priority order.
	function gamePassBadges(gamePass: GamePass): ItemTileBadge[] {
		const badges: ItemTileBadge[] = []
		if (hasOwnership) {
			if (
				universeGamePasses.pendingPurchaseGamePassIds.has(gamePass.gamePassId)
			) {
				badges.push({
					label: "Still being delivered",
					icon: clockIcon,
					tone: "text-fg-muted",
				})
			} else if (gamePass.isOwned) {
				badges.push({
					label: "You own this",
					icon: checkCircleFillIcon,
					tone: "text-success",
				})
			}
		}
		if (gamePass.regularPriceInRobux !== null) {
			badges.push({
				label: `On sale. Regular price: ${formatRobux(gamePass.regularPriceInRobux, false)}`,
				icon: sealPercentIcon,
				tone: "text-fg",
			})
		}
		if (gamePass.isModerated) {
			badges.push({
				label: "Deleted by Roblox",
				icon: prohibitIcon,
				tone: "text-warning",
			})
		}
		return badges
	}

	// A refresh can drop the pass, so focus falls back to the heading.
	async function closeGamePass(gamePassId: number): Promise<void> {
		shown = null
		await tick()
		const tile = list?.querySelector<HTMLButtonElement>(
			`[data-game-pass="${gamePassId}"] button`,
		)
		if (tile) tile.focus()
		else
			document.getElementById("game-passes-title")?.focus({ preventScroll: true })
	}

	notifyErrors("Game passes not loaded", () => universeGamePasses.error)
</script>

{#snippet viewChoice()}
	<div class="segmented" role="radiogroup" aria-label="Store list">
		{#each views as option (option.id)}
			<label data-tooltip={option.tooltip} data-tooltip-side="bottom-end">
				<input
					type="radio"
					name={`${filterID}-view`}
					value={option.id}
					checked={view === option.id}
					onchange={() => (store.storeView = option.id)} />
				<span>{option.label}</span>
			</label>
		{/each}
	</div>
{/snippet}

<section class="settings-page min-w-0" aria-labelledby="game-passes-title">
	<ProfilePageHeader
		titleId="game-passes-title"
		title={view === "gamePasses" ? "Game passes" : "Developer products"}
		subtitle={store.displayName(place)}>
		<button
			class="button-ghost"
			type="button"
			aria-label={isRefreshing
				? view === "gamePasses"
					? "Refreshing game passes…"
					: "Refreshing developer products…"
				: view === "gamePasses"
					? "Refresh game passes"
					: "Refresh developer products"}
			data-tooltip={view === "gamePasses"
				? "Refresh game passes"
				: "Refresh developer products"}
			data-tooltip-side="bottom-end"
			aria-busy={isRefreshing}
			disabled={isRefreshing}
			onclick={refresh}>
			<RefreshIcon {isRefreshing} />
		</button>
	</ProfilePageHeader>

	{#if view === "developerProducts"}
		<DeveloperProductList
			{universeDeveloperProducts}
			{viewChoice}
			placeId={place.placeId}
			gameName={store.displayName(place)} />
	{:else}
		<div class="list-toolbar" role="group" aria-label="Game pass filters">
			{@render viewChoice()}
			{#if account.id !== 0}
				<div class="segmented" role="radiogroup" aria-label="Show game passes">
					{#each filterOptions as option (option.id)}
						<label>
							<input
								type="radio"
								name={`${filterID}-filter`}
								value={option.id}
								checked={filter === option.id}
								disabled={!hasOwnership}
								onchange={() => (filter = option.id)} />
							<span>{option.label}</span>
						</label>
					{/each}
				</div>
			{/if}
			{#if account.id !== 0 && hasOwnership && gamePasses.length > 0}
				<p class="ml-auto count-line" role="status">
					<strong>{numbers.format(ownedCount)}</strong>
					of {numbers.format(gamePasses.length)} owned
				</p>
			{/if}
		</div>
	{/if}

	{#if view === "gamePasses"}
		<div class="@container min-h-0 flex-1 scrollbar-stable overflow-auto">
			{#if universeGamePasses.error && !universeGamePasses.gamePasses}
				<div class="empty-state h-full">
					<Icon svg={warningIcon} size={28} aria-hidden="true" />
					<h2>Game passes unavailable</h2>
					<button
						class="button"
						type="button"
						onclick={() => void universeGamePasses.refresh()}
						>Try again</button>
				</div>
			{:else if !universeGamePasses.gamePasses}
				<div class="p-3" role="status" aria-busy="true">
					<span class="sr-only">Loading game passes…</span>
					<ul class={itemGridClass} aria-hidden="true">
						{#each skeletonTileIndexes as index (index)}
							<SkeletonTile />
						{/each}
					</ul>
				</div>
			{:else if gamePasses.length === 0}
				<div class="empty-state h-full" role="status">
					<Icon svg={ticketIcon} size={28} aria-hidden="true" />
					<h2>No game passes</h2>
				</div>
			{:else if shownGamePasses.length === 0}
				<div class="empty-state h-full" role="status">
					<Icon svg={funnelIcon} size={28} aria-hidden="true" />
					<h2>
						{filter === "owned"
							? "No owned game passes"
							: "All game passes owned"}
					</h2>
					<button
						class="button"
						type="button"
						onclick={() => (filter = "all")}>Show all</button>
				</div>
			{:else}
				{#if account.id === 0}
					<p
						class="flex items-center gap-2 border-b border-line-subtle px-3 py-2 text-xs text-fg-muted">
						<Icon svg={userPlusIcon} size={14} aria-hidden="true" />
						Add an account to buy game passes.
					</p>
				{/if}
				<ul
					class={[itemGridClass, "p-3"]}
					aria-label="Game passes"
					aria-busy={universeGamePasses.loading}
					bind:this={list}>
					{#each shownGamePasses as gamePass (gamePass.gamePassId)}
						<li class="min-w-0" data-game-pass={gamePass.gamePassId}>
							<ItemTile
								name={gamePass.name || "Unnamed game pass"}
								imageUrl={gamePass.iconUrl}
								fallbackIcon={ticketIcon}
								badges={gamePassBadges(gamePass)}
								priceLabel={salePriceLabel(gamePass, true)}
								isPriceMuted={!gamePass.isForSale}
								isSelected={store.highlightedGamePassId ===
									gamePass.gamePassId}
								actionLabel="Show details"
								onOpen={() => (shown = gamePass)} />
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
</section>

{#if shown}
	{const gamePassId = $derived(shown.gamePassId)}
	<GamePassDialog
		{universeGamePasses}
		gamePass={shown}
		gameName={store.displayName(place)}
		{account}
		onClose={() => void closeGamePass(gamePassId)} />
{/if}

<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import LoadMore from "../shared/LoadMore.svelte"
	import coinsIcon from "@phosphor-icons/core/regular/coins.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import SettingsRowsSkeleton from "../shared/SettingsRowsSkeleton.svelte"
	import Select from "../shared/Select.svelte"
	import Timestamp from "../shared/Timestamp.svelte"
	import { RobuxTransactionType } from "../backend/bridge"
	import type { RobuxTransaction } from "../backend/bridge"
	import type { RobuxHistoryState } from "./robux-history-state.svelte"

	let { history }: { history: RobuxHistoryState } = $props()

	const numbers = new Intl.NumberFormat("en-US"),
		typeOptions = [
			{ value: RobuxTransactionType.RobuxPurchases, label: "Purchases" },
			{ value: RobuxTransactionType.RobuxSales, label: "Sales" },
			{ value: RobuxTransactionType.RobuxBought, label: "Robux bought" },
			{
				value: RobuxTransactionType.RobuxPremiumStipends,
				label: "Premium stipends",
			},
			{ value: RobuxTransactionType.RobuxGroupPayouts, label: "Group payouts" },
		],
		// Roblox item types in transaction details.
		itemTypes: Record<string, string> = {
			GamePass: "Game pass",
			DeveloperProduct: "Developer product",
			PrivateServer: "Private server",
			Asset: "Item",
			Bundle: "Bundle",
		}

	function title(transaction: RobuxTransaction): string {
		return transaction.itemName || transaction.agentName || "Robux transaction"
	}

	function detail(transaction: RobuxTransaction): string {
		return [
			itemTypes[transaction.itemType] ?? "",
			transaction.placeName,
			transaction.itemName ? transaction.agentName : "",
		]
			.filter(Boolean)
			.join(" · ")
	}

	notifyErrors("Robux history not loaded", () => history.error)
</script>

<section class="settings-section" aria-labelledby="robux-history-title">
	<h3 class="flex items-center justify-between gap-2">
		<span id="robux-history-title">Transactions</span>
		<Select
			label="Transaction type"
			value={history.transactionType}
			options={typeOptions}
			className="w-40"
			disabled={history.loading}
			onChange={(transactionType) => history.selectType(transactionType)} />
	</h3>
	{#if !history.transactions}
		{#if history.loading}
			<SettingsRowsSkeleton label="Loading transactions…" hasIcon={false} />
		{/if}
	{:else if history.transactions.length === 0}
		<div class="empty-state">
			<Icon svg={coinsIcon} size={28} aria-hidden="true" />
			<h4>No transactions</h4>
			<p>Roblox has no transactions of this type for this account.</p>
		</div>
	{:else}
		<ul class="settings-rows" aria-label="Transactions" aria-busy={history.loading}>
			{#each history.transactions as transaction, index (`${transaction.id}-${index}`)}
				<li class="settings-row animate-enter justify-start gap-3">
					<div class="settings-row-copy">
						<strong class="flex min-w-0 items-center gap-1.5">
							<span class="truncate">{title(transaction)}</span>
							{#if transaction.isPending}<span class="shrink-0 server-tag"
									>Pending</span
								>{/if}
						</strong>
						{#if detail(transaction)}<span class="truncate"
								>{detail(transaction)}</span
							>{/if}
					</div>
					<span class="ml-auto flex shrink-0 flex-col items-end gap-0.5">
						<span class="font-mono text-xs text-fg tabular-nums"
							>{transaction.amount > 0 ? "+" : ""}{numbers.format(
								transaction.amount,
							)} R$</span>
						{#if transaction.createdAtMs}<span
								class="text-2xs text-fg-muted"
								><Timestamp value={transaction.createdAtMs} /></span
							>{/if}
					</span>
				</li>
			{/each}
		</ul>
		{#if history.nextCursor}
			<LoadMore
				pageKey={history.transactions?.length}
				label="Load more transactions"
				loadingLabel="Loading more transactions…"
				isLoadingMore={history.loadingMore}
				hasFailed={!!history.error}
				isDisabled={history.loading}
				onLoadMore={() => void history.loadMore()} />
		{/if}
	{/if}
</section>

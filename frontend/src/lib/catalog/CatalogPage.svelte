<script lang="ts">
	import { getRobloxPageOpener, openInBrowserAction } from "../shared/roblox-pages"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import arrowRightIcon from "@phosphor-icons/core/regular/arrow-right.svg?raw"
	import circleNotchIcon from "@phosphor-icons/core/regular/circle-notch.svg?raw"
	import diamondIcon from "@phosphor-icons/core/regular/diamond.svg?raw"
	import eyeIcon from "@phosphor-icons/core/regular/eye.svg?raw"
	import funnelIcon from "@phosphor-icons/core/regular/funnel.svg?raw"
	import magnifyingGlassIcon from "@phosphor-icons/core/regular/magnifying-glass.svg?raw"
	import storefrontIcon from "@phosphor-icons/core/regular/storefront.svg?raw"
	import tagIcon from "@phosphor-icons/core/regular/tag.svg?raw"
	import hourglassIcon from "@phosphor-icons/core/regular/hourglass.svg?raw"
	import userIcon from "@phosphor-icons/core/regular/user.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import { tick, untrack } from "svelte"
	import {
		CatalogCreatorType,
		CatalogSalesType,
		CatalogSortOrder,
		CatalogSortPeriod,
	} from "../backend/bridge"
	import type { CatalogCategory } from "../backend/bridge"
	import type { AccountStore } from "../accounts/account-store.svelte"
	import { formatRobux } from "../inventory/inventory-prices"
	import AccountSwitcher from "../layout/AccountSwitcher.svelte"
	import WorkbenchSidebar from "../layout/WorkbenchSidebar.svelte"
	import type { NotificationCenter } from "../notifications/notification-center.svelte"
	import Icon from "../shared/Icon.svelte"
	import MoreActionsMenu from "../shared/MoreActionsMenu.svelte"
	import RefreshIcon from "../shared/RefreshIcon.svelte"
	import Select from "../shared/Select.svelte"
	import {
		allCatalogItemsCategory,
		backgroundsCategory,
		catalogCategoryGroups,
		catalogCategoryOptionOf,
		catalogGroupOf,
	} from "./catalog-categories"
	import type { CatalogCategoryOption } from "./catalog-categories"
	import CatalogFiltersPanel from "./CatalogFiltersPanel.svelte"
	import CatalogResults from "./CatalogResults.svelte"
	import {
		countActiveCatalogFilters,
		defaultCatalogSearch,
	} from "./catalog-store.svelte"
	import type { CatalogStore } from "./catalog-store.svelte"

	let {
		store,
		accounts,
		notifications,
	}: {
		store: CatalogStore
		accounts: AccountStore
		notifications: NotificationCenter
	} = $props()

	const robloxPages = getRobloxPageOpener()
	const sortOrderOptions = [
			{ value: CatalogSortOrder.CatalogSortByRelevance, label: "Relevance" },
			{
				value: CatalogSortOrder.CatalogSortByMostFavorited,
				label: "Most favorited",
			},
			{ value: CatalogSortOrder.CatalogSortByBestselling, label: "Bestselling" },
			{
				value: CatalogSortOrder.CatalogSortByRecentlyPublished,
				label: "Recently published",
			},
			{
				value: CatalogSortOrder.CatalogSortByHighestPrice,
				label: "Highest price",
			},
			{ value: CatalogSortOrder.CatalogSortByLowestPrice, label: "Lowest price" },
		],
		sortPeriodOptions = [
			{ value: CatalogSortPeriod.CatalogPastDay, label: "Past day" },
			{ value: CatalogSortPeriod.CatalogPastWeek, label: "Past week" },
			{ value: CatalogSortPeriod.CatalogAllTime, label: "All time" },
		],
		exactNumbers = new Intl.NumberFormat("en-US")

	let searchInput = $state<HTMLInputElement | undefined>(undefined),
		resultsElement = $state<HTMLElement | undefined>(undefined),
		filtersButton = $state<HTMLButtonElement | undefined>(undefined),
		isFiltersPanelOpen = $state(false)

	const search = $derived(store.search),
		category = $derived(catalogCategoryOptionOf(search.category)),
		selectedGroup = $derived(catalogGroupOf(search.category)),
		activeFilterCount = $derived(countActiveCatalogFilters(search)),
		hasPeriod = $derived(
			search.sortOrder === CatalogSortOrder.CatalogSortByMostFavorited ||
				search.sortOrder === CatalogSortOrder.CatalogSortByBestselling,
		),
		moreActions = $derived<MenuAction[]>([
			openInBrowserAction(robloxPages, store.pageUrl),
			{
				label: "Marketplace link",
				icon: linkIcon,
				section: "Copy",
				accessibleLabel: "Copy marketplace link",
				onSelect: () =>
					void copyValue(notifications, store.pageUrl, "Marketplace link"),
			},
		]),
		isNarrowed = $derived(search.keyword !== "" || activeFilterCount > 0),
		itemCountLabel = $derived(
			`${exactNumbers.format(store.items.length)}${store.nextCursor ? "+" : ""} ${store.items.length === 1 && !store.nextCursor ? "item" : "items"}`,
		),
		priceFilterLabel = $derived(
			priceRangeLabel(search.minPriceInRobux, search.maxPriceInRobux),
		)

	function priceRangeLabel(min: number | null, max: number | null): string {
		if (min === 0 && max === 0) return "Free"
		if (min !== null && max !== null) {
			return `${formatRobux(min, true)} to ${formatRobux(max, true)}`
		}
		if (min !== null) return `${formatRobux(min, true)} or more`
		if (max !== null) return `${formatRobux(max, true)} or less`
		return ""
	}

	function showCategory(categoryId: CatalogCategory): void {
		if (categoryId === search.category) return
		store.applySearch({ category: categoryId })
	}

	function clearKeyword(): void {
		store.keywordInput = ""
		if (search.keyword) store.submitKeyword()
		searchInput?.focus()
	}

	async function clearAllFilters(): Promise<void> {
		store.clearFilters()
		await tick()
		searchInput?.focus()
	}

	// A new search replaces the results, so the grid starts at the top.
	$effect(() => {
		void store.resultsVersion
		untrack(() => resultsElement?.scrollTo({ top: 0 }))
	})
</script>

{#snippet categoryButton(option: CatalogCategoryOption, isBranch: boolean)}
	<button
		class="nav-item"
		type="button"
		aria-current={search.category === option.id ? "page" : undefined}
		data-current-branch={isBranch || undefined}
		onclick={() => showCategory(option.id)}>
		<Icon svg={option.icon} size={16} aria-hidden="true" />
		<span>{option.label}</span>
	</button>
{/snippet}

{#snippet filterChip(
	icon: string,
	label: string,
	clearLabel: string,
	onClear: () => void,
)}
	<li class="tag-pill shrink-0 animate-enter pr-0.5">
		<Icon svg={icon} size={14} aria-hidden="true" />
		<span>{label}</span>
		<button
			class="button-ghost-sm size-5"
			type="button"
			aria-label={clearLabel}
			data-tooltip={clearLabel}
			onclick={onClear}>
			<Icon svg={xIcon} size={12} aria-hidden="true" />
		</button>
	</li>
{/snippet}

<main class="flex min-h-0 flex-1 flex-col bg-canvas" aria-label="Marketplace">
	<div
		class="flex min-h-0 flex-1"
		style={`--sidebar-width: ${store.sidebarCollapsed ? 44 : store.sidebarWidth}px;`}>
		<WorkbenchSidebar
			label="Marketplace categories"
			name="Marketplace"
			icon={storefrontIcon}
			bind:collapsed={store.sidebarCollapsed}
			bind:width={store.sidebarWidth}>
			{#snippet title()}Marketplace{/snippet}
			{#snippet tools()}
				<form
					novalidate
					class="flex items-center gap-1"
					role="search"
					onsubmit={(event) => {
						event.preventDefault()
						store.submitKeyword()
					}}>
					<div class="search-field">
						<Icon svg={magnifyingGlassIcon} size={16} aria-hidden="true" />
						<input
							type="search"
							placeholder="Search Marketplace"
							aria-label="Search Marketplace items by name or keyword"
							maxlength={100}
							autocomplete="off"
							spellcheck="false"
							data-catalog-search
							bind:this={searchInput}
							bind:value={store.keywordInput} />
						{#if store.keywordInput}
							<button
								type="button"
								aria-label="Clear search"
								onclick={clearKeyword}>
								<Icon svg={xIcon} size={14} aria-hidden="true" />
							</button>
						{/if}
					</div>
					<button
						class="button-icon shrink-0"
						type="submit"
						aria-label="Search Marketplace"
						aria-busy={store.loading}
						data-tooltip="Search Marketplace"
						data-tooltip-side="bottom-end">
						{#if store.loading}<Icon
								svg={circleNotchIcon}
								class="spinner"
								size={16}
								aria-hidden="true" />{:else}<Icon
								svg={arrowRightIcon}
								size={16}
								aria-hidden="true" />{/if}
					</button>
				</form>
			{/snippet}
			<nav
				class="settings-nav min-h-0 flex-1 scrollbar-stable overflow-y-auto pt-1"
				aria-label="Marketplace categories">
				{@render categoryButton(allCatalogItemsCategory, false)}
				{#each catalogCategoryGroups as group (group.label)}
					<h2 class="menu-heading">{group.label}</h2>
					{@render categoryButton(
						group.parent,
						selectedGroup === group && search.category !== group.parent.id,
					)}
					{#each group.categories as option (option.id)}
						{@render categoryButton(option, false)}
					{/each}
				{/each}
				<h2 class="menu-heading">Other</h2>
				{@render categoryButton(backgroundsCategory, false)}
			</nav>
		</WorkbenchSidebar>

		<section
			class="@container flex min-h-0 min-w-0 flex-1 flex-col"
			aria-labelledby="catalog-category-title">
			<div
				class="flex h-11 shrink-0 items-center gap-1 border-b border-line-subtle px-3">
				<h2
					id="catalog-category-title"
					class="flex min-w-0 items-baseline gap-2 text-sm font-semibold text-fg">
					<span class="truncate"
						>{search.keyword
							? `“${search.keyword}”`
							: category.label}</span>
					{#if search.keyword}
						<span class="shrink-0 text-xs font-normal text-fg-muted"
							>in {category.label}</span>
					{/if}
					{#if store.hasResults && store.items.length > 0}
						<span
							class="shrink-0 animate-enter count-line font-normal"
							aria-live="polite">{itemCountLabel}</span>
					{/if}
				</h2>
				<button
					class="ml-auto button-ghost"
					type="button"
					aria-label={store.loading
						? "Refreshing results…"
						: "Refresh results"}
					data-tooltip="Refresh results"
					data-tooltip-side="bottom-end"
					aria-busy={store.loading}
					disabled={store.loading || store.loadingMore}
					onclick={() => void store.refresh()}>
					<RefreshIcon isRefreshing={store.loading && store.hasResults} />
				</button>
				<MoreActionsMenu label="Marketplace actions" actions={moreActions} />
			</div>

			<div class="list-toolbar" role="group" aria-label="Sort and filter items">
				<Select
					label="Sort by"
					value={search.sortOrder}
					options={sortOrderOptions}
					className="w-36"
					onChange={(sortOrder) => store.applySearch({ sortOrder })} />
				{#if hasPeriod}
					<span class="animate-enter">
						<Select
							label="Time period"
							value={search.sortPeriod}
							options={sortPeriodOptions}
							className="w-28"
							onChange={(sortPeriod) =>
								store.applySearch({ sortPeriod })} />
					</span>
				{/if}
				<button
					class="relative button shrink-0"
					type="button"
					aria-haspopup="dialog"
					aria-expanded={isFiltersPanelOpen}
					data-open={isFiltersPanelOpen || undefined}
					bind:this={filtersButton}
					onclick={() => (isFiltersPanelOpen = !isFiltersPanelOpen)}>
					<Icon svg={funnelIcon} size={14} aria-hidden="true" />
					<span>Filters</span>
					{#if activeFilterCount > 0}
						<span class="count-badge bg-accent-strong"
							><span class="sr-only">, </span>{activeFilterCount}<span
								class="sr-only">
								active</span
							></span>
					{/if}
				</button>
				{#if isFiltersPanelOpen}
					<CatalogFiltersPanel
						anchor={filtersButton}
						{search}
						onApply={(change) => {
							isFiltersPanelOpen = false
							filtersButton?.focus()
							store.applySearch(change)
						}}
						onClose={() => {
							isFiltersPanelOpen = false
							filtersButton?.focus()
						}} />
				{/if}
				{#if activeFilterCount > 0}
					<ul
						class="flex min-w-0 flex-1 items-center gap-1 overflow-hidden"
						aria-label="Active filters">
						{#if search.creatorName}
							{@render filterChip(
								search.creatorType ===
									CatalogCreatorType.CatalogCreatorGroup
									? usersThreeIcon
									: userIcon,
								search.creatorType ===
									CatalogCreatorType.CatalogCreatorGroup
									? search.creatorName
									: `@${search.creatorName}`,
								"Clear creator",
								() =>
									store.applySearch({
										creatorName: "",
										creatorType: defaultCatalogSearch().creatorType,
									}),
							)}
						{/if}
						{#if search.shouldIncludeHiddenItems}
							{@render filterChip(
								eyeIcon,
								"Hidden items",
								"Hide hidden items",
								() =>
									store.applySearch({
										shouldIncludeHiddenItems: false,
									}),
							)}
						{/if}
						{#if search.salesType !== CatalogSalesType.CatalogAnySalesType}
							{@render filterChip(
								search.salesType === CatalogSalesType.CatalogLimited
									? diamondIcon
									: hourglassIcon,
								search.salesType === CatalogSalesType.CatalogLimited
									? "Limited"
									: "Timed options",
								"Clear sales type",
								() =>
									store.applySearch({
										salesType: CatalogSalesType.CatalogAnySalesType,
									}),
							)}
						{/if}
						{#if priceFilterLabel}
							{@render filterChip(
								tagIcon,
								priceFilterLabel,
								"Clear price",
								() =>
									store.applySearch({
										minPriceInRobux: null,
										maxPriceInRobux: null,
									}),
							)}
						{/if}
					</ul>
				{/if}
			</div>

			<div
				class="min-h-0 flex-1 scrollbar-stable overflow-y-auto"
				data-load-more-root
				bind:this={resultsElement}>
				<CatalogResults
					{store}
					{accounts}
					{notifications}
					label={category.label}
					noun={category.noun}>
					{#snippet empty()}
						<div class="empty-state h-full" role="status">
							<Icon
								svg={isNarrowed ? funnelIcon : category.icon}
								size={28}
								aria-hidden="true" />
							<h2>No matching {category.noun}</h2>
							{#if isNarrowed}
								<p>
									Nothing in {category.label} matches this search. Clear
									the search and filters, or select another category.
								</p>
								<button
									class="button"
									type="button"
									onclick={() => void clearAllFilters()}
									>Clear filters</button>
							{:else}
								<p>No items here. Select another category.</p>
							{/if}
						</div>
					{/snippet}
				</CatalogResults>
			</div>
		</section>
	</div>
	<footer class="status-strip" aria-label="Marketplace status">
		<div class="flex min-w-0 items-center gap-4">
			<AccountSwitcher store={accounts} />
		</div>
	</footer>
</main>

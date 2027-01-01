<script lang="ts">
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import Icon from "./Icon.svelte"

	// SearchResultsBar docks below a list of search results, as the selection
	// toolbar does, with the count of the loaded results and the action that
	// clears the search.
	let {
		count,
		hasMore,
		onClear,
	}: { count: number; hasMore: boolean; onClear: () => void } = $props()
</script>

<div
	class="absolute inset-x-0 bottom-0 flex h-10 animate-enter items-center gap-2 border-t border-line-subtle bg-overlay px-3">
	<span class="min-w-0 flex-1 truncate text-xs text-fg-muted" aria-live="polite"
		><strong class="font-semibold text-fg tabular-nums"
			>{count}{hasMore ? "+" : ""}</strong>
		{count === 1 && !hasMore ? "result" : "results"}</span>
	<button class="button" type="button" onclick={onClear}>
		<Icon svg={xIcon} size={14} aria-hidden="true" />
		<span>Clear search</span>
	</button>
</div>

<script lang="ts">
	import caretRightIcon from "@phosphor-icons/core/regular/caret-right.svg?raw"
	import type { ComponentProps } from "svelte"
	import Icon from "./Icon.svelte"
	import ProfileSummary from "./ProfileSummary.svelte"

	// ProfileRow is a row outside a selectable list that shows a Roblox user, a
	// group, or a game. With an action, the whole row is a button that ends in
	// a caret, which a compact row leaves out.
	let {
		action,
		...summary
	}: ComponentProps<typeof ProfileSummary> & {
		action?: { label: string; open: () => void }
	} = $props()
</script>

{#if action}
	<button
		class={["link-row w-full", summary.isCompact ? "py-1" : "py-1.5"]}
		type="button"
		data-tooltip={action.label}
		data-tooltip-strong={summary.title}
		onclick={action.open}>
		<ProfileSummary {...summary} />
		{#if !summary.isCompact}<Icon
				svg={caretRightIcon}
				class="shrink-0 text-fg-faint"
				data-nudge="right"
				size={14}
				aria-hidden="true" />{/if}
		<span class="sr-only">{action.label}</span>
	</button>
{:else}
	<div class={["flex min-w-0", summary.isCompact ? "py-1" : "py-1.5"]}>
		<ProfileSummary {...summary} />
	</div>
{/if}

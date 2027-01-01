<script lang="ts">
	import Icon from "./Icon.svelte"
	import type { LabeledBadge } from "./labeled-badge"

	let { badges }: { badges: LabeledBadge[] } = $props()
</script>

{#each badges as badge (badge.label)}
	<span
		class={[
			"badge animate-pop",
			badge.tooltip && "cursor-help",
			badge.isStrong && "text-accent-strong",
		]}
		data-tooltip={badge.tooltip}>
		<Icon svg={badge.icon} size={12} aria-hidden="true" /><span>{badge.label}</span>
	</span>
{/each}

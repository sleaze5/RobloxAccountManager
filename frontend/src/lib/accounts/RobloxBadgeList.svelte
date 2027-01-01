<script lang="ts">
	import medalIcon from "@phosphor-icons/core/regular/medal.svg?raw"
	import type { RobloxBadge } from "../backend/bridge"
	import Icon from "../shared/Icon.svelte"

	let { badges }: { badges: RobloxBadge[] } = $props()
</script>

<ul class="flex min-w-0 flex-wrap gap-1" aria-label="Roblox badges">
	{#each badges as badge (badge.name)}
		<li>
			<button
				class="badge animate-pop cursor-help focus-visible:outline-offset-2"
				type="button"
				aria-label={badge.description
					? `${badge.name}. ${badge.description}`
					: badge.name}
				data-tooltip={badge.description || undefined}
				data-tooltip-side="top">
				<Icon svg={medalIcon} size={12} aria-hidden="true" /><span
					>{badge.name}</span>
			</button>
		</li>
	{/each}
</ul>

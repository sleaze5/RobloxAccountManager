<script lang="ts">
	import ProfileImage from "../shared/ProfileImage.svelte"
	import { formatRobux } from "./inventory-prices"

	let {
		name,
		detail,
		imageUrl,
		fallbackIcon,
		priceInRobux,
	}: {
		name: string
		detail: string
		imageUrl: string
		fallbackIcon: string
		priceInRobux: number
	} = $props()
</script>

<div class="flex items-center gap-2 border-y border-line-subtle py-1.5">
	<span class="thumbnail size-9" aria-hidden="true">
		<ProfileImage url={imageUrl} {fallbackIcon} />
	</span>
	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-semibold text-fg">{name}</p>
		<p class="truncate text-2xs text-fg-muted">{detail}</p>
	</div>
	<span class="shrink-0 font-mono text-sm font-semibold text-fg"
		>{priceInRobux === 0 ? "Free" : formatRobux(priceInRobux, false)}</span>
</div>

<script lang="ts">
	import dotsThreeIcon from "@phosphor-icons/core/regular/dots-three.svg?raw"
	import type { Snippet } from "svelte"
	import Icon from "./Icon.svelte"
	import { getProfilePages } from "./profile-pages"
	import ProfileTabs from "./ProfileTabs.svelte"

	// ProfileToolbar is the top row of a profile and of each of its pages: the
	// tabs on the left, and the actions on the right, which end in More
	// actions. It stays in place while the page below it scrolls.
	let {
		onLeave,
		children,
	}: {
		onLeave?: (navigate: () => void) => void
		children?: Snippet
	} = $props()

	const pages = getProfilePages()
</script>

<header class="sticky top-0 z-10 tab-bar items-center gap-1 bg-canvas pr-3">
	<ProfileTabs {onLeave} />
	<span class="mr-auto"></span>
	{@render children?.()}
	<button
		class="button-ghost"
		type="button"
		aria-label="More actions"
		aria-haspopup="menu"
		aria-expanded={pages.menu.isOpen}
		data-open={pages.menu.isOpen || undefined}
		data-tooltip="More actions"
		data-tooltip-side="bottom-end"
		{...{ [pages.menu.owner]: "" }}
		disabled={pages.menu.isDisabled}
		onclick={(event) => pages.menu.toggle(event)}>
		<Icon svg={dotsThreeIcon} size={16} aria-hidden="true" />
	</button>
</header>

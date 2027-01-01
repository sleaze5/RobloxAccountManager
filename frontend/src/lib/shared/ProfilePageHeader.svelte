<script lang="ts">
	import { onMount } from "svelte"
	import type { Snippet } from "svelte"
	import ProfileToolbar from "./ProfileToolbar.svelte"

	// ProfilePageHeader heads a page of a profile, such as its avatar or the
	// members of a group, with the toolbar of the profile in place of a
	// Back button. The title stays for screen readers, because the selected tab
	// already shows it, and the status strip names the profile. subtitle names
	// the profile for screen readers, such as "@builderman".
	let {
		titleId,
		title,
		subtitle,
		onLeave,
		children,
	}: {
		titleId: string
		title: string
		subtitle: string
		onLeave?: (navigate: () => void) => void
		children?: Snippet
	} = $props()

	let heading = $state<HTMLHeadingElement>()

	onMount(() => {
		heading?.closest("[data-workspace-scroll]")?.scrollTo({ top: 0 })
		heading?.focus({ preventScroll: true })
	})
</script>

<h1 id={titleId} class="sr-only" tabindex="-1" bind:this={heading}>
	{title} of {subtitle}
</h1>
<ProfileToolbar {onLeave} {children} />

<script lang="ts">
	import ResizeHandle from "../shared/ResizeHandle.svelte"

	// SidebarResizer is the line between a sidebar and the content beside it. It
	// leaves at least 500px of the page for the content.
	let {
		width = $bindable(),
		collapsed = false,
		name,
		minimumWidth,
	}: {
		width: number
		collapsed?: boolean
		name: string
		minimumWidth: number
	} = $props()

	let availableWidth = $state(window.innerWidth)
	const maximumWidth = $derived(
		Math.max(minimumWidth, Math.min(420, availableWidth - 500)),
	)

	function trackAvailableWidth(line: HTMLElement): (() => void) | undefined {
		const container = line.parentElement
		if (!container) return
		const observer = new ResizeObserver(() => {
			availableWidth = container.clientWidth
		})
		observer.observe(container)
		return () => observer.disconnect()
	}
</script>

<div class="flex shrink-0" {@attach trackAvailableWidth}>
	<ResizeHandle
		bind:width
		{minimumWidth}
		{maximumWidth}
		label={`Resize ${name} sidebar`}
		tooltip={`Drag to resize the ${name} sidebar`}
		isDisabled={collapsed}
		class="relative z-10 bg-line-subtle" />
</div>

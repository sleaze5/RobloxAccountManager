<script lang="ts">
	import { onDestroy } from "svelte"
	import type { ClassValue } from "svelte/elements"
	import { installPointerResize } from "./pointer-resize"

	// ResizeHandle is the 1px line between two regions that drags, or moves with
	// the arrow keys, to resize the region on its left. It takes its place and its
	// color from class. It reaches 4px past both sides of the line, so that the
	// line is easy to grab.
	let {
		width = $bindable(),
		minimumWidth,
		maximumWidth,
		label,
		tooltip,
		isDisabled = false,
		class: className,
	}: {
		width: number
		minimumWidth: number
		maximumWidth: number
		label: string
		tooltip: string
		isDisabled?: boolean
		class?: ClassValue
	} = $props()

	let stopResize: (() => void) | undefined

	function resize(nextWidth: number): void {
		width = Math.round(Math.min(maximumWidth, Math.max(minimumWidth, nextWidth)))
	}

	function startResize(event: PointerEvent): void {
		if (
			isDisabled ||
			event.button !== 0 ||
			!(event.currentTarget instanceof HTMLElement)
		) {
			return
		}
		event.preventDefault()
		stopResize?.()
		const handle = event.currentTarget,
			{ pointerId } = event,
			startX = event.clientX,
			startWidth = width
		handle.setPointerCapture(pointerId)
		stopResize = installPointerResize(handle, pointerId, (move) =>
			resize(startWidth + move.clientX - startX),
		)
	}

	function handleKeydown(event: KeyboardEvent): void {
		if (isDisabled || (event.key !== "ArrowLeft" && event.key !== "ArrowRight"))
			return
		event.preventDefault()
		resize(width + (event.key === "ArrowLeft" ? -16 : 16))
	}

	onDestroy(() => stopResize?.())
</script>

<div
	class={[
		"w-px shrink-0 touch-none transition-colors duration-100 before:absolute before:-inset-x-1 before:inset-y-0 focus-visible:bg-focus focus-visible:outline-0",
		isDisabled
			? "cursor-default"
			: "cursor-col-resize hover:bg-line-focus active:bg-line-focus",
		className,
	]}
	role="slider"
	tabindex={isDisabled ? -1 : 0}
	aria-disabled={isDisabled}
	aria-label={label}
	aria-orientation="vertical"
	aria-valuenow={width}
	aria-valuemin={minimumWidth}
	aria-valuemax={maximumWidth}
	data-tooltip={tooltip}
	data-tooltip-side="right"
	onpointerdown={startResize}
	onkeydown={handleKeydown}>
</div>

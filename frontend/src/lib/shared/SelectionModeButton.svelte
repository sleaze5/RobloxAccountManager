<script lang="ts">
	import listChecksIcon from "@phosphor-icons/core/regular/list-checks.svg?raw"
	import Icon from "./Icon.svelte"

	// SelectionModeButton turns selection mode of a list on and off from the
	// header of its sidebar. noun names the rows, such as "friends", and
	// disabledReason says why the button is off when the list alone does not
	// show it.
	let {
		noun,
		isSelecting,
		disabled = false,
		disabledReason,
		onToggle,
	}: {
		noun: string
		isSelecting: boolean
		disabled?: boolean
		disabledReason?: string
		onToggle: () => void
	} = $props()
</script>

<button
	class="button-ghost"
	type="button"
	aria-label={`Select ${noun}`}
	aria-pressed={isSelecting}
	data-open={isSelecting || undefined}
	data-tooltip={disabled && disabledReason
		? disabledReason
		: isSelecting
			? "Stop selecting"
			: `Select ${noun}`}
	data-tooltip-side="bottom-end"
	{disabled}
	onclick={onToggle}>
	<Icon svg={listChecksIcon} size={16} aria-hidden="true" />
</button>

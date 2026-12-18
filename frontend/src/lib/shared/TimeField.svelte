<script lang="ts">
	import Select from "./Select.svelte"

	// TimeField selects a number of minutes with one dropdown for the hours
	// and one for the minutes. A "clock" field selects a time of day from 00:00
	// to 23:59. A "duration" field selects a length from 0 h 0 min to 24 h 0 min.
	let {
		label,
		minutes,
		kind,
		disabled = false,
		onChange,
	}: {
		label: string
		minutes: number
		kind: "clock" | "duration"
		disabled?: boolean
		onChange: (minutes: number) => void
	} = $props()

	const dayMinutes = 24 * 60,
		lastHour = $derived(kind === "clock" ? 23 : 24),
		hour = $derived(Math.floor(minutes / 60)),
		minute = $derived(minutes % 60),
		hourOptions = $derived(segmentOptions(lastHour)),
		minuteOptions = $derived(segmentOptions(hour === 24 ? 0 : 59))

	function segmentOptions(last: number): { value: number; label: string }[] {
		return Array.from({ length: last + 1 }, (_, value) => ({
			value,
			label: String(value).padStart(2, "0"),
		}))
	}

	function select(nextHour: number, nextMinute: number): void {
		onChange(Math.min(nextHour * 60 + nextMinute, dayMinutes))
	}
</script>

<div class="flex items-center gap-1.5" role="group" aria-label={label}>
	<Select
		label={`${label}, hours`}
		value={hour}
		options={hourOptions}
		{disabled}
		className="w-16"
		onChange={(value) => select(value, value === 24 ? 0 : minute)} />
	<span class="text-xs text-fg-muted" aria-hidden="true"
		>{kind === "clock" ? ":" : "h"}</span>
	<Select
		label={`${label}, minutes`}
		value={minute}
		options={minuteOptions}
		{disabled}
		className="w-16"
		onChange={(value) => select(hour, value)} />
	{#if kind === "duration"}<span class="text-xs text-fg-muted" aria-hidden="true"
			>min</span
		>{/if}
</div>

<script lang="ts">
	import Select from "./Select.svelte"

	// TimeField selects a number of seconds with one dropdown for each part:
	// the hours, the minutes, and, with showSeconds, the seconds. A "clock"
	// field selects a time of day from 00:00 to 23:59, or to 23:59:59. A
	// "duration" field selects a length from 0 h to 24 h. A field without
	// showSeconds keeps the seconds at 0.
	let {
		label,
		seconds,
		kind,
		showSeconds = false,
		disabled = false,
		onChange,
	}: {
		label: string
		seconds: number
		kind: "clock" | "duration"
		showSeconds?: boolean
		disabled?: boolean
		onChange: (seconds: number) => void
	} = $props()

	const daySeconds = 24 * 3600,
		hour = $derived(Math.floor(seconds / 3600)),
		minute = $derived(Math.floor((seconds % 3600) / 60)),
		second = $derived(showSeconds ? seconds % 60 : 0),
		hourOptions = $derived(segmentOptions(kind === "clock" ? 23 : 24)),
		// 24 h is the longest duration, so its minutes and seconds stay at 00.
		partOptions = $derived(segmentOptions(hour === 24 ? 0 : 59)),
		separator = $derived(kind === "clock" ? ":" : "")

	function segmentOptions(last: number): { value: number; label: string }[] {
		return Array.from({ length: last + 1 }, (_, value) => ({
			value,
			label: String(value).padStart(2, "0"),
		}))
	}

	function select(nextHour: number, nextMinute: number, nextSecond: number): void {
		if (nextHour === 24) {
			onChange(daySeconds)
			return
		}
		onChange(nextHour * 3600 + nextMinute * 60 + nextSecond)
	}
</script>

{#snippet unit(text: string)}
	<span class="text-xs text-fg-muted" aria-hidden="true">{text}</span>
{/snippet}

<div class="flex items-center gap-1.5" role="group" aria-label={label}>
	<Select
		label={`${label}, hours`}
		value={hour}
		options={hourOptions}
		{disabled}
		className="w-16"
		onChange={(value) => select(value, minute, second)} />
	{@render unit(separator || "h")}
	<Select
		label={`${label}, minutes`}
		value={minute}
		options={partOptions}
		{disabled}
		className="w-16"
		onChange={(value) => select(hour, value, second)} />
	{#if showSeconds}
		{@render unit(separator || "min")}
		<Select
			label={`${label}, seconds`}
			value={second}
			options={partOptions}
			{disabled}
			className="w-16"
			onChange={(value) => select(hour, minute, value)} />
		{#if !separator}{@render unit("s")}{/if}
	{:else if !separator}
		{@render unit("min")}
	{/if}
</div>

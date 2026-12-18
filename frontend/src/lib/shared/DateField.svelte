<script lang="ts" module>
	export type DateFieldValue = { year: number; month: number; day: number }
</script>

<script lang="ts">
	import Select from "./Select.svelte"

	// DateField selects a date with one dropdown for the month, one for the
	// day, and one for the year, from minYear to maxYear. month is 1 to 12. The
	// days follow the month and leap years, and a day past the end of a newly
	// selected month moves to its last day.
	let {
		label,
		value,
		minYear,
		maxYear,
		disabled = false,
		onChange,
	}: {
		label: string
		value: DateFieldValue
		minYear: number
		maxYear: number
		disabled?: boolean
		onChange: (value: DateFieldValue) => void
	} = $props()

	const monthOptions = numberOptions(1, 12),
		dayOptions = $derived(numberOptions(1, daysInMonth(value.year, value.month))),
		yearOptions = $derived(
			numberOptions(minYear, maxYear).map((option) => ({
				value: option.value,
				label: String(option.value),
			})),
		)

	function numberOptions(
		first: number,
		last: number,
	): { value: number; label: string }[] {
		return Array.from({ length: last - first + 1 }, (_, index) => ({
			value: first + index,
			label: String(first + index).padStart(2, "0"),
		}))
	}

	function daysInMonth(year: number, month: number): number {
		return new Date(Date.UTC(year, month, 0)).getUTCDate()
	}

	function select(year: number, month: number, day: number): void {
		onChange({ year, month, day: Math.min(day, daysInMonth(year, month)) })
	}
</script>

{#snippet separator()}
	<span class="text-xs text-fg-muted" aria-hidden="true">/</span>
{/snippet}

<div class="flex items-center gap-1.5" role="group" aria-label={label}>
	<Select
		label={`${label}, month`}
		value={value.month}
		options={monthOptions}
		{disabled}
		className="w-16"
		onChange={(month) => select(value.year, month, value.day)} />
	{@render separator()}
	<Select
		label={`${label}, day`}
		value={value.day}
		options={dayOptions}
		{disabled}
		className="w-16"
		onChange={(day) => select(value.year, value.month, day)} />
	{@render separator()}
	<Select
		label={`${label}, year`}
		value={value.year}
		options={yearOptions}
		{disabled}
		className="w-20"
		onChange={(year) => select(year, value.month, value.day)} />
</div>

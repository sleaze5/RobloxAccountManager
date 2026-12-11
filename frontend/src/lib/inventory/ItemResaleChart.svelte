<script lang="ts">
	import type { ItemResalePoint } from "../backend/bridge"
	import { formatRobux } from "./inventory-prices"

	// ItemResaleChart draws the average resale price of each day with a sale,
	// over a range that the user picks. Hovering the chart reads out the day
	// under the pointer.
	let { points }: { points: ItemResalePoint[] } = $props()

	type Range = { id: string; label: string; days: number }

	const ranges: Range[] = [
			{ id: "month", label: "30 days", days: 30 },
			{ id: "quarter", label: "90 days", days: 90 },
			{ id: "year", label: "1 year", days: 365 },
		],
		dayMs = 24 * 60 * 60 * 1000,
		width = 480,
		height = 120,
		inset = 4,
		id = $props.id(),
		dates = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }),
		exactNumbers = new Intl.NumberFormat()

	let rangeId = $state("quarter"),
		hoveredIndex = $state<number | null>(null)

	const range = $derived(ranges.find((entry) => entry.id === rangeId) ?? ranges[1]),
		lastDateMs = $derived(points.at(-1)?.dateMs ?? 0),
		shown = $derived(
			points.filter((point) => point.dateMs > lastDateMs - range.days * dayMs),
		),
		startMs = $derived(lastDateMs - range.days * dayMs),
		lowest = $derived(Math.min(...shown.map((point) => point.priceInRobux))),
		highest = $derived(Math.max(...shown.map((point) => point.priceInRobux))),
		plotted = $derived(
			shown.map((point) => ({
				x:
					inset +
					((point.dateMs - startMs) / Math.max(lastDateMs - startMs, 1)) *
						(width - inset * 2),
				y:
					highest === lowest
						? height / 2
						: height -
							inset -
							((point.priceInRobux - lowest) / (highest - lowest)) *
								(height - inset * 2),
			})),
		),
		hovered = $derived(hoveredIndex === null ? null : shown[hoveredIndex]),
		hoveredPoint = $derived(hoveredIndex === null ? null : plotted[hoveredIndex]),
		latest = $derived(shown.at(-1)),
		totalSales = $derived(
			shown.reduce((total, point) => total + point.saleCount, 0),
		),
		summary = $derived(
			shown.length
				? `Resale prices over ${range.label}: from ${formatRobux(lowest, false)} to ${formatRobux(highest, false)}, ${exactNumbers.format(totalSales)} sales`
				: `No resales in ${range.label}`,
		)

	function hover(event: PointerEvent): void {
		const bounds = (event.currentTarget as SVGSVGElement).getBoundingClientRect()
		if (!plotted.length || bounds.width === 0) return
		const x = ((event.clientX - bounds.left) / bounds.width) * width
		let nearest = 0
		for (let index = 1; index < plotted.length; index++) {
			if (Math.abs(plotted[index].x - x) < Math.abs(plotted[nearest].x - x))
				nearest = index
		}
		hoveredIndex = nearest
	}
</script>

<div class="flex flex-col gap-2">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<p class="text-xs text-fg-muted" aria-live="polite">
			{#if hovered}
				<span class="font-semibold text-fg tabular-nums"
					>{formatRobux(hovered.priceInRobux, false)}</span>
				· {dates.format(hovered.dateMs)} · {exactNumbers.format(
					hovered.saleCount,
				)}
				{hovered.saleCount === 1 ? "sale" : "sales"}
			{:else if latest}
				Last sold for <span class="font-semibold text-fg tabular-nums"
					>{formatRobux(latest.priceInRobux, false)}</span>
				· {dates.format(latest.dateMs)}
			{:else}
				No resales in {range.label}.
			{/if}
		</p>
		<div class="segmented" role="radiogroup" aria-label="Resale range">
			{#each ranges as entry (entry.id)}
				<label>
					<input
						type="radio"
						name={`${id}-range`}
						value={entry.id}
						checked={rangeId === entry.id}
						onchange={() => {
							rangeId = entry.id
							hoveredIndex = null
						}} />
					<span>{entry.label}</span>
				</label>
			{/each}
		</div>
	</div>
	{#if shown.length}
		<div class="flex items-stretch gap-2">
			<svg
				class="h-28 min-w-0 flex-1 touch-none overflow-visible text-fg-muted"
				viewBox={`0 0 ${width} ${height}`}
				preserveAspectRatio="none"
				role="img"
				aria-label={summary}
				onpointermove={hover}
				onpointerleave={() => (hoveredIndex = null)}>
				<line
					x1={inset}
					x2={width - inset}
					y1={height - inset}
					y2={height - inset}
					class="stroke-line-strong"
					stroke-width="1"
					vector-effect="non-scaling-stroke" />
				<polyline
					points={plotted.map((point) => `${point.x},${point.y}`).join(" ")}
					fill="none"
					stroke="currentColor"
					stroke-width="2"
					stroke-linecap="round"
					stroke-linejoin="round"
					vector-effect="non-scaling-stroke" />
				{#if hoveredPoint}
					<line
						x1={hoveredPoint.x}
						x2={hoveredPoint.x}
						y1={inset}
						y2={height - inset}
						class="stroke-line-strong"
						stroke-width="1"
						vector-effect="non-scaling-stroke" />
				{/if}
			</svg>
			<div
				class="flex shrink-0 flex-col justify-between py-0.5 text-right font-mono text-2xs text-fg-faint tabular-nums"
				aria-hidden="true">
				<span>{formatRobux(highest, true)}</span>
				<span>{formatRobux(lowest, true)}</span>
			</div>
		</div>
	{/if}
</div>

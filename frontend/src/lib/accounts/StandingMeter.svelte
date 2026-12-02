<script lang="ts">
	import type { StandingLevel } from "../backend/bridge"
	import { standingLabel, standingMeterLevels } from "./account-standing"

	let { level }: { level: StandingLevel } = $props()

	// The segments up to the account level fill with the color of the level,
	// as on the Roblox Safety dashboard.
	const levelIndex = $derived(
			standingMeterLevels.findIndex((meterLevel) => meterLevel.level === level),
		),
		tone = $derived(standingMeterLevels[levelIndex]?.tone)
</script>

<div class="flex w-full flex-col gap-1">
	<div
		class="flex gap-0.5"
		role="meter"
		aria-label="Account standing"
		aria-valuemin={1}
		aria-valuemax={standingMeterLevels.length}
		aria-valuenow={levelIndex + 1}
		aria-valuetext={standingLabel(level)}>
		{#each standingMeterLevels as meterLevel, index (meterLevel.level)}
			<span
				class={[
					"h-1 flex-1 rounded-sm transition-colors duration-100 ease-in-out",
					index > levelIndex
						? "bg-line-strong"
						: tone === "danger"
							? "bg-danger"
							: tone === "warning"
								? "bg-warning"
								: "bg-success",
				]}></span>
		{/each}
	</div>
	<div class="flex justify-between text-2xs text-fg-muted" aria-hidden="true">
		<span>Banned</span>
		<span>All good</span>
	</div>
</div>

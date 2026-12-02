<script lang="ts">
	import shieldWarningIcon from "@phosphor-icons/core/regular/shield-warning.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import type { StandingLevel } from "../backend/bridge"
	import { standingLabel, standingTone } from "./account-standing"

	let { level }: { level: StandingLevel } = $props()

	const isDanger = $derived(standingTone(level) === "danger")
</script>

<small class="flex w-full min-w-0 items-center gap-1 text-2xs text-fg">
	<Icon
		svg={shieldWarningIcon}
		class={[
			"shrink-0 animate-pop",
			isDanger ? "text-danger-muted" : "text-warning",
		]}
		size={12}
		aria-hidden="true" />
	<span
		class={[
			"shrink-0 font-medium",
			isDanger ? "text-danger-muted" : "text-warning",
		]}>Account standing:</span>
	<span class="min-w-0 truncate">{standingLabel(level)}</span>
</small>

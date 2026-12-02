<script lang="ts">
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import gavelIcon from "@phosphor-icons/core/regular/gavel.svg?raw"
	import Icon from "../shared/Icon.svelte"
	import LoadMore from "../shared/LoadMore.svelte"
	import Skeleton from "../shared/Skeleton.svelte"
	import SettingsRowsSkeleton from "../shared/SettingsRowsSkeleton.svelte"
	import Timestamp from "../shared/Timestamp.svelte"
	import { relativeTime } from "../shared/timestamp"
	import { StandingLevel } from "../backend/bridge"
	import type { AccountSuspension } from "../backend/bridge"
	import type { AccountStandingState } from "./account-standing-state.svelte"
	import {
		standingLabel,
		violationStateLabels,
		violationSubjectLabels,
	} from "./account-standing"
	import StandingMeter from "./StandingMeter.svelte"

	let { standing: standingState }: { standing: AccountStandingState } = $props()

	const dayMs = 86_400_000,
		standing = $derived(standingState.standing)

	function suspensionLabel(suspension: AccountSuspension): string {
		if (suspension.isWarning || !suspension.endsAtMs) return "Warning"
		const days = Math.max(
			1,
			Math.ceil((suspension.endsAtMs - suspension.beginsAtMs) / dayMs),
		)
		return `Suspended for ${days} ${days === 1 ? "day" : "days"}`
	}

	notifyErrors("Account status not loaded", () => standingState.error)
</script>

<section class="settings-section" aria-labelledby="account-standing-status-title">
	<h3 id="account-standing-status-title">Status</h3>
	<div
		class="flex flex-col gap-3 rounded-lg border border-line p-3"
		aria-busy={standingState.loading}>
		{#if standing}
			<strong class="animate-enter text-sm font-semibold text-fg"
				>{standingLabel(standing.level)}</strong>
			<StandingMeter level={standing.level} />
			{#if standing.description}<p class="text-xs text-fg-muted select-text">
					{standing.description}
				</p>{/if}
		{:else if standingState.loading}
			<Skeleton className="w-24" label="Loading account status…" />
			<StandingMeter level={StandingLevel.$zero} />
		{:else}
			<span class="text-xs text-fg-muted">Account status unavailable</span>
		{/if}
	</div>
</section>

{#if standing?.suspension || standing?.restrictions?.length}
	<section
		class="settings-section"
		aria-labelledby="account-standing-restrictions-title">
		<h3 id="account-standing-restrictions-title">Restrictions</h3>
		<ul class="settings-rows" aria-label="Restrictions">
			{#if standing.suspension}
				<li class="settings-row animate-enter justify-start gap-3">
					<div class="settings-row-copy">
						<strong>{suspensionLabel(standing.suspension)}</strong>
						<span>Whole account</span>
					</div>
					{#if standing.suspension.endsAtMs}<span
							class="ml-auto flex shrink-0 flex-col items-end gap-0.5 text-2xs">
							<Timestamp value={standing.suspension.endsAtMs} />
							<span
								>Ends {relativeTime(
									standing.suspension.endsAtMs,
								)}</span>
						</span>{/if}
				</li>
			{/if}
			{#each standing.restrictions ?? [] as restriction, index (`${restriction.name}-${index}`)}
				<li class="settings-row animate-enter justify-start gap-3">
					<div class="settings-row-copy">
						<strong class="truncate select-text">{restriction.name}</strong>
						<span>Feature restricted</span>
					</div>
					{#if restriction.endsAtMs}<span
							class="ml-auto flex shrink-0 flex-col items-end gap-0.5 text-2xs">
							<Timestamp value={restriction.endsAtMs} />
							<span>Ends {relativeTime(restriction.endsAtMs)}</span>
						</span>{/if}
				</li>
			{/each}
		</ul>
	</section>
{/if}

<section class="settings-section" aria-labelledby="account-standing-violations-title">
	<h3 id="account-standing-violations-title">Recent violations</h3>
	{#if !standingState.violations}
		{#if standingState.loading}
			<SettingsRowsSkeleton label="Loading violations…" hasIcon={false} />
		{/if}
	{:else if standingState.violations.length === 0}
		<div class="empty-state">
			<Icon svg={gavelIcon} size={28} aria-hidden="true" />
			<h4>No recent violations</h4>
			<p>Roblox has no recent violations for this account.</p>
		</div>
	{:else}
		<ul
			class="settings-rows"
			aria-label="Recent violations"
			aria-busy={standingState.loading}>
			{#each standingState.violations as violation, index (`${violation.id}-${index}`)}
				<li class="settings-row animate-enter justify-start gap-3">
					<div class="settings-row-copy">
						<strong>{violationSubjectLabels[violation.subject]}</strong>
						<span class="truncate"
							>{[
								violationStateLabels[violation.state],
								violation.appealByMs
									? `Appeal closes ${relativeTime(violation.appealByMs)}`
									: "",
							]
								.filter(Boolean)
								.join(" · ")}</span>
					</div>
					{#if violation.createdAtMs}<span class="ml-auto shrink-0 text-2xs"
							><Timestamp value={violation.createdAtMs} /></span
						>{/if}
				</li>
			{/each}
		</ul>
		{#if standingState.nextPageToken}
			<LoadMore
				pageKey={standingState.violations.length}
				label="Load more violations"
				loadingLabel="Loading more violations…"
				isLoadingMore={standingState.loadingMore}
				hasFailed={!!standingState.error}
				isDisabled={standingState.loading}
				onLoadMore={() => void standingState.loadMore()} />
		{/if}
	{/if}
</section>

<script lang="ts">
	import calendarCheckIcon from "@phosphor-icons/core/regular/calendar-check.svg?raw"
	import calendarDotsIcon from "@phosphor-icons/core/regular/calendar-dots.svg?raw"
	import chartLineUpIcon from "@phosphor-icons/core/regular/chart-line-up.svg?raw"
	import checkCircleFillIcon from "@phosphor-icons/core/fill/check-circle-fill.svg?raw"
	import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import medalIcon from "@phosphor-icons/core/regular/medal.svg?raw"
	import percentIcon from "@phosphor-icons/core/regular/percent.svg?raw"
	import prohibitIcon from "@phosphor-icons/core/regular/prohibit.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { GameBadge } from "../backend/bridge"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import Dialog from "../shared/Dialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import MoreActionsMenu from "../shared/MoreActionsMenu.svelte"
	import ProfileImage from "../shared/ProfileImage.svelte"
	import {
		getRobloxPageOpener,
		openInBrowserUnavailableReason,
		robloxBadgeUrl,
	} from "../shared/roblox-pages"
	import Timestamp from "../shared/Timestamp.svelte"
	import { relativeTime } from "../shared/timestamp"

	// GameBadgeDialog shows the details of a badge of a game, and when the
	// shown account earned it.
	let {
		badge,
		gameName,
		username,
		awardedAtMs,
		onClose,
	}: {
		badge: GameBadge
		gameName: string
		// username is the shown account, or empty when no account is added.
		username: string
		// awardedAtMs is undefined while the awards are unknown or the badge
		// is not earned, and 0 when Roblox has no date for the award.
		awardedAtMs: number | undefined
		onClose: () => void
	} = $props()

	const id = $props.id(),
		robloxPages = getRobloxPageOpener(),
		notifications = getNotificationCenter(),
		exactNumbers = new Intl.NumberFormat("en-US"),
		percent = new Intl.NumberFormat(undefined, {
			style: "percent",
			maximumFractionDigits: 1,
		})
	const name = $derived(badge.name || "Unnamed badge"),
		badgeUrl = $derived(robloxBadgeUrl(badge.badgeId)),
		moreActions = $derived<MenuAction[]>([
			{
				label: "Open in browser",
				icon: globeHemisphereWestIcon,
				disabled: !robloxPages.canOpen,
				tooltip: robloxPages.canOpen
					? undefined
					: openInBrowserUnavailableReason,
				onSelect: () => robloxPages.open(badgeUrl),
			},
			{
				label: "Name",
				icon: textTIcon,
				section: "Copy",
				accessibleLabel: "Copy badge name",
				onSelect: () => void copyValue(notifications, name, "Badge name"),
			},
			{
				label: "Badge ID",
				icon: hashIcon,
				section: "Copy",
				detail: String(badge.badgeId),
				accessibleLabel: "Copy badge ID",
				onSelect: () =>
					void copyValue(notifications, String(badge.badgeId), "Badge ID"),
			},
			{
				label: "Badge link",
				icon: linkIcon,
				section: "Copy",
				accessibleLabel: "Copy badge link",
				onSelect: () => void copyValue(notifications, badgeUrl, "Badge link"),
			},
		])
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === "Escape") {
			event.preventDefault()
			onClose()
		}
	}} />

{#snippet fact(icon: string, label: string, value: string)}
	<div>
		<dt><Icon svg={icon} size={16} aria-hidden="true" />{label}</dt>
		<dd>{value}</dd>
	</div>
{/snippet}

{#snippet dateFact(icon: string, label: string, valueMs: number)}
	<div>
		<dt><Icon svg={icon} size={16} aria-hidden="true" />{label}</dt>
		<dd>
			{#if valueMs}
				<Timestamp value={valueMs} />
				<small>{relativeTime(valueMs)}</small>
			{:else}
				<span class="text-fg-muted">Unavailable</span>
			{/if}
		</dd>
	</div>
{/snippet}

<Dialog
	class="max-w-lg text-left"
	aria-labelledby={`${id}-title`}
	onBackdropClick={onClose}>
	<div class="flex flex-col gap-4">
		<div class="flex items-start gap-4">
			<span
				class={[
					"grid size-28 shrink-0 place-items-center overflow-hidden rounded-lg border border-line-subtle bg-raised",
					!badge.enabled && "opacity-45",
				]}
				aria-hidden="true">
				<ProfileImage url={badge.iconUrl} fallbackIcon={medalIcon} />
			</span>
			<div class="flex min-w-0 flex-1 flex-col gap-1">
				<div class="flex items-start gap-3">
					<h2
						id={`${id}-title`}
						class="min-w-0 flex-1 leading-7 tracking-tight wrap-anywhere">
						{name}
					</h2>
					<div class="flex shrink-0 items-center gap-1">
						<MoreActionsMenu
							label={`${name} actions`}
							actions={moreActions} />
						<button
							class="ml-1 button-close"
							type="button"
							aria-label="Close dialog"
							onclick={onClose}>
							<Icon svg={xIcon} size={14} aria-hidden="true" />
						</button>
					</div>
				</div>
				<div class="metadata-line">
					<span class="select-text">ID: {badge.badgeId}</span>
					<span class="text-fg-faint" aria-hidden="true">·</span>
					<span>Badge</span>
				</div>
				<div class="metadata-line"><span>{gameName}</span></div>
				{#if awardedAtMs !== undefined || badge.isModerated || !badge.enabled}
					<ul class="mt-2 flex min-h-6 flex-wrap gap-1" aria-label="Status">
						{#if badge.isModerated}
							<li class="tag-pill-warning animate-pop">
								<Icon svg={prohibitIcon} size={12} aria-hidden="true" />
								<span>Deleted</span>
							</li>
						{:else if !badge.enabled}
							<li class="tag-pill animate-pop">
								<span>Disabled</span>
							</li>
						{/if}
						{#if awardedAtMs !== undefined}
							<li class="tag-pill-success animate-pop">
								<Icon
									svg={checkCircleFillIcon}
									size={12}
									aria-hidden="true" />
								<span>Earned</span>
							</li>
						{/if}
					</ul>
				{/if}
				{#if badge.isModerated}
					<p class="mt-1 text-xs text-fg-muted">
						Roblox moderated this badge and deleted its icon.
					</p>
				{:else if !badge.enabled}
					<p class="mt-1 text-xs text-fg-muted">
						This badge can no longer be earned.
					</p>
				{/if}
			</div>
		</div>

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-details`}>
			<h3 id={`${id}-details`} class="section-heading">Details</h3>
			<dl class="facts">
				{#if username && awardedAtMs}
					{@render dateFact(
						calendarCheckIcon,
						`Earned by @${username}`,
						awardedAtMs,
					)}
				{/if}
				{@render fact(
					usersThreeIcon,
					"Awarded",
					exactNumbers.format(badge.awardedCount),
				)}
				{@render fact(
					chartLineUpIcon,
					"Awarded yesterday",
					exactNumbers.format(badge.awardedPastDay),
				)}
				{@render fact(
					percentIcon,
					"Win rate yesterday",
					percent.format(badge.pastDayWinFraction),
				)}
				{@render dateFact(calendarDotsIcon, "Created", badge.createdAtMs)}
			</dl>
		</section>

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-description`}>
			<h3 id={`${id}-description`} class="section-heading">Description</h3>
			{#if badge.description}
				<p class="text-block" data-variant="prose">{badge.description}</p>
			{:else}
				<p class="text-xs text-fg-muted">No description provided.</p>
			{/if}
		</section>
	</div>
</Dialog>

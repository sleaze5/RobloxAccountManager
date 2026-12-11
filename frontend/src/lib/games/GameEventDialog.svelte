<script lang="ts">
	import calendarCheckIcon from "@phosphor-icons/core/regular/calendar-check.svg?raw"
	import calendarStarIcon from "@phosphor-icons/core/regular/calendar-star.svg?raw"
	import calendarXIcon from "@phosphor-icons/core/regular/calendar-x.svg?raw"
	import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { GameEvent } from "../backend/bridge"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import CreatorByline from "../shared/CreatorByline.svelte"
	import Dialog from "../shared/Dialog.svelte"
	import Icon from "../shared/Icon.svelte"
	import MoreActionsMenu from "../shared/MoreActionsMenu.svelte"
	import {
		getRobloxPageOpener,
		openInBrowserUnavailableReason,
		robloxEventUrl,
	} from "../shared/roblox-pages"
	import Timestamp from "../shared/Timestamp.svelte"
	import { relativeTime } from "../shared/timestamp"
	import { eventTiming } from "./game-events"

	// GameEventDialog shows the details of an event of a game.
	let {
		event,
		gameName,
		loadedAtMs,
		onClose,
	}: {
		event: GameEvent
		gameName: string
		// loadedAtMs is when the events were read, which the timing counts
		// from.
		loadedAtMs: number
		onClose: () => void
	} = $props()

	const id = $props.id(),
		robloxPages = getRobloxPageOpener(),
		notifications = getNotificationCenter(),
		exactNumbers = new Intl.NumberFormat("en-US")
	const eventUrl = $derived(robloxEventUrl(event.eventId)),
		moreActions = $derived<MenuAction[]>([
			{
				label: "Open in browser",
				icon: globeHemisphereWestIcon,
				disabled: !robloxPages.canOpen,
				tooltip: robloxPages.canOpen
					? undefined
					: openInBrowserUnavailableReason,
				onSelect: () => robloxPages.open(eventUrl),
			},
			{
				label: "Name",
				icon: textTIcon,
				section: "Copy",
				accessibleLabel: "Copy event name",
				onSelect: () =>
					void copyValue(notifications, event.title, "Event name"),
			},
			{
				label: "Event ID",
				icon: hashIcon,
				section: "Copy",
				detail: event.eventId,
				accessibleLabel: "Copy event ID",
				onSelect: () =>
					void copyValue(notifications, event.eventId, "Event ID"),
			},
			{
				label: "Event link",
				icon: linkIcon,
				section: "Copy",
				accessibleLabel: "Copy event link",
				onSelect: () => void copyValue(notifications, eventUrl, "Event link"),
			},
		])
</script>

<svelte:window
	onkeydown={(keyEvent) => {
		if (keyEvent.key === "Escape") {
			keyEvent.preventDefault()
			onClose()
		}
	}} />

{#snippet dateFact(icon: string, label: string, valueMs: number)}
	<div>
		<dt><Icon svg={icon} size={16} aria-hidden="true" />{label}</dt>
		<dd>
			<Timestamp value={valueMs} />
			<small>{relativeTime(valueMs, loadedAtMs)}</small>
		</dd>
	</div>
{/snippet}

<Dialog
	class="max-w-lg text-left"
	aria-labelledby={`${id}-title`}
	onBackdropClick={onClose}>
	<div class="flex flex-col gap-4">
		<div class="flex flex-col gap-1">
			<div class="flex items-start gap-3">
				<h2
					id={`${id}-title`}
					class="min-w-0 flex-1 leading-7 tracking-tight wrap-anywhere">
					{event.title}
				</h2>
				<div class="flex shrink-0 items-center gap-1">
					<MoreActionsMenu
						label={`${event.title} actions`}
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
				<span class="select-text">ID: {event.eventId}</span>
				<span class="text-fg-faint" aria-hidden="true">·</span>
				<span>Event</span>
				<span class="text-fg-faint" aria-hidden="true">·</span>
				<span class="truncate">{gameName}</span>
			</div>
			{#if event.host}
				<CreatorByline
					kind={event.host.type === "Group" ? "Group" : "User"}
					creatorId={event.host.id}
					name={event.host.name}
					hasVerifiedBadge={event.host.hasVerifiedBadge} />
			{/if}
		</div>

		<span
			class="grid aspect-video w-full place-items-center overflow-hidden rounded-lg border border-line-subtle bg-raised text-fg-faint">
			{#if event.imageUrl}
				<img
					class="size-full object-cover"
					src={event.imageUrl}
					alt=""
					draggable="false"
					referrerpolicy="no-referrer" />
			{:else}
				<Icon svg={calendarStarIcon} size={28} aria-hidden="true" />
			{/if}
		</span>

		{#if event.subtitle}
			<p class="text-sm font-medium wrap-anywhere text-fg">{event.subtitle}</p>
		{/if}

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-details`}>
			<h3 id={`${id}-details`} class="section-heading">Details</h3>
			<dl class="facts">
				<div>
					<dt>
						<Icon
							svg={calendarStarIcon}
							size={16}
							aria-hidden="true" />Status
					</dt>
					<dd>{eventTiming(event, loadedAtMs)}</dd>
				</div>
				{@render dateFact(calendarCheckIcon, "Starts", event.startsAtMs)}
				{@render dateFact(calendarXIcon, "Ends", event.endsAtMs)}
				{#if event.goingCount != null}
					<div>
						<dt>
							<Icon
								svg={usersThreeIcon}
								size={16}
								aria-hidden="true" />Going
						</dt>
						<dd>{exactNumbers.format(event.goingCount)}</dd>
					</div>
				{/if}
			</dl>
		</section>

		<section class="flex flex-col gap-1" aria-labelledby={`${id}-description`}>
			<h3 id={`${id}-description`} class="section-heading">Description</h3>
			{#if event.description.trim()}
				<p class="max-h-60 overflow-y-auto text-block" data-variant="prose">
					{event.description.trim()}
				</p>
			{:else}
				<p class="text-xs text-fg-muted">No description provided.</p>
			{/if}
		</section>
	</div>
</Dialog>

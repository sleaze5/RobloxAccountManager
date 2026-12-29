<script lang="ts">
	import calendarCheckIcon from "@phosphor-icons/core/regular/calendar-check.svg?raw"
	import calendarPlusFillIcon from "@phosphor-icons/core/fill/calendar-plus-fill.svg?raw"
	import calendarPlusIcon from "@phosphor-icons/core/regular/calendar-plus.svg?raw"
	import calendarSlashIcon from "@phosphor-icons/core/regular/calendar-slash.svg?raw"
	import calendarStarIcon from "@phosphor-icons/core/regular/calendar-star.svg?raw"
	import calendarXIcon from "@phosphor-icons/core/regular/calendar-x.svg?raw"
	import globeHemisphereWestIcon from "@phosphor-icons/core/regular/globe-hemisphere-west.svg?raw"
	import hashIcon from "@phosphor-icons/core/regular/hash.svg?raw"
	import linkIcon from "@phosphor-icons/core/regular/link.svg?raw"
	import textTIcon from "@phosphor-icons/core/regular/text-t.svg?raw"
	import usersThreeIcon from "@phosphor-icons/core/regular/users-three.svg?raw"
	import xIcon from "@phosphor-icons/core/regular/x.svg?raw"
	import type { Account } from "../accounts/account-model"
	import { accountBackend, EventRSVPStatus } from "../backend/bridge"
	import type { GameEvent, GameEventAttendance } from "../backend/bridge"
	import ConfirmationDialog from "../shared/ConfirmationDialog.svelte"
	import { errorMessage } from "../shared/errors"
	import { notifyErrors } from "../notifications/error-notifications.svelte"
	import RobloxActionStrip from "../shared/RobloxActionStrip.svelte"
	import userIcon from "@phosphor-icons/core/regular/user.svg?raw"
	import { getNotificationCenter } from "../notifications/notification-center.svelte"
	import type { MenuAction } from "../shared/AnchoredActionMenu.svelte"
	import { copyValue } from "../shared/clipboard"
	import CreatorByline from "../shared/CreatorByline.svelte"
	import Dialog from "../shared/Dialog.svelte"
	import { getProfilePreviews } from "../shared/profile-preview"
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

	// GameEventDialog shows the details of an event of a game. An event of a
	// group names its game, which opens the game preview.
	let {
		account,
		event,
		gameName,
		loadedAtMs,
		onClose,
	}: {
		// account answers the event, and its ID is 0 when none is added.
		account: Account
		event: GameEvent
		// gameName names the game of the events of a game. The events of a
		// group name their own game.
		gameName: string
		// loadedAtMs is when the events were read, which the timing counts
		// from.
		loadedAtMs: number
		onClose: () => void
	} = $props()

	const id = $props.id(),
		robloxPages = getRobloxPageOpener(),
		previews = getProfilePreviews(),
		notifications = getNotificationCenter(),
		exactNumbers = new Intl.NumberFormat("en-US")
	let attendance = $state.raw<GameEventAttendance | null>(null),
		isLoadingAttendance = $state(false),
		isConfirming = $state(false),
		isSaving = $state(false),
		saveError = $state("")
	const isGoing = $derived(attendance?.status === EventRSVPStatus.EventRSVPGoing),
		hasStatus = $derived(
			!!attendance && !attendance.unavailable?.includes("status"),
		),
		hasCounts = $derived(
			!!attendance && !attendance.unavailable?.includes("counts"),
		),
		goingCount = $derived(hasCounts ? attendance?.goingCount : event.goingCount),
		answerLabel = $derived(isGoing ? "Leave event" : "Join event"),
		statusLabel = $derived(
			isGoing
				? "Going"
				: attendance?.status === EventRSVPStatus.EventRSVPNotGoing
					? "Not going"
					: "Not answered",
		)

	// The attendance belongs to the account, so another account reads it
	// again.
	$effect(() => {
		const accountId = account.id,
			eventId = event.eventId
		attendance = null
		if (accountId <= 0) return
		let isCurrent = true
		isLoadingAttendance = true
		const request = accountBackend.GetGameEventAttendance(accountId, eventId)
		void (async () => {
			try {
				const read = await request
				if (isCurrent) attendance = read
			} catch {
				// The backend logs the failure, and the dialog shows the event
				// without the attendance.
			} finally {
				if (isCurrent) isLoadingAttendance = false
			}
		})()
		return () => {
			isCurrent = false
			void request.cancel()
		}
	})

	async function answer(): Promise<void> {
		const current = attendance
		if (!current || isSaving) return
		isSaving = true
		saveError = ""
		try {
			await accountBackend.SetGameEventRSVP(account.id, event.eventId, !isGoing)
			attendance = {
				...current,
				status: isGoing
					? EventRSVPStatus.EventRSVPNotGoing
					: EventRSVPStatus.EventRSVPGoing,
				goingCount: Math.max(current.goingCount + (isGoing ? -1 : 1), 0),
			}
			isConfirming = false
			notifications.show({
				id: `game-event-rsvp-${event.eventId}`,
				title: isGoing ? "Joined event" : "Left event",
				tone: "success",
				message: `${event.title} on Roblox`,
			})
		} catch (error) {
			saveError = errorMessage(
				error,
				"Roblox did not confirm the change. Refresh to check.",
			)
		} finally {
			isSaving = false
		}
	}

	notifyErrors(
		() => (isGoing ? "Event not left" : "Event not joined"),
		() => saveError,
	)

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
	class="max-w-4xl text-left"
	aria-labelledby={`${id}-title`}
	onBackdropClick={onClose}>
	<div class="flex flex-col gap-4">
		<div class="flex items-start gap-4">
			<span
				class="grid aspect-video w-96 shrink-0 place-items-center overflow-hidden rounded-lg border border-line-subtle bg-raised text-fg-faint">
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
			<div class="flex min-w-0 flex-1 flex-col gap-1">
				<div class="flex items-start gap-3">
					<h2
						id={`${id}-title`}
						class="min-w-0 flex-1 leading-7 tracking-tight wrap-anywhere">
						{event.title}
					</h2>
					<div class="flex shrink-0 items-center gap-1">
						{#if account.id > 0}
							<RobloxActionStrip username={account.username}>
								<button
									type="button"
									aria-label={answerLabel}
									aria-pressed={isGoing}
									aria-busy={isLoadingAttendance || isSaving}
									data-tooltip={answerLabel}
									disabled={!hasStatus || isSaving}
									onclick={() => {
										saveError = ""
										isConfirming = true
									}}>
									{#if isGoing}
										<Icon
											svg={calendarPlusFillIcon}
											class="animate-pop text-accent-strong"
											size={14}
											aria-hidden="true" />
									{:else}
										<Icon
											svg={calendarPlusIcon}
											size={14}
											aria-hidden="true" />
									{/if}
								</button>
							</RobloxActionStrip>
						{/if}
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
					{#if event.game}
						{const game = $derived(event.game)}
						<span class="text-fg-faint" aria-hidden="true">·</span>
						<button
							class="truncate name-link"
							type="button"
							aria-label={`${game.name}. Show game`}
							onclick={() =>
								previews.show({ kind: "Place", placeId: game.placeId })}
							>{game.name}</button>
					{:else if gameName}
						<span class="text-fg-faint" aria-hidden="true">·</span>
						<span class="truncate">{gameName}</span>
					{/if}
				</div>
				{#if event.host}
					<CreatorByline
						kind={event.host.type === "Group" ? "Group" : "User"}
						creatorId={event.host.id}
						name={event.host.name}
						hasVerifiedBadge={event.host.hasVerifiedBadge} />
				{/if}
				{#if event.subtitle}
					<p class="text-sm font-medium wrap-anywhere text-fg">
						{event.subtitle}
					</p>
				{/if}
			</div>
		</div>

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
				{#if goingCount != null}
					<div>
						<dt>
							<Icon
								svg={usersThreeIcon}
								size={16}
								aria-hidden="true" />Going
						</dt>
						<dd>{exactNumbers.format(goingCount)}</dd>
					</div>
				{/if}
				{#if attendance && hasCounts}
					<div>
						<dt>
							<Icon
								svg={calendarSlashIcon}
								size={16}
								aria-hidden="true" />Not going
						</dt>
						<dd>{exactNumbers.format(attendance.notGoingCount)}</dd>
					</div>
				{/if}
				{#if hasStatus}
					<div>
						<dt>
							<Icon
								svg={userIcon}
								size={16}
								aria-hidden="true" />@{account.username}
						</dt>
						<dd>{statusLabel}</dd>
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

{#if isConfirming}
	<ConfirmationDialog
		title={isGoing ? "Leave event?" : "Join event?"}
		description={isGoing
			? `This account will no longer go to ${event.title}.`
			: `This account will go to ${event.title}, and Roblox may notify it when the event starts.`}
		confirmLabel={answerLabel}
		progressLabel={isGoing ? "Leaving…" : "Joining…"}
		tone="primary"
		{account}
		isWorking={isSaving}
		onConfirm={() => void answer()}
		onCancel={() => (isConfirming = false)} />
{/if}

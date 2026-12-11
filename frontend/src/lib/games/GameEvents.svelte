<script lang="ts">
	import calendarStarIcon from "@phosphor-icons/core/regular/calendar-star.svg?raw"
	import type { Account } from "../accounts/account-model"
	import { accountBackend } from "../backend/bridge"
	import type { GameEvent } from "../backend/bridge"
	import ItemTile from "../shared/ItemTile.svelte"
	import TileCarousel from "../shared/TileCarousel.svelte"
	import GameEventDialog from "./GameEventDialog.svelte"
	import { eventTiming } from "./game-events"

	// GameEvents shows the live and upcoming events of a game, or of the games
	// of a group, then the recent ended events. Each event opens its details.
	// A game or a group without events shows nothing.
	let {
		account,
		source,
		refreshCount,
	}: {
		// account answers the events, and its ID is 0 when none is added.
		account: Account
		// source is the game or the group whose events the section shows.
		source: { universeId: number; gameName: string } | { groupId: number }
		// refreshCount changes when the game or the group refreshes, which
		// reads the events again.
		refreshCount: number
	} = $props()

	const headingId = $props.id(),
		compactNumbers = new Intl.NumberFormat(undefined, {
			notation: "compact",
			maximumFractionDigits: 1,
		})
	let events = $state.raw<GameEvent[]>([]),
		loadedAtMs = $state(0),
		openedEvent = $state.raw<GameEvent | null>(null)

	// The IDs change only when another game or group opens, so a new source
	// object with the same ID does not read the events again.
	const groupId = $derived("groupId" in source ? source.groupId : 0),
		universeId = $derived("universeId" in source ? source.universeId : 0)

	$effect(() => {
		const requestedGroupId = groupId,
			requestedUniverseId = universeId
		void refreshCount
		events = []
		openedEvent = null
		let isCurrent = true
		const request =
			requestedGroupId > 0
				? accountBackend.ListGroupEvents(requestedGroupId)
				: accountBackend.ListGameEvents(requestedUniverseId)
		void (async () => {
			try {
				const listedEvents = await request
				if (!isCurrent) return
				events = listedEvents ?? []
				loadedAtMs = Date.now()
			} catch {
				// The backend logs the failure. The events are secondary, so the
				// profile shows the game or the group without them.
			}
		})()
		return () => {
			isCurrent = false
			void request.cancel()
		}
	})

	function eventDetail(event: GameEvent): string {
		const going =
			event.goingCount == null
				? ""
				: `${compactNumbers.format(event.goingCount)} going`
		return [eventTiming(event, loadedAtMs), going].filter(Boolean).join(" · ")
	}
</script>

{#if events.length > 0}
	<div class="min-w-0 animate-enter">
		<TileCarousel id={headingId} label="Events">
			{#snippet heading()}
				Events<span class="heading-count">{events.length}</span>
			{/snippet}
			{#each events as event (event.eventId)}
				<li class="w-64 shrink-0">
					<ItemTile
						name={event.title}
						imageUrl={event.imageUrl}
						fallbackIcon={calendarStarIcon}
						detail={eventDetail(event)}
						isWide
						actionLabel="Show details"
						onOpen={() => (openedEvent = event)} />
				</li>
			{/each}
		</TileCarousel>
	</div>
{/if}

{#if openedEvent}
	<GameEventDialog
		{account}
		event={openedEvent}
		gameName={"gameName" in source ? source.gameName : ""}
		{loadedAtMs}
		onClose={() => (openedEvent = null)} />
{/if}

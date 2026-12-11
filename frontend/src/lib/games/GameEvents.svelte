<script lang="ts">
	import calendarStarIcon from "@phosphor-icons/core/regular/calendar-star.svg?raw"
	import type { Account } from "../accounts/account-model"
	import { accountBackend } from "../backend/bridge"
	import type { GameEvent } from "../backend/bridge"
	import ItemTile from "../shared/ItemTile.svelte"
	import TileCarousel from "../shared/TileCarousel.svelte"
	import GameEventDialog from "./GameEventDialog.svelte"
	import { eventTiming } from "./game-events"

	// GameEvents shows the live and upcoming events of a game, then its recent
	// ended events. Each event opens its details. A game without events shows
	// nothing.
	let {
		account,
		universeId,
		gameName,
		refreshCount,
	}: {
		// account answers the events, and its ID is 0 when none is added.
		account: Account
		universeId: number
		gameName: string
		// refreshCount changes when the game details refresh, which reads the
		// events again.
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

	$effect(() => {
		const requestedUniverseId = universeId
		void refreshCount
		events = []
		openedEvent = null
		let isCurrent = true
		const request = accountBackend.ListGameEvents(requestedUniverseId)
		void (async () => {
			try {
				const listedEvents = await request
				if (!isCurrent) return
				events = listedEvents ?? []
				loadedAtMs = Date.now()
			} catch {
				// The backend logs the failure. The events are secondary, so the
				// profile shows the game without them.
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
		{gameName}
		{loadedAtMs}
		onClose={() => (openedEvent = null)} />
{/if}

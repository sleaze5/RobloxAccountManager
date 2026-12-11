<script lang="ts">
	import calendarStarIcon from "@phosphor-icons/core/regular/calendar-star.svg?raw"
	import { accountBackend } from "../backend/bridge"
	import type { GameEvent } from "../backend/bridge"
	import ItemTile from "../shared/ItemTile.svelte"
	import TileCarousel from "../shared/TileCarousel.svelte"
	import { relativeTime } from "../shared/timestamp"

	// GameEvents shows the live and upcoming events of a game, then its recent
	// ended events. Each event opens its page on Roblox. A game without events
	// shows nothing.
	let {
		universeId,
		refreshCount,
		onOpenLink,
	}: {
		universeId: number
		// refreshCount changes when the game details refresh, which reads the
		// events again.
		refreshCount: number
		onOpenLink: (url: string) => void
	} = $props()

	const headingId = $props.id(),
		compactNumbers = new Intl.NumberFormat(undefined, {
			notation: "compact",
			maximumFractionDigits: 1,
		})
	let events = $state.raw<GameEvent[]>([]),
		loadedAtMs = $state(0)

	$effect(() => {
		const requestedUniverseId = universeId
		void refreshCount
		events = []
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

	// eventTiming says whether the event is live, upcoming, or ended, and when
	// that changes, as of the last read.
	function eventTiming(event: GameEvent): string {
		if (event.endsAtMs <= loadedAtMs)
			return `Ended ${relativeTime(event.endsAtMs, loadedAtMs)}`
		if (event.startsAtMs <= loadedAtMs)
			return `Live · Ends ${relativeTime(event.endsAtMs, loadedAtMs)}`
		return `Starts ${relativeTime(event.startsAtMs, loadedAtMs)}`
	}

	function eventDetail(event: GameEvent): string {
		const going =
			event.goingCount == null
				? ""
				: `${compactNumbers.format(event.goingCount)} going`
		return [eventTiming(event), going].filter(Boolean).join(" · ")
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
						actionLabel="Open in browser"
						onOpen={() =>
							onOpenLink(
								`https://www.roblox.com/events/${event.eventId}`,
							)} />
				</li>
			{/each}
		</TileCarousel>
	</div>
{/if}
